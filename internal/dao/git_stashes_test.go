// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/dao"
)

func TestGitStashesAccessor_ListsStashEntries(t *testing.T) {
	// when
	rows := stashRows(t, listRows(t, "git/stashes", worktree()))

	// then
	require.Len(t, rows, 1)
	assert.Equal(t, "stash@{0}", rows[0].Ref)
	assert.Len(t, rows[0].OID, 40)
	assert.True(t, rows[0].Date.Equal(mustTime(t, fixtureDate)))
	assert.Equal(t, "On main: wip", rows[0].Message)
	assertGolden(t, "stashes", rows)
}

func TestGitStashesAccessor_RejectsGitBelowFloor(t *testing.T) {
	// given
	g := initRepo(t)
	require.NoError(t, g.commitFile("a.txt", "a\n", "add a"))
	newFakeGit(t, "2.17.1")

	// when
	_, err := gitAccessor(t, "git/stashes").List(t.Context(), g.dir)

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "2.18")
}

func TestGitStashesAccessor_ProbesVersionOncePerWorktree(t *testing.T) {
	// given
	g := initRepo(t)
	require.NoError(t, g.commitFile("a.txt", "a\n", "add a"))
	require.NoError(t, g.write("a.txt", "b\n"))
	require.NoError(t, g.run("stash", "push", "-q", "-m", "wip"))
	fake := newFakeGit(t, "")
	acc := gitAccessor(t, "git/stashes")

	// when
	_, firstErr := acc.List(t.Context(), g.dir)
	_, secondErr := acc.List(t.Context(), g.dir)

	// then
	require.NoError(t, firstErr)
	require.NoError(t, secondErr)
	assert.Equal(t, 1, fake.count(t, "--version"))
}

func stashRows(t *testing.T, rows []any) []dao.StashRow {
	t.Helper()

	stashes := make([]dao.StashRow, 0, len(rows))
	for _, row := range rows {
		stash, ok := row.(dao.StashRow)
		require.Truef(t, ok, "expected dao.StashRow, but got %T", row)
		stashes = append(stashes, stash)
	}

	return stashes
}
