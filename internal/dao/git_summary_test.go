// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/resource"
)

func TestGitSummaryAccessor_ReadsRepoHealth(t *testing.T) {
	// given
	acc := dao.NewGitSummary(nil, "2026-01-01")

	// when
	rows, err := acc.List(t.Context(), worktree())

	// then
	require.NoError(t, err)
	require.Len(t, rows, 1)
	summary, ok := rows[0].(dao.RepoSummary)
	require.Truef(t, ok, "expected dao.RepoSummary, but got %T", rows[0])
	assert.True(t, summary.HasUpstream)
	assert.Equal(t, 0, summary.Ahead)
	assert.Equal(t, 0, summary.Behind)
	assert.Equal(t, 4, summary.Dirty)
	assert.Equal(t, 1, summary.Stashes)
	assert.Equal(t, 1, summary.Unpushed)
	assert.Equal(t, 3, summary.Commits7d)
	assertGolden(t, "summary", summary)
}

func TestGitSummaryAccessor_ReportsNoUpstream(t *testing.T) {
	// given
	g := initRepo(t)
	require.NoError(t, g.commitFile("a.txt", "a\n", "add a"))
	acc := dao.NewGitSummary(nil, "2026-01-01")

	// when
	rows, err := acc.List(t.Context(), g.dir)

	// then
	require.NoError(t, err)
	require.Len(t, rows, 1)
	summary := rows[0].(dao.RepoSummary)
	assert.False(t, summary.HasUpstream)
	assert.Equal(t, 0, summary.Ahead)
	assert.Equal(t, 0, summary.Behind)
	assert.Equal(t, 0, summary.Unpushed)
	assert.Equal(t, 0, summary.Dirty)
	assert.Equal(t, 0, summary.Stashes)
	assert.Equal(t, 1, summary.Commits7d)
}

func TestGitSummaryAccessor_AppliesTheCommitWindow(t *testing.T) {
	// given
	g := initRepo(t)
	require.NoError(t, g.commitFile("a.txt", "a\n", "add a"))
	require.NoError(t, g.commitFile("b.txt", "b\n", "add b"))
	wide := dao.NewGitSummary(nil, "2026-01-01")
	narrow := dao.NewGitSummary(nil, "2026-02-01")

	// when
	wideRows, wideErr := wide.List(t.Context(), g.dir)
	narrowRows, narrowErr := narrow.List(t.Context(), g.dir)

	// then
	require.NoError(t, wideErr)
	require.NoError(t, narrowErr)
	assert.Equal(t, 2, wideRows[0].(dao.RepoSummary).Commits7d)
	assert.Equal(t, 0, narrowRows[0].(dao.RepoSummary).Commits7d)
}

func TestGitSummaryAccessor_DirtyCountMatchesTheStatusRows(t *testing.T) {
	// when
	summary := summaryOf(t, worktree())

	// then
	assert.Equal(t, dao.DirtyCount(statusRows(t, listRows(t, "git/status", worktree()))), summary.Dirty)
}

func summaryOf(t *testing.T, path string) dao.RepoSummary {
	t.Helper()

	acc, err := dao.AccessorFor(nil, resource.GVR("git/summary"))
	require.NoError(t, err)
	rows, err := acc.List(t.Context(), path)
	require.NoError(t, err)
	require.Len(t, rows, 1)

	summary, ok := rows[0].(dao.RepoSummary)
	require.Truef(t, ok, "expected dao.RepoSummary, but got %T", rows[0])

	return summary
}
