// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/dao"
)

func TestGitTreeAccessor_ListsTheRootTree(t *testing.T) {
	// when
	rows := treeRows(t, dao.NewGitTree("HEAD", ""), worktree())

	// then
	require.Len(t, rows, 2)
	assert.Equal(t, []string{"README.md", "both.txt"}, treeNames(rows))
	assert.Equal(t, "blob", rows[0].Kind)
	assert.Equal(t, "README.md", rows[0].Path)
	assert.Equal(t, int64(len("# g1t fixture\n")), rows[0].Size)
	assertGolden(t, "tree", rows)
}

func TestGitTreeAccessor_ListsOneSubdirectory(t *testing.T) {
	// given
	g := initRepo(t)
	require.NoError(t, g.commitFile("src/main.go", "package main\n", "add source"))
	require.NoError(t, g.commitFile("README.md", "# tree\n", "add readme"))

	// when
	rows := treeRows(t, dao.NewGitTree("HEAD", "src"), g.dir)

	// then
	require.Len(t, rows, 1)
	assert.Equal(t, "src/main.go", rows[0].Path)
	assert.Equal(t, "main.go", rows[0].Name)
}

func TestGitTreeAccessor_IsRegistered(t *testing.T) {
	// when
	accessor := gitAccessor(t, "git/tree")

	// then
	_, ok := accessor.(*dao.GitTree)
	assert.True(t, ok, "git/tree must use the tree loader, got %T", accessor)
}

func treeNames(rows []dao.TreeRow) []string {
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		names = append(names, row.Name)
	}

	return names
}

func treeRows(t *testing.T, loader *dao.GitTree, path string) []dao.TreeRow {
	t.Helper()

	rows, err := loader.List(t.Context(), path)
	require.NoError(t, err)

	trees := make([]dao.TreeRow, 0, len(rows))
	for _, row := range rows {
		tree, ok := row.(dao.TreeRow)
		require.Truef(t, ok, "expected dao.TreeRow, but got %T", row)
		trees = append(trees, tree)
	}

	return trees
}
