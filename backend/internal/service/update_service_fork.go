package service

import (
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
