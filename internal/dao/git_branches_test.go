// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/dao"
)

func TestGitBranchesAccessor_ListsSectionsWithHeadMarker(t *testing.T) {
	// when
	rows := branchRows(t, listRows(t, "git/branches", worktree()))

	// then
	require.Len(t, rows, 5)
	assert.Equal(t, dao.BranchSection("local"), rows[0].Section)
	assert.Equal(t, "dev", rows[0].Name)
	assert.Equal(t, "origin/release", rows[0].Upstream)
	assert.Equal(t, 1, rows[0].Ahead)
	assert.Equal(t, 0, rows[0].Behind)
	assert.Equal(t, "feature/x", rows[1].Name)
	assert.Equal(t, dao.BranchSection("local"), rows[2].Section)
	assert.Equal(t, "main", rows[2].Name)
	assert.True(t, rows[2].Head)
	assert.Equal(t, "origin/main", rows[2].Upstream)
	assert.False(t, rows[3].Head)
	assert.Equal(t, dao.BranchSection("remote"), rows[3].Section)
	assert.Equal(t, "origin/main", rows[3].Name)
	assert.Equal(t, dao.BranchSection("remote"), rows[4].Section)
	assert.Equal(t, "origin/release", rows[4].Name)
	assertGolden(t, "branches", rows)
}

func TestGitBranchesAccessor_ReportsDetachedHead(t *testing.T) {
	// given
	g := initRepo(t)
	require.NoError(t, g.commitFile("a.txt", "a\n", "add a"))
	require.NoError(t, g.run("checkout", "-q", "--detach", "HEAD"))

	// when
	rows := branchRows(t, listRows(t, "git/branches", g.dir))

	// then
	require.Len(t, rows, 2)
	assert.Equal(t, dao.BranchSection("head"), rows[0].Section)
	assert.Equal(t, "HEAD", rows[0].Name)
	assert.True(t, rows[0].Head)
	assert.Len(t, rows[0].OID, 40)
	assert.Equal(t, "add a", rows[0].Subject)
	assert.Equal(t, "main", rows[1].Name)
	assert.False(t, rows[1].Head)
}

func branchRows(t *testing.T, rows []any) []dao.BranchRow {
	t.Helper()

	branches := make([]dao.BranchRow, 0, len(rows))
	for _, row := range rows {
		branch, ok := row.(dao.BranchRow)
		require.Truef(t, ok, "expected dao.BranchRow, but got %T", row)
		branches = append(branches, branch)
	}

	return branches
}
