//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCompareVersionsForkSuffix(t *testing.T) {
	cases := []struct {
		current, latest string
		want            int
	}{
		{"0.2.26", "0.2.26-fork.1", -1},
		{"0.2.26-fork.1", "0.2.26", 1},
		{"0.2.26-fork.1", "0.2.26-fork.2", -1},
		{"0.2.26-fork.2", "0.2.26-fork.10", -1},
		{"0.2.26-fork.3", "v0.2.26-fork.3", 0},
		{"0.2.26-fork.9", "0.2.27", -1},
		{"0.2.27", "0.2.26-fork.9", 1},
		{"0.2.26-fork.1", "0.2.27-fork.1", -1},
		// 非 fork 后缀保持上游原有行为：忽略后缀
		{"0.2.26-rc1", "0.2.26", 0},
		{"0.2.26-fork.x", "0.2.26", 0},
		{"0.2.26", "0.2.26", 0},
	}
	for _, tc := range cases {
		require.Equalf(t, tc.want, compareVersions(tc.current, tc.latest), "compareVersions(%q, %q)", tc.current, tc.latest)
	}
}

func TestUpdateServiceCheckUpdateDetectsForkIteration(t *testing.T) {
	svc := NewUpdateService(
		&updateServiceCacheStub{},
		&updateServiceGitHubClientStub{release: &GitHubRelease{TagName: "v0.2.26-fork.2"}},
		"0.2.26-fork.1",
		"release",
	)

	info, err := svc.CheckUpdate(context.Background(), true)

	require.NoError(t, err)
	require.True(t, info.HasUpdate)
	require.Equal(t, "0.2.26-fork.2", info.LatestVersion)
}

func TestUpdateServiceListRollbackVersionsIncludesForkIterations(t *testing.T) {
	releases := []*GitHubRelease{
		{TagName: "v0.2.27-fork.1"}, // current: excluded
		{TagName: "v0.2.26-fork.2"},
		{TagName: "v0.2.26-fork.1"},
		{TagName: "v0.2.26"},
	}
	svc := newRollbackTestService("0.2.27-fork.1", releases)

	versions, err := svc.ListRollbackVersions(context.Background())

	require.NoError(t, err)
	require.Len(t, versions, 3)
	require.Equal(t, "0.2.26-fork.2", versions[0].Version)
	require.Equal(t, "0.2.26-fork.1", versions[1].Version)
	require.Equal(t, "0.2.26", versions[2].Version)
}
