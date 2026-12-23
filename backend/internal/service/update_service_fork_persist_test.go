//go:build unit

package service

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/sysutil"
	"github.com/stretchr/testify/require"
)

var (
	selfExeOnce  sync.Once
	selfExeBytes []byte
	selfExeErr   error
)

// fakeBinary 返回当前平台可通过格式校验的"二进制"：测试可执行文件本身 + 版本标记。
// 上游在安装前（verifyBinary）和回滚前（VerifyBinaryForCurrentPlatform）都会校验 ELF/Mach-O/PE 格式，
// 因此不能再用短字符串充当二进制；末尾追加的标记不影响格式解析，用于区分不同版本。
func fakeBinary(t *testing.T, tag string) []byte {
	t.Helper()
	selfExeOnce.Do(func() {
		exe, err := os.Executable()
		if err != nil {
			selfExeErr = err
			return
		}
		selfExeBytes, selfExeErr = os.ReadFile(exe)
	})
	require.NoError(t, selfExeErr)
	out := make([]byte, 0, len(selfExeBytes)+len(tag)+1)
	out = append(out, selfExeBytes...)
	return append(append(out, '\n'), tag...)
}

// requireBinary 断言 path 处是带 tag 标记的 fakeBinary（不打印大段二进制 diff）。
func requireBinary(t *testing.T, path, tag string, msgAndArgs ...any) {
	t.Helper()
	got, err := os.ReadFile(path)
	require.NoError(t, err)
	require.True(t, bytes.Equal(fakeBinary(t, tag), got), msgAndArgs...)
}

// newPersistTestService 创建 UpdateService：保留真实的二进制格式校验，跳过执行 "-version" 的冒烟检查
// （测试可执行文件不认识该参数）。
func newPersistTestService() *UpdateService {
	svc := NewUpdateService(nil, nil, "0.2.26-fork.1", "release")
	svc.verifyBinaryFn = func(_ context.Context, path string) error {
		return sysutil.VerifyBinaryForCurrentPlatform(path)
	}
	return svc
}

// fakeReleaseClient 提供一个内存中的 release 压缩包和 checksums.txt。
type fakeReleaseClient struct {
	archive   []byte
	checksums []byte
}

func (c *fakeReleaseClient) FetchLatestRelease(context.Context, string) (*GitHubRelease, error) {
	return nil, fmt.Errorf("not used")
}

func (c *fakeReleaseClient) FetchRecentReleases(context.Context, string, int) ([]*GitHubRelease, error) {
	return nil, fmt.Errorf("not used")
}

func (c *fakeReleaseClient) DownloadFile(_ context.Context, _ string, dest string, _ int64) error {
	return os.WriteFile(dest, c.archive, 0o644)
}

func (c *fakeReleaseClient) FetchChecksumFile(context.Context, string) ([]byte, error) {
	return c.checksums, nil
}

func newFakeRelease(t *testing.T, tag string) (*fakeReleaseClient, []Asset) {
	t.Helper()
	binaryContent := fakeBinary(t, tag)
	var buf bytes.Buffer
	gz, err := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	require.NoError(t, err)
	tw := tar.NewWriter(gz)
	require.NoError(t, tw.WriteHeader(&tar.Header{Name: "sub2api", Mode: 0o755, Size: int64(len(binaryContent)), Typeflag: tar.TypeReg}))
	_, err = tw.Write(binaryContent)
	require.NoError(t, err)
	require.NoError(t, tw.Close())
	require.NoError(t, gz.Close())

	name := fmt.Sprintf("sub2api_9.9.9_%s_%s.tar.gz", runtime.GOOS, runtime.GOARCH)
	sum := sha256.Sum256(buf.Bytes())
	client := &fakeReleaseClient{
		archive:   buf.Bytes(),
		checksums: []byte(hex.EncodeToString(sum[:]) + "  " + name + "\n"),
	}
	base := "https://github.com/HunterSun2005/sub2api/releases/download/v9.9.9/"
	return client, []Asset{
		{Name: name, DownloadURL: base + name},
		{Name: "checksums.txt", DownloadURL: base + "checksums.txt"},
	}
}

type persistEnv struct {
	imageBin string
	target   string
	marker   string
}

