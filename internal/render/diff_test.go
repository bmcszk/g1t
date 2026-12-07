// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render_test

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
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

func TestDiff_ColorsEachWordDiffSpanByItsOwnKind(t *testing.T) {
	// given a merged word-diff row: the text both sides share, a removed word, and an added word on the one row painted
	res := render.DiffRes{
		ID:    "a.txt:7",
		Kind:  "context",
		Spans: []render.DiffSpan{{Kind: "context", Text: "line"}, {Kind: "del", Text: "02"}, {Kind: "add", Text: "TWO"}},
		Text:  "line[-02-]{+TWO+}",
	}

	// when
	row := model1.NewRow(0)
	require.NoError(t, render.NewDiff(nil).Render(res, "/repo", &row))

	// then the removed and the added span each carry the color of their own kind, and the context span claims none so it
	// keeps the color of the row
	assert.Equal(t, model1.Fields{"", "", "line[red]02[-][green]TWO[-]"}, row.Fields)
}

func TestDiff_KeepsBracketedWordDiffTextVisible(t *testing.T) {
	// given a word-diff token whose text is a tview color tag, which a cell would otherwise swallow
	res := render.DiffRes{ID: "a.txt:7", Kind: "add", Spans: []render.DiffSpan{{Kind: "context", Text: "a [red] b"}}}

	// when
	row := model1.NewRow(0)
	require.NoError(t, render.NewDiff(nil).Render(res, "/repo", &row))

	// then the tag is escaped rather than parsed, so the cell paints the token whole and counts only its visible cells
	assert.Equal(t, "a [red[] b", row.Fields[2])
	assert.Equal(t, len("a [red] b"), tview.TaggedStringWidth(row.Fields[2]))
}
