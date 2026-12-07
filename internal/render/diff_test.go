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

func TestDiff_HeaderNamesThePatchColumns(t *testing.T) {
	// when
	h := render.NewDiff(nil).Header("/repo")

	// then
	var names []string
	for _, col := range h {
		names = append(names, col.Name)
	}
	assert.Equal(t, []string{"OLD", "NEW", "TEXT"}, names)
}

func TestDiff_RendersOnePatchLineAsARow(t *testing.T) {
	// given
	res := render.DiffRes{ID: "a.txt:3", Kind: "add", New: 3, Text: "+hello"}

	// when
	row := model1.NewRow(0)
	require.NoError(t, render.NewDiff(nil).Render(res, "/repo", &row))

	// then
	assert.Equal(t, model1.Fields{"", "3", "+hello"}, row.Fields)
	assert.Equal(t, "a.txt:3", row.ID)
}

func TestDiff_KeepsBothLineNumbersOnAContextRow(t *testing.T) {
	// given
	res := render.DiffRes{ID: "a.txt:12", Kind: "context", Old: 9, New: 11, Text: " keep"}

	// when
	row := model1.NewRow(0)
	require.NoError(t, render.NewDiff(nil).Render(res, "/repo", &row))

	// then
	assert.Equal(t, model1.Fields{"9", "11", " keep"}, row.Fields)
}

func TestDiff_RefusesAPayloadOfAnotherType(t *testing.T) {
	// given
	row := model1.NewRow(0)

	// when
	err := render.NewDiff(nil).Render(render.CommitRes{SHA: "abc"}, "/repo", &row)

	// then
	assert.ErrorContains(t, err, "expected DiffRes, but got")
}

func TestDiff_ColorsEachRowByItsKind(t *testing.T) {
	// given
	kinds := map[string]string{"a.txt:1": "add", "a.txt:2": "del", "a.txt:3": "hunkhdr", "a.txt:4": "filehdr"}
	colorer := render.NewDiff(kinds).ColorerFunc()

	// when
	colors := make([]tcell.Color, 0, 5)
	for _, id := range []string{"a.txt:1", "a.txt:2", "a.txt:3", "a.txt:4", "a.txt:5"} {
		colors = append(colors, colorer("", nil, &model1.RowEvent{Row: model1.Row{ID: id}}))
	}

	// then
	assert.Equal(t, []tcell.Color{tcell.ColorGreen, tcell.ColorRed, tcell.ColorYellow, tcell.ColorAqua, model1.StdColor}, colors)
}