func setupPersistEnv(t *testing.T) persistEnv {
	t.Helper()
	dir := t.TempDir()
	env := persistEnv{
		imageBin: filepath.Join(dir, "image", "sub2api"),
		target:   filepath.Join(dir, "data", "runtime", "sub2api"),
	}
	env.marker = filepath.Join(filepath.Dir(env.target), imageMarkerFileName)
	require.NoError(t, os.MkdirAll(filepath.Dir(env.imageBin), 0o755))
	require.NoError(t, os.WriteFile(env.imageBin, []byte("image-binary"), 0o755))
	t.Setenv(envImageBinary, env.imageBin)
	t.Setenv(envUpdateTarget, env.target)
	return env
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(b)
}

func TestPersistentUpdateInstallsIntoDataVolume(t *testing.T) {
	env := setupPersistEnv(t)
	svc := newPersistTestService()

	client, assets := newFakeRelease(t, "release-v2")
	svc.githubClient = client
	require.NoError(t, svc.applyReleaseAssets(context.Background(), assets))

	requireBinary(t, env.target, "release-v2")
	require.Equal(t, "image-binary", readFile(t, env.imageBin), "image binary must not be touched")
	require.NoFileExists(t, env.target+".backup", "first install has nothing to back up")
	imageSum, err := fileSHA256(env.imageBin)
	require.NoError(t, err)
	require.Equal(t, imageSum+"\n", readFile(t, env.marker))
	info, err := os.Stat(env.target)
	require.NoError(t, err)
	require.NotZero(t, info.Mode()&0o111, "installed binary must be executable")

	// 第二次更新：备份上一版
	client, assets = newFakeRelease(t, "release-v3")
	svc.githubClient = client
	require.NoError(t, svc.applyReleaseAssets(context.Background(), assets))
	requireBinary(t, env.target, "release-v3")
	requireBinary(t, env.target+".backup", "release-v2")

	// 回滚到备份
	require.NoError(t, svc.Rollback())
	requireBinary(t, env.target, "release-v2")
	require.FileExists(t, env.marker)

	// 没有备份时回滚：删除持久化二进制，回到镜像版本
	require.NoError(t, svc.Rollback())
	require.NoFileExists(t, env.target)
	require.NoFileExists(t, env.marker)
	require.Equal(t, "image-binary", readFile(t, env.imageBin))

	// 已经在镜像版本时再回滚：报错
	require.EqualError(t, svc.Rollback(), "no backup found")
}

func TestPersistentUpdateChecksumMismatchLeavesStateUntouched(t *testing.T) {
	env := setupPersistEnv(t)
	svc := newPersistTestService()
	client, assets := newFakeRelease(t, "release-v2")
	client.checksums = []byte("0000000000000000000000000000000000000000000000000000000000000000  " + assets[0].Name + "\n")
	svc.githubClient = client

	err := svc.applyReleaseAssets(context.Background(), assets)
	require.ErrorContains(t, err, "checksum")
	require.NoFileExists(t, env.target)
	require.NoFileExists(t, env.marker)
}

func TestResolveInstallTarget(t *testing.T) {
	t.Setenv(envUpdateTarget, "")
	t.Setenv(envImageBinary, "")
	svc := &UpdateService{}
	got, err := svc.resolveInstallTarget()
	require.NoError(t, err)
	exe, err := os.Executable()
	require.NoError(t, err)
	exe, err = filepath.EvalSymlinks(exe)
	require.NoError(t, err)
	require.Equal(t, exe, got, "without env the running executable is replaced (binary deployments)")
	require.False(t, persistentUpdateEnabled())
	require.NoError(t, recordImageMarker(got), "marker is a no-op outside persistent mode")
	reverted, err := revertToImageBinary(got)
	require.NoError(t, err)
	require.False(t, reverted)

	t.Setenv(envUpdateTarget, "relative/sub2api")
	_, err = svc.resolveInstallTarget()
	require.ErrorContains(t, err, "absolute")

	dir := t.TempDir()
	target := filepath.Join(dir, "nested", "runtime", "sub2api")
	t.Setenv(envUpdateTarget, target)
	got, err = svc.resolveInstallTarget()
	require.NoError(t, err)
	require.Equal(t, target, got)
	require.DirExists(t, filepath.Dir(target), "parent directory is created")
}
