// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/dao"
)

func TestParseWorktreePorcelain_ReadsEveryBlockShape(t *testing.T) {
	// given the three block shapes git prints: a checked-out branch, a detached worktree, and a bare main worktree
	out := strings.Join([]string{
		"worktree /repo/work",
		"HEAD 1111111111111111111111111111111111111111",
		"branch refs/heads/main",
		"",
		"worktree /repo/detached",
		"HEAD 2222222222222222222222222222222222222222",
		"detached",
		"",
		"worktree /repo/bare.git",
		"bare",
		"",
	}, "\n")

	// when
	rows, err := dao.ParseWorktreePorcelain(out)

	// then
	require.NoError(t, err)
	assertGolden(t, "worktrees", rows)
}

func TestParseWorktreePorcelain_RejectsALineNoBlockOwns(t *testing.T) {
	// given a HEAD line before any worktree path, which git never prints
	out := "HEAD 1111111111111111111111111111111111111111\n"

	// when
	_, err := dao.ParseWorktreePorcelain(out)

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no worktree path")
}

func TestGitWorktreesAccessor_ListsMainLinkedAndDetachedWorktrees(t *testing.T) {
	// given a repository with one linked and one detached worktree beside its own
	g := initRepo(t)
	require.NoError(t, g.commitFile("a.txt", "a\n", "add a"))
	root := t.TempDir()
	linked, detached := filepath.Join(root, "linked"), filepath.Join(root, "detached")
	require.NoError(t, g.run("worktree", "add", "-q", linked, "-b", "topic"))
	require.NoError(t, g.run("worktree", "add", "-q", detached, "--detach"))

	// when
	rows := worktreeRows(t, listRows(t, "git/worktrees", g.dir))

	// then every worktree of the repository is a row, addressed by its path
	require.Len(t, rows, 3)
	main := worktreeAt(t, rows, g.dir)
	assert.Equal(t, "main", main.Branch)
	assert.True(t, main.Current, "the calling worktree carries the current mark")
	assert.False(t, main.Detached)
	assert.False(t, main.Bare)
	assert.Len(t, main.Head, 40)

	linkedRow := worktreeAt(t, rows, linked)
	assert.Equal(t, "topic", linkedRow.Branch)
	assert.False(t, linkedRow.Current)
	assert.False(t, linkedRow.Detached)

	detachedRow := worktreeAt(t, rows, detached)
	assert.Empty(t, detachedRow.Branch)
	assert.True(t, detachedRow.Detached)
	assert.False(t, detachedRow.Current)
	assert.Equal(t, main.Head, detachedRow.Head, "a detached worktree outside any branch sits on the caller's commit")
}

func TestGitWorktreesAccessor_ReadsABareMainWorktree(t *testing.T) {
	// given a bare repository, which git lists as one block with no HEAD and no branch
	bare := filepath.Join(t.TempDir(), "repo.git")
	require.NoError(t, os.MkdirAll(bare, 0o750))
	g := &gitRunner{dir: bare}
	require.NoError(t, g.run("init", "-q", "--bare"))

	// when
	rows := worktreeRows(t, listRows(t, "git/worktrees", bare))

	// then
	require.Len(t, rows, 1)
	assert.Equal(t, bare, rows[0].Path)
	assert.True(t, rows[0].Bare)
	assert.True(t, rows[0].Current)
	assert.Empty(t, rows[0].Head)
	assert.Empty(t, rows[0].Branch)
	assert.False(t, rows[0].Detached)
}

func worktreeRows(t *testing.T, rows []any) []dao.WorktreeRow {
	t.Helper()

	worktrees := make([]dao.WorktreeRow, 0, len(rows))
	for _, row := range rows {
		worktree, ok := row.(dao.WorktreeRow)
		require.Truef(t, ok, "expected dao.WorktreeRow, but got %T", row)
		worktrees = append(worktrees, worktree)
	}

	return worktrees
}

// worktreeAt finds the row for path, comparing resolved paths so a symlinked temp root cannot split one worktree in two.
func worktreeAt(t *testing.T, rows []dao.WorktreeRow, path string) dao.WorktreeRow {
	t.Helper()
	want := resolvePath(t, path)
	for _, row := range rows {
		if resolvePath(t, row.Path) == want {
			return row
		}
	}
	require.FailNowf(t, "no worktree row", "no row for %s in %v", want, rows)

	return dao.WorktreeRow{}
}

func resolvePath(t *testing.T, path string) string {
	t.Helper()
	resolved, err := filepath.EvalSymlinks(path)
	require.NoError(t, err)

	return resolved
}
