// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"
	"strconv"

	"github.com/gdamore/tcell/v2"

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
	r.Fields = append(r.Fields, lineNumber(res.Old), lineNumber(res.New), res.Text)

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
	switch kind {
	case diffKindAdd:
		return tcell.ColorGreen
	case diffKindDel:
		return tcell.ColorRed
	case diffKindHunkHdr:
		return tcell.ColorYellow
	case diffKindFileHdr:
		return tcell.ColorAqua
	default:
		return model1.StdColor
	}
}

func lineNumber(no int) string {
	if no == 0 {
		return ""
	}

	return strconv.Itoa(no)
}

// DiffRes is one rendered patch line; ID is the row identity the view resolves a selection back through.
type DiffRes struct {
	ID   string
	Kind string
	Old  int
	New  int
	Text string
}
