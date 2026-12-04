// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/dao"
)

func TestGitStatusAccessor_SplitsSections(t *testing.T) {
	// when
	rows := statusRows(t, listRows(t, "git/status", worktree()))

	// then
	require.Len(t, rows, 5)
	assert.Equal(t, dao.StatusSection("staged"), rows[0].Section)
	assert.Equal(t, "README.md", rows[0].Path)
	assert.Equal(t, "M", rows[0].Code)
	assert.Equal(t, dao.StatusSection("staged"), rows[1].Section)
	assert.Equal(t, "renamed.txt", rows[1].Path)
	assert.Equal(t, "both.txt", rows[1].OrigPath)
	assert.Equal(t, "R", rows[1].Code)
	assert.Equal(t, dao.StatusSection("staged"), rows[2].Section)
	assert.Equal(t, "staged.txt", rows[2].Path)
	assert.Equal(t, "A", rows[2].Code)
	assert.Equal(t, dao.StatusSection("unstaged"), rows[3].Section)
	assert.Equal(t, "README.md", rows[3].Path)
	assert.Equal(t, "M", rows[3].Code)
	assert.Equal(t, dao.StatusSection("untracked"), rows[4].Section)
	assert.Equal(t, "notes.txt", rows[4].Path)
	assert.Equal(t, "?", rows[4].Code)
	assertGolden(t, "status", rows)
}

func TestGitStatusAccessor_ListsNothingOnCleanTree(t *testing.T) {
	// given
	g := initRepo(t)
	require.NoError(t, g.commitFile("a.txt", "a\n", "add a"))

	// when
	rows, err := gitAccessor(t, "git/status").List(t.Context(), g.dir)

	// then
	require.NoError(t, err)
	assert.Empty(t, rows)
}

func TestDirtyCount_CountsAPathOnceAcrossSections(t *testing.T) {
	// given
	rows := []dao.StatusRow{
		{Path: "README.md", Section: dao.StatusSectionStaged, Code: "M"},
		{Path: "README.md", Section: dao.StatusSectionUnstaged, Code: "M"},
		{Path: "notes.txt", Section: dao.StatusSectionUntracked, Code: "?"},
	}

	// when
	dirty := dao.DirtyCount(rows)

	// then
	assert.Equal(t, 2, dirty)
}

func TestDirtyCount_IsZeroOnACleanTree(t *testing.T) {
	// when
	dirty := dao.DirtyCount(nil)

	// then
	assert.Equal(t, 0, dirty)
}

func statusRows(t *testing.T, rows []any) []dao.StatusRow {
	t.Helper()

	status := make([]dao.StatusRow, 0, len(rows))
	for _, row := range rows {
		entry, ok := row.(dao.StatusRow)
		require.Truef(t, ok, "expected dao.StatusRow, but got %T", row)
		status = append(status, entry)
	}

	return status
}

func TestDirtyCount_CountsTheLoadedFixtureOnce(t *testing.T) {
	// given
	rows := statusRows(t, listRows(t, "git/status", worktree()))
	require.Len(t, rows, 5)

	// when
	dirty := dao.DirtyCount(rows)

	// then
	assert.Equal(t, 4, dirty)
}
