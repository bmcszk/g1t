// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render_test

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/render"
)

func TestDiffSide_HeaderNamesBothHalves(t *testing.T) {
	// when
	h := render.NewDiffSide(nil).Header("/repo")

	// then
	var names []string
	for _, col := range h {
		names = append(names, col.Name)
	}
	assert.Equal(t, []string{"OLD", "TEXT", "NEW", "TEXT"}, names)
}

func TestDiffSide_RendersAPairIntoTwoHalves(t *testing.T) {
	// given
	res := render.SideRes{ID: "a.txt:4", OldNo: 2, OldText: "line02", NewNo: 2, NewText: "LINE02"}

	// when
	row := model1.NewRow(0)
	require.NoError(t, render.NewDiffSide(nil).Render(res, "/repo", &row))

	// then
	assert.Equal(t, model1.Fields{"2", "line02", "2", "LINE02"}, row.Fields)
	assert.Equal(t, "a.txt:4", row.ID)
}

func TestDiffSide_RendersASingleSidedRowInTheUnifiedSlot(t *testing.T) {
	// given a hunk header has no half of its own
	res := render.SideRes{ID: "a.txt:6", OldText: "@@ -1,5 +1,5 @@"}

	// when
	row := model1.NewRow(0)
	require.NoError(t, render.NewDiffSide(nil).Render(res, "/repo", &row))

	// then
	assert.Equal(t, model1.Fields{"", "@@ -1,5 +1,5 @@", "", ""}, row.Fields)
}

func TestDiffSide_RefusesAPayloadOfAnotherType(t *testing.T) {
	// given
	row := model1.NewRow(0)

	// when
	err := render.NewDiffSide(nil).Render(render.DiffRes{ID: "a.txt:1"}, "/repo", &row)

	// then
	assert.ErrorContains(t, err, "expected SideRes, but got")
}

func TestDiffSide_ColorsEachHalfByTheKindItHolds(t *testing.T) {
	// given one rewritten line: the old half is a deletion and the new half an addition
	side := render.NewDiffSide(map[string]render.SideKinds{"a.txt:4": {Old: "del", New: "add"}})
	row := model1.NewRow(0)
	row.ID = "a.txt:4"

	// when / then the two columns of the old half are red and the two of the new half green
	for col := range 2 {
		assert.Equal(t, tcell.ColorRed, side.FieldColor(row, col), "old half column %d", col)
	}
	for col := 2; col < 4; col++ {
		assert.Equal(t, tcell.ColorGreen, side.FieldColor(row, col), "new half column %d", col)
	}
}

func TestDiffSide_LeavesAContextHalfToTheRowColor(t *testing.T) {
	// given a context line shown on both halves
	side := render.NewDiffSide(map[string]render.SideKinds{"a.txt:3": {Old: "context", New: "context"}})
	row := model1.NewRow(0)
	row.ID = "a.txt:3"

	// when / then no half claims a color of its own
	for col := range 4 {
		assert.Equal(t, tcell.ColorDefault, side.FieldColor(row, col))
	}
}

func TestDiffSide_LeavesAnUnknownRowToTheRowColor(t *testing.T) {
	// given a row the side map never saw
	side := render.NewDiffSide(nil)
	row := model1.NewRow(0)
	row.ID = "stat:a.txt"

	// when / then
	assert.Equal(t, tcell.ColorDefault, side.FieldColor(row, 2))
}

func TestDiffSide_RendersAWordDiffRowsTokensIntoTheirOwnHalves(t *testing.T) {
	// given a word-diff row whose old half is the removed word and whose new half is the added one, each carrying the
	// role its 9x5l span names
	res := render.SideRes{
		ID:       "a.txt:4",
		OldNo:    2,
		OldText:  "line02",
		OldSpans: []render.DiffSpan{{Kind: "del", Text: "line02"}},
		NewNo:    2,
		NewText:  "LINE02",
		NewSpans: []render.DiffSpan{{Kind: "add", Text: "LINE02"}},
	}

	// when
	row := model1.NewRow(0)
	require.NoError(t, render.NewDiffSide(nil).Render(res, "/repo", &row))

	// then each half paints its own tokens in the color of their kind, so the removed word reads red on the left and
	// the added word green on the right
	assert.Equal(t, model1.Fields{"2", "[red]line02[-]", "2", "[green]LINE02[-]"}, row.Fields)
}

func TestDiffSide_KeepsAContextTokenUntaggedInItsHalf(t *testing.T) {
	// given a word-diff row that rewrites one word inside a line, so both halves carry the untouched context
	res := render.SideRes{
		ID:       "a.txt:4",
		OldNo:    4,
		OldText:  "name=old",
		OldSpans: []render.DiffSpan{{Kind: "context", Text: "name="}, {Kind: "del", Text: "old"}},
		NewNo:    4,
		NewText:  "name=new",
		NewSpans: []render.DiffSpan{{Kind: "context", Text: "name="}, {Kind: "add", Text: "new"}},
	}

	// when
	row := model1.NewRow(0)
	require.NoError(t, render.NewDiffSide(nil).Render(res, "/repo", &row))

	// then a context token claims no color of its own and inherits the half's, while the changed tokens keep theirs
	assert.Equal(t, model1.Fields{"4", "name=[red]old[-]", "4", "name=[green]new[-]"}, row.Fields)
}
