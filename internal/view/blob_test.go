// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBlob_ListsNumberedLines(t *testing.T) {
	// given
	dir := buildTreeRepo(t)
	t.Chdir(dir)
	v := launchBlobAt(t, "HEAD:src/main.go")

	// when
	row := blobCells(t, v, 1)

	// then
	assert.Equal(t, []string{"1", "package main"}, row)
}

func TestBlob_ShowsOneRowForABinaryFile(t *testing.T) {
	// given
	dir := buildStatusRepo(t)
	writeFile(t, dir, "raw.bin", "\x00alpha\x00beta\n")
	runGit(t, dir, "add", "raw.bin")
	runGit(t, dir, "commit", "-q", "-m", "add binary")
	t.Chdir(dir)

	// when
	v := launchBlobAt(t, "HEAD:raw.bin")

	// then
	require.Equal(t, 2, v.GetTable().GetRowCount())
	assert.Equal(t, []string{"", "binary file"}, blobCells(t, v, 1))
}

func TestBlob_EnterOpensTheBlame(t *testing.T) {
	// given
	dir := buildTreeRepo(t)
	t.Chdir(dir)
	a := newViewApp(t)
	v := launchBlobIn(t, a, "HEAD:src/main.go")

	// when
	pressKey(t, v.Actions(), tcell.KeyEnter)

	// then
	blame, ok := a.Content.Current().(*Blame)
	require.True(t, ok)
	assert.Equal(t, "HEAD:src/main.go", blame.GetTable().Extras)
}

func TestBlob_ReportsABareOpenWithoutAPath(t *testing.T) {
	// given
	dir := buildTreeRepo(t)
	t.Chdir(dir)

	// when
	v := launchBlobAt(t, "")

	// then
	assert.Contains(t, flashText(t, v), "needs a path")
	assert.LessOrEqual(t, v.GetTable().GetRowCount(), 1)
}

// ----------------------------------------------------------------------------
// Helpers...

func launchBlobAt(t *testing.T, instance string) *Blob {
	t.Helper()

	return launchBlobIn(t, newViewApp(t), instance)
}

func launchBlobIn(t *testing.T, a *App, instance string) *Blob {
	t.Helper()
	v, ok := NewBlob(blobCmd).(*Blob)
	require.True(t, ok)
	v.SetInstance(instance)
	require.NoError(t, a.inject(v, true))

	return v
}

func blobCells(t *testing.T, v *Blob, row int) []string {
	t.Helper()
	cells := make([]string, 0, 2)
	for col := range 2 {
		cells = append(cells, strings.TrimSpace(v.GetTable().GetCell(row, col).Text))
	}

	return cells
}
