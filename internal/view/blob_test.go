// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/ui"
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
	content := "\x00alpha\x00beta\n"
	writeFile(t, dir, "raw.bin", content)
	runGit(t, dir, "add", "raw.bin")
	runGit(t, dir, "commit", "-q", "-m", "add binary")
	t.Chdir(dir)

	// when
	v := launchBlobAt(t, "HEAD:raw.bin")

	// then
	require.Equal(t, 2, v.GetTable().GetRowCount())
	assert.Equal(t, []string{"", fmt.Sprintf("binary file, %d bytes", len(content))}, blobCells(t, v, 1))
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

// ----------------------------------------------------------------------------
// Wrap..

func TestBlob_WrapPaintsALongLineAsPhysicalRowsAt80Columns(t *testing.T) {
	// given one committed 200-cell line, on an 80-column viewport
	v := launchWideBlob(t)
	v.GetTable().SetRect(0, 0, wrapScreenWidth, wrapScreenHeight)

	// when
	pressKey(t, v.Actions(), ui.KeyL)

	// then the line is painted as three physical rows, none of them wider than the column, the indent on the
	// continuations, and nothing of the line is lost
	pieces := blobPieces(t, v, wideLine)
	require.Len(t, pieces, 3)
	column := v.GetTable().TextWidth(blobLineCol)
	for i, piece := range pieces {
		assert.LessOrEqual(t, tview.TaggedStringWidth(piece), column, "physical row %d overflows the column", i)
	}
	for i, piece := range pieces[1:] {
		require.True(t, strings.HasPrefix(piece, wrapIndentText()), "continuation %d carries the indent", i)
		assert.NotEmpty(t, strings.TrimPrefix(piece, wrapIndentText()), "continuation %d carries content", i)
	}
	joined := pieces[0]
	for _, piece := range pieces[1:] {
		joined += strings.TrimPrefix(piece, wrapIndentText())
	}
	assert.Equal(t, wideLine, joined)
}

func TestBlob_WrapKeepsTheLineNumberOnTheFirstPhysicalRowOnly(t *testing.T) {
	// given the wrapped blob on an 80-column viewport
	v := launchWideBlob(t)
	v.GetTable().SetRect(0, 0, wrapScreenWidth, wrapScreenHeight)
	pressKey(t, v.Actions(), ui.KeyL)
	require.Len(t, blobPieces(t, v, wideLine), 3)

	// when the gutters of the physical rows are read
	first := blobRowWith(t, v, wideLine)
	gutters := make([]string, 0, 3)
	for row := first; row < first+3; row++ {
		gutters = append(gutters, strings.TrimSpace(v.GetTable().GetCell(row, 0).Text))
	}

	// then only the first physical row carries the line number
	assert.Equal(t, []string{"1", "", ""}, gutters)
}

func TestBlob_WrapOffRestoresOneRowPerLine(t *testing.T) {
	// given a wrapped blob and the row count it paints
	v := launchWideBlob(t)
	v.GetTable().SetRect(0, 0, wrapScreenWidth, wrapScreenHeight)
	pressKey(t, v.Actions(), ui.KeyL)
	wrapped := v.GetTable().GetRowCount()

	// when the wrap is turned off again
	pressKey(t, v.Actions(), ui.KeyL)

	// then every line is back to one row, clipped as before
	assert.Len(t, blobPieces(t, v, wideLine), 1)
	assert.Equal(t, wrapped-2, v.GetTable().GetRowCount())
}

func TestBlob_HintsTheWrapToggle(t *testing.T) {
	// given a blob view
	v := launchWideBlob(t)

	// when
	hh := v.Hints()
	mnemonics := make([]string, 0, len(hh))
	for _, h := range hh {
		mnemonics = append(mnemonics, h.Mnemonic)
	}

	// then the wrap toggle is offered under the ruled key
	assert.Contains(t, mnemonics, tcell.KeyNames[ui.KeyL])
}

func launchWideBlob(t *testing.T) *Blob {
	t.Helper()
	dir := buildStatusRepo(t)
	writeFile(t, dir, "wide.txt", wideLine+"\n")
	runGit(t, dir, "add", "wide.txt")
	runGit(t, dir, "commit", "-q", "-m", "wide line")
	t.Chdir(dir)

	return launchBlobAt(t, "HEAD:wide.txt")
}

// blobPieces returns the texts a blob line is painted as: the row holding its own text, then every following row that
// carries the same row identity.
func blobPieces(t *testing.T, v *Blob, text string) []string {
	t.Helper()
	first := blobRowWith(t, v, text)
	id, ok := v.GetTable().GetRowID(first)
	require.True(t, ok)
	pieces := []string{columnsOf(t, v, first)}
	for row := first + 1; row < v.GetTable().GetRowCount(); row++ {
		next, ok := v.GetTable().GetRowID(row)
		if !ok || next != id {
			break
		}
		pieces = append(pieces, columnsOf(t, v, row))
	}

	return pieces
}

func blobRowWith(t *testing.T, v *Blob, text string) int {
	t.Helper()
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		if strings.HasPrefix(columnsOf(t, v, row), text[:10]) {
			return row
		}
	}
	require.FailNowf(t, "blob row not found", "text %q", text)

	return 0
}

func columnsOf(t *testing.T, v *Blob, row int) string {
	t.Helper()

	return strings.TrimRight(v.GetTable().GetCell(row, blobTextCol).Text, " ")
}
