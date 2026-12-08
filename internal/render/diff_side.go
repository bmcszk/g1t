// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"

	"github.com/gdamore/tcell/v2"

	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/resource"
)

const (
	diffKindContext = "context"

	diffSideColumns = 4
)

var defaultDiffSideHeader = model1.Header{
	model1.HeaderColumn{Name: diffColOld},
	model1.HeaderColumn{Name: diffColText},
	model1.HeaderColumn{Name: diffColNew},
	model1.HeaderColumn{Name: diffColText},
}

// SideKinds names the role each half of one paired row plays, which is what colors that half.
type SideKinds struct {
	Old string
	New string
}

// DiffSide renders one pair per row: the old half in the first two columns, the new half in the last two, so a rewrite
// reads left to right. Each half carries its own file's line number - the left half is the old file, the right half the
// new one - so the other file's number would stand over a side it does not describe. Color follows the half, which a
// single row color cannot express.
type DiffSide struct {
	Base

	kinds map[string]SideKinds
}

// NewDiffSide returns a renderer over the kind each half of a row holds.
func NewDiffSide(kinds map[string]SideKinds) *DiffSide {
	return &DiffSide{kinds: kinds}
}

// Header returns a header row.
func (DiffSide) Header(string) model1.Header {
	return defaultDiffSideHeader
}

// Render renders one pair to screen; a single-sided row fills the old half only, which is where the unified text column
// sits, so a header still reads in one place.
func (*DiffSide) Render(o resource.Object, _ string, r *model1.Row) error {
	res, ok := o.(SideRes)
	if !ok {
		return fmt.Errorf("expected SideRes, but got %T", o)
	}
	r.ID = res.ID
	r.Fields = append(r.Fields, lineNumber(res.OldNo), res.OldCell(), lineNumber(res.NewNo), res.NewCell())

	return nil
}

// FieldColor colors one field of a pair by the kind its half holds, so the deletion half and the addition half of a
// rewrite are painted differently.
func (d *DiffSide) FieldColor(row model1.Row, col int) tcell.Color {
	kinds, ok := d.kinds[row.ID]
	if !ok {
		return tcell.ColorDefault
	}
	if col < diffSideColumns/2 {
		return halfColor(kinds.Old)
	}

	return halfColor(kinds.New)
}

// halfColor is the color of one half; a context half claims none, so the row color stands there.
func halfColor(kind string) tcell.Color {
	if kind == "" || kind == diffKindContext {
		return tcell.ColorDefault
	}

	return diffColor(kind)
}

// SideRes is one row of a side-by-side patch. A paired row fills both halves; a single-sided row — a file or hunk header —
// fills the old half only. A word-diff row fills both halves from its own tokens, each half carrying the spans that color
// them, so the removal reads on the old side and the addition on the new one.
type SideRes struct {
	ID       string
	OldNo    int
	OldText  string
	OldSpans []DiffSpan
	NewNo    int
	NewText  string
	NewSpans []DiffSpan
}

// OldCell is the text the old half paints: a word-diff half's own tokens each in the color of their kind, and every other
// row as it was handed in.
func (res *SideRes) OldCell() string {
	return spanCellText(res.OldText, res.OldSpans)
}

// NewCell is OldCell for the new half.
func (res *SideRes) NewCell() string {
	return spanCellText(res.NewText, res.NewSpans)
}
