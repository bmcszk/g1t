// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/dao"
)

func TestGitRemotesAccessor_ListsRemotesWithBranches(t *testing.T) {
	// when
	rows := remoteRows(t, listRows(t, "git/remotes", worktree()))

	// then
	require.Len(t, rows, 1)
	assert.Equal(t, "origin", rows[0].Name)
	assert.Equal(t, "../origin.git", rows[0].FetchURL)
	assert.Equal(t, "../origin.git", rows[0].PushURL)
	assert.Equal(t, []string{"main", "release"}, rows[0].Branches)
	assertGolden(t, "remotes", rows)
}

func TestGitRemotesAccessor_ListsNothingWithoutRemotes(t *testing.T) {
	// given
	g := initRepo(t)
	require.NoError(t, g.commitFile("a.txt", "a\n", "add a"))

	// when
	rows, err := gitAccessor(t, "git/remotes").List(t.Context(), g.dir)

	// then
	require.NoError(t, err)
	assert.Empty(t, rows)
}

func remoteRows(t *testing.T, rows []any) []dao.RemoteRow {
	t.Helper()

	remotes := make([]dao.RemoteRow, 0, len(rows))
	for _, row := range rows {
		remote, ok := row.(dao.RemoteRow)
		require.Truef(t, ok, "expected dao.RemoteRow, but got %T", row)
		remotes = append(remotes, remote)
	}

	return remotes
}
