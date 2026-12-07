// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/dao"
)

func TestGitCommitsListPath_ReturnsTheCommitsTouchingOnePath(t *testing.T) {
	// given
	g := initRepo(t)
	require.NoError(t, g.commitFile("a.txt", "a\n", "add a"))
	require.NoError(t, g.commitFile("b.txt", "b\n", "add b"))
	require.NoError(t, g.commitFile("a.txt", "aa\n", "change a"))

	// when
	rows, err := dao.NewGitCommits(nil, 10).ListPath(t.Context(), g.dir, "a.txt")

	// then
	require.NoError(t, err)
	require.Len(t, rows, 2)
	assert.Equal(t, "change a", rows[0].Subject)
	assert.Equal(t, "add a", rows[1].Subject)
}

func TestGitCommitsListPath_ReturnsNoRowsForAnUntouchedPath(t *testing.T) {
	// given
	g := initRepo(t)
	require.NoError(t, g.commitFile("a.txt", "a\n", "add a"))

	// when
	rows, err := dao.NewGitCommits(nil, 10).ListPath(t.Context(), g.dir, "missing.txt")

	// then
	require.NoError(t, err)
	assert.Empty(t, rows)
}

func TestGitCommitsListPath_CapsRows(t *testing.T) {
	// given
	g := initRepo(t)
	require.NoError(t, g.commitFile("a.txt", "a\n", "add a"))
	require.NoError(t, g.commitFile("a.txt", "aa\n", "change a"))

	// when
	rows, err := dao.NewGitCommits(nil, 1).ListPath(t.Context(), g.dir, "a.txt")

	// then
	require.NoError(t, err)
	assert.Len(t, rows, 1)
}
