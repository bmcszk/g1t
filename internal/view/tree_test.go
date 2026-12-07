// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTree_ListsTheDirectoryWithItsKinds(t *testing.T) {
	// given
	dir := buildTreeRepo(t)
	t.Chdir(dir)
	v := launchTreeAt(t, "HEAD")

	// when
	file := treeCells(t, v, "README.md")
	sub := treeCells(t, v, "src")

	// then
	assert.Equal(t, []string{"README.md", "blob", "5"}, file)
	assert.Equal(t, []string{"src/", "tree", ""}, sub)
}

func TestTree_EnterOnADirectoryBrowsesIntoIt(t *testing.T) {
	// given
	dir := buildTreeRepo(t)
	t.Chdir(dir)
	a := newViewApp(t)
	v := launchTreeIn(t, a, "HEAD")
	selectGitRow(t, v, 0, "src/")

	// when
	pressKey(t, v.Actions(), tcell.KeyEnter)

	// then
	sub, ok := a.Content.Current().(*Tree)
	require.True(t, ok)
	assert.Equal(t, "HEAD:src", sub.GetTable().Extras)
	assert.Equal(t, []string{"main.go", "util.go"}, treeColumn(sub, 0))
}

func TestTree_EnterOnAFileOpensTheBlob(t *testing.T) {
	// given
	dir := buildTreeRepo(t)
	t.Chdir(dir)
	a := newViewApp(t)
	v := launchTreeIn(t, a, "HEAD")
	selectGitRow(t, v, 0, "README.md")

	// when
	pressKey(t, v.Actions(), tcell.KeyEnter)

	// then
	blob, ok := a.Content.Current().(*Blob)
	require.True(t, ok)
	assert.Equal(t, "HEAD:README.md", blob.GetTable().Extras)
	assert.Equal(t, "base", strings.TrimSpace(blob.GetTable().GetCell(1, 1).Text))
}

// ----------------------------------------------------------------------------
// Helpers...

func launchTreeAt(t *testing.T, instance string) *Tree {
	t.Helper()

	return launchTreeIn(t, newViewApp(t), instance)
}

func launchTreeIn(t *testing.T, a *App, instance string) *Tree {
	t.Helper()
	v, ok := NewTree(treeCmd).(*Tree)
	require.True(t, ok)
	v.SetInstance(instance)
	require.NoError(t, a.inject(v, true))

	return v
}

// buildTreeRepo lays out a worktree with one root file and one subdirectory of two files.
func buildTreeRepo(t *testing.T) string {
	t.Helper()
	dir := buildStatusRepo(t)
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "src"), 0o750))
	writeFile(t, dir, "src/main.go", "package main\n")
	writeFile(t, dir, "src/util.go", "package main\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "add src")

	return dir
}

func treeCells(t *testing.T, v *Tree, name string) []string {
	t.Helper()
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		cells := make([]string, 0, 3)
		for col := range 3 {
			cells = append(cells, strings.TrimSpace(v.GetTable().GetCell(row, col).Text))
		}
		if cells[0] == name || cells[0] == name+"/" {
			return cells
		}
	}
	require.FailNowf(t, "tree row not found", "name %q", name)

	return nil
}

func treeColumn(v *Tree, col int) []string {
	values := make([]string, 0, v.GetTable().GetRowCount()-1)
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		values = append(values, strings.TrimSpace(v.GetTable().GetCell(row, col).Text))
	}

	return values
}
