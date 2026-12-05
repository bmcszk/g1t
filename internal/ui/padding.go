// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui

import (
	"strings"
	"unicode"

	"github.com/rivo/tview"

	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/render"
)

// MaxyPad tracks uniform column padding.
type MaxyPad []int

// ComputeMaxColumns figures out column max size and necessary padding.
func ComputeMaxColumns(pads MaxyPad, sortColName string, t *model1.TableData) {
	const colPadding = 1

	for i, n := range t.ColumnNames(true) {
		pads[i] = len(n)
		if n == sortColName {
			pads[i] += 2
		}
	}

	var row int
	t.RowsRange(func(_ int, re model1.RowEvent) bool {
		for index, field := range re.Row.Fields {
			width := tview.TaggedStringWidth(field) + colPadding
			if index < len(pads) && width > pads[index] {
				pads[index] = width
			}
		}
		row++
		return true
	})
}

// IsASCII checks if table cell has all ascii characters.
func IsASCII(s string) bool {
	for i := range s {
		if s[i] > unicode.MaxASCII {
			return false
		}
	}
	return true
}

// Pad a string up to the given width or truncates if greater; a tagged value is measured by its visible width.
func Pad(s string, width int) string {
	w := tview.TaggedStringWidth(s)
	if w == width {
		return s
	}
	if w > width {
		return render.Truncate(s, width)
	}
	return s + strings.Repeat(" ", width-w)
}
