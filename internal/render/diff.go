// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/resource"
)

const (
	diffColOld  = "OLD"
	diffColNew  = "NEW"
	diffColText = "TEXT"

	diffKindAdd     = "add"
	diffKindDel     = "del"
	diffKindHunkHdr = "hunkhdr"
	diffKindFileHdr = "filehdr"
)

var defaultDiffHeader = model1.Header{
	model1.HeaderColumn{Name: diffColOld},
	model1.HeaderColumn{Name: diffColNew},
	model1.HeaderColumn{Name: diffColText},
}

// Diff renders one patch line per row; the row kind lives outside the row, keyed by its identity, so a filter cannot
// desynchronize the two.
type Diff struct {
	Base

	kinds map[string]string
}

// NewDiff returns a renderer over the kind the view recorded for each row identity.
func NewDiff(kinds map[string]string) *Diff {
	return &Diff{kinds: kinds}
}

// Header returns a header row.
func (Diff) Header(string) model1.Header {
	return defaultDiffHeader
}

// Render renders one patch line to screen.
func (*Diff) Render(o resource.Object, _ string, r *model1.Row) error {
	res, ok := o.(DiffRes)
	if !ok {
		return fmt.Errorf("expected DiffRes, but got %T", o)
	}
	r.ID = res.ID
	r.Fields = append(r.Fields, lineNumber(res.Old), lineNumber(res.New), res.CellText())

	return nil
}

// ColorerFunc colors a row by the kind of line it holds.
func (d *Diff) ColorerFunc() model1.ColorerFunc {
	return func(_ string, _ model1.Header, re *model1.RowEvent) tcell.Color {
		if re == nil {
			return model1.StdColor
		}

		return diffColor(d.kinds[re.Row.ID])
	}
}

func diffColor(kind string) tcell.Color {
	color, ok := tcell.ColorNames[diffColorName(kind)]
	if !ok {
		return model1.StdColor
	}

	return color
}

// diffColorName names the color a line kind claims, so the row colorer and the tag of a word-diff span read the same
// place; a context kind claims none and inherits the color of the row it sits on.
func diffColorName(kind string) string {
	switch kind {
	case diffKindAdd:
		return "green"
	case diffKindDel:
		return "red"
	case diffKindHunkHdr:
		return "yellow"
	case diffKindFileHdr:
		return "aqua"
	default:
		return ""
	}
}

func lineNumber(no int) string {
	if no == 0 {
		return ""
	}

	return strconv.Itoa(no)
}

// DiffRes is one rendered patch line; ID is the row identity the view resolves a selection back through. A word-diff
// line carries its intra-line spans, which each paint in the color of their own kind; Text stays the line as git printed
// it, so a row can still be read, wrapped, or expanded whole.
type DiffRes struct {
	ID    string
	Kind  string
	Old   int
	New   int
	Text  string
	Spans []DiffSpan
}

// DiffSpan is one intra-line segment of a word diff, carrying the role its own text plays on the row.
type DiffSpan struct {
	Kind string
	Text string
}

// CellText is the text the table paints for this row: a word diff's spans each in the color of their own kind, so a
// merged row shows its removals and additions apart, and every other line as git printed it. The text is escaped, so a
// span that reads like a color tag stays visible at its own width.
func (res *DiffRes) CellText() string {
	return spanCellText(res.Text, res.Spans)
}

// spanCellText is the text one cell paints for a text and the spans a word diff gave it; a text without spans paints as
// it was handed in.
func spanCellText(text string, spans []DiffSpan) string {
	if len(spans) == 0 {
		return text
	}

	var out strings.Builder
	for _, span := range spans {
		name := diffColorName(span.Kind)
		if name == "" {
			out.WriteString(tview.Escape(span.Text))

			continue
		}
		out.WriteString("[" + name + "]" + tview.Escape(span.Text) + "[-]")
	}

	return out.String()
}
