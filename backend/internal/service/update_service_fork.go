package service

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// forkVersionSuffix 是 fork 版本号的后缀前缀，例如 0.2.26-fork.1。
const forkVersionSuffix = "fork."

// compareForkSuffix 在主版本号三段相同的前提下比较 fork 迭代号：
// 0.2.26 < 0.2.26-fork.1 < 0.2.26-fork.2。
// 其他后缀（如 -rc1）视为迭代号 0，与上游原有行为一致。
func compareForkSuffix(current, latest string) int {
	c, l := forkIteration(current), forkIteration(latest)
	switch {
	case c < l:
		return -1
	case c > l:
		return 1
	default:
		return 0
	}
}

func forkIteration(v string) int {
	idx := strings.IndexByte(v, '-')
	if idx == -1 {
		return 0
	}
	suffix := v[idx+1:]
	if !strings.HasPrefix(suffix, forkVersionSuffix) {
		return 0
	}
	n, err := strconv.Atoi(strings.TrimPrefix(suffix, forkVersionSuffix))
	if err != nil || n < 0 {
		return 0
	}
	return n
}

// ---------------------------------------------------------------------------
// Docker 部署下的在线更新持久化
//
// 镜像自带的二进制位于容器文件系统，容器一旦重建就会丢失在线更新的结果。
// docker-entrypoint.sh 在容器内设置下面两个环境变量：
//   - SUB2API_UPDATE_TARGET：在线更新写入的位置（数据卷内，例如 /app/data/runtime/sub2api）
//   - SUB2API_IMAGE_BINARY：镜像自带的二进制（例如 /app/sub2api）
//
// 在线更新 / 回滚完成后，在目标旁写入镜像二进制的 sha256（image.sha256）。
// 容器启动时 entrypoint 只在该指纹与当前镜像一致时才使用数据卷里的二进制；
// 若管理员换了镜像（指纹不同），则以新镜像为准并清理旧的持久化二进制（以最后一次操作为准）。
//
// 未设置这两个变量时（二进制 / systemd 部署）保持上游原有行为：原地替换当前可执行文件。
// ---------------------------------------------------------------------------

const (
	envUpdateTarget     = "SUB2API_UPDATE_TARGET"
	envImageBinary      = "SUB2API_IMAGE_BINARY"
	imageMarkerFileName = "image.sha256"
)

// resolveInstallTarget 返回在线更新应写入的二进制路径。
func resolveInstallTarget() (string, error) {
	if target := strings.TrimSpace(os.Getenv(envUpdateTarget)); target != "" {
		if !filepath.IsAbs(target) {
			return "", fmt.Errorf("%s must be an absolute path: %q", envUpdateTarget, target)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil { //nolint:gosec // G703: target 仅来自容器 entrypoint 设置的环境变量 SUB2API_UPDATE_TARGET（运维配置），非请求输入
			return "", fmt.Errorf("failed to create update directory: %w", err)
		}
		return target, nil
	}

	exePath, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("failed to get executable path: %w", err)
	}
	exePath, err = filepath.EvalSymlinks(exePath)
	if err != nil {
		return "", fmt.Errorf("failed to resolve symlinks: %w", err)
	}
	return exePath, nil
}

func persistentUpdateEnabled() bool {
	return strings.TrimSpace(os.Getenv(envUpdateTarget)) != "" && strings.TrimSpace(os.Getenv(envImageBinary)) != ""
}

func imageMarkerPath(target string) string {
	return filepath.Join(filepath.Dir(target), imageMarkerFileName)
}

// recordImageMarker 在持久化模式下记录当前镜像二进制的指纹。
func recordImageMarker(target string) error {
	if !persistentUpdateEnabled() {
		return nil
	}
	sum, err := fileSHA256(strings.TrimSpace(os.Getenv(envImageBinary)))
	if err != nil {
		return fmt.Errorf("failed to fingerprint image binary: %w", err)
	}
	markerPath := imageMarkerPath(target)
	tmp := markerPath + ".tmp"
	if err := os.WriteFile(tmp, []byte(sum+"\n"), 0o644); err != nil { //nolint:gosec // G703: 路径为 SUB2API_UPDATE_TARGET 所在目录 + 硬编码文件名，非请求输入
		return fmt.Errorf("failed to write image marker: %w", err)
	}
	if err := os.Rename(tmp, markerPath); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("failed to write image marker: %w", err)
	}
	return nil
}

// revertToImageBinary 在持久化模式下删除数据卷里的二进制，使下次启动回到镜像自带版本。
// 返回 reverted=false 表示不适用（非持久化模式或没有可删除的二进制）。
func revertToImageBinary(target string) (bool, error) {
	if !persistentUpdateEnabled() || !fileExists(target) {
		return false, nil
	}
	if err := os.Remove(target); err != nil {
		return false, fmt.Errorf("failed to remove updated binary: %w", err)
	}
	if err := os.Remove(imageMarkerPath(target)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return true, fmt.Errorf("failed to remove image marker: %w", err)
	}
	return true, nil
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path) //nolint:gosec // G703: 生产代码只传入环境变量 SUB2API_IMAGE_BINARY（运维配置），非请求输入
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
