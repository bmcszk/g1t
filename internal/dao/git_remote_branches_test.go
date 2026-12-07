// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/dao"
)

func TestGitRemoteBranchesAccessor_KeepsOneRowPerRemoteBranch(t *testing.T) {
	// when
	rows := remoteBranchRows(t, worktree())

	// then
	require.Len(t, rows, 2)
	assert.Equal(t, "main", rows[0].Name)
	assert.Equal(t, dao.BranchSectionRemote, rows[0].Section)
	assert.Equal(t, "refs/remotes/origin/main", rows[0].Ref)
	assert.Equal(t, "release", rows[1].Name)
	assert.Equal(t, "refs/remotes/origin/release", rows[1].Ref)
	assertGolden(t, "remote-branches", rows)
}

func TestGitRemoteBranchesAccessor_ReadsTheDivergenceOfTheLocalTwin(t *testing.T) {
	// when
	rows := remoteBranchRows(t, worktree())

	// then the fixture's dev branch is one commit ahead of origin/release
	release := rows[1]
	assert.Equal(t, "dev", release.Upstream, "the tracking local branch reads as the row's upstream")
	assert.Equal(t, 1, release.Ahead)
	assert.Equal(t, 0, release.Behind)
	assert.Equal(t, "add both", release.Subject, "the row still describes the commit the remote carries")
}

func TestGitRemoteBranchesAccessor_MarksTheCheckedOutTwin(t *testing.T) {
	// when
	rows := remoteBranchRows(t, worktree())

	// then
	assert.True(t, rows[0].Head, "main is checked out, so its remote twin carries the head marker")
	assert.False(t, rows[1].Head)
}

func TestGitRemoteBranchesAccessor_LeavesAnUntrackedBranchBare(t *testing.T) {
	// given a remote branch no local branch tracks
	g := initRepo(t)
	require.NoError(t, g.commitFile("a.txt", "a\n", "add a"))
	bare := filepath.Join(g.dir, "..", "origin.git")
	require.NoError(t, g.run("init", "-q", "--bare", bare))
	require.NoError(t, g.run("remote", "add", "origin", bare))
	require.NoError(t, g.run("push", "-q", "origin", "main:remote-only"))
	require.NoError(t, g.run("fetch", "-q", "origin"))

	// when
	rows := remoteBranchRows(t, g.dir)

	// then
	require.Len(t, rows, 1)
	assert.Equal(t, "remote-only", rows[0].Name)
	assert.False(t, rows[0].Head)
	assert.Empty(t, rows[0].Upstream)
	assert.Equal(t, 0, rows[0].Ahead)
	assert.Equal(t, 0, rows[0].Behind)
	assert.Equal(t, "add a", rows[0].Subject)
}

func TestGitRemoteBranchesAccessor_RejectsAnEmptyRemote(t *testing.T) {
	// when
	_, err := dao.NewGitRemoteBranches(" ").List(t.Context(), worktree())

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no remote named")
}

func TestGitRemoteBranchesAccessor_RejectsAnEmptyWorktree(t *testing.T) {
	// when
	_, err := dao.NewGitRemoteBranches("origin").List(t.Context(), "  ")

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "empty worktree path")
}

func remoteBranchRows(t *testing.T, ns string) []dao.BranchRow {
	t.Helper()
	rows, err := dao.NewGitRemoteBranches("origin").List(t.Context(), ns)
	require.NoError(t, err)
	require.NotEmpty(t, rows)

	return branchRows(t, rows)
}
