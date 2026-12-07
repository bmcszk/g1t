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
	assert.Equal(t, []string{"OLD", "NEW", "TEXT", "OLD", "NEW", "TEXT"}, names)
}

func TestDiffSide_RendersAPairIntoTwoHalves(t *testing.T) {
	// given
	res := render.SideRes{ID: "a.txt:4", OldNo: 2, OldText: "line02", NewNo: 2, NewText: "LINE02"}

	// when
	row := model1.NewRow(0)
	require.NoError(t, render.NewDiffSide(nil).Render(res, "/repo", &row))

	// then
	assert.Equal(t, model1.Fields{"2", "", "line02", "", "2", "LINE02"}, row.Fields)
	assert.Equal(t, "a.txt:4", row.ID)
}

func TestDiffSide_RendersASingleSidedRowInTheUnifiedSlot(t *testing.T) {
	// given a hunk header has no half of its own
	res := render.SideRes{ID: "a.txt:6", OldText: "@@ -1,5 +1,5 @@"}

	// when
	row := model1.NewRow(0)
	require.NoError(t, render.NewDiffSide(nil).Render(res, "/repo", &row))

	// then
	assert.Equal(t, model1.Fields{"", "", "@@ -1,5 +1,5 @@", "", "", ""}, row.Fields)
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

	// when / then the three columns of the old half are red and the three of the new half green
	for col := range 3 {
		assert.Equal(t, tcell.ColorRed, side.FieldColor(row, col), "old half column %d", col)
	}
	for col := 3; col < 6; col++ {
		assert.Equal(t, tcell.ColorGreen, side.FieldColor(row, col), "new half column %d", col)
	}
}

func TestDiffSide_LeavesAContextHalfToTheRowColor(t *testing.T) {
	// given a context line shown on both halves
	side := render.NewDiffSide(map[string]render.SideKinds{"a.txt:3": {Old: "context", New: "context"}})
	row := model1.NewRow(0)
	row.ID = "a.txt:3"

	// when / then no half claims a color of its own
	for col := range 6 {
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
