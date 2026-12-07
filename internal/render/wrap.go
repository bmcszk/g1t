// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"strings"

	"github.com/rivo/tview"
)

// ContinueMark prefixes a wrapped continuation row: a plain Unicode arrow, like the table's own sort indicators, so a
// terminal without an icon font still shows where a wrapped line goes on.
const ContinueMark = "\u21b3"

// WrapIndent is the prefix a continuation row starts with: two spaces and ContinueMark.
const WrapIndent = "  " + ContinueMark

// WrapRows splits each line into the physical rows a wrap at width paints: the line's own start first, then the rest
// under indent, which is what tells a reader the piece belongs to the line above. Width is the cells one physical row may
// fill, indent included, so no piece of a wrapped line is wider than the column it is painted in. A width that cannot
// hold the indent leaves every line on one row, so the draw keeps its clip instead of painting empty pieces.
func WrapRows(lines []string, width int, indent string) [][]string {
	rows := make([][]string, 0, len(lines))
	inner := width - tview.TaggedStringWidth(indent)
	for _, line := range lines {
		rows = append(rows, wrapLine(line, inner, indent))
	}

	return rows
}

// wrapLine is one line's physical rows: the chunks tview splits at inner, the continuation chunks carrying the indent.
func wrapLine(line string, inner int, indent string) []string {
	if inner <= 0 || tview.TaggedStringWidth(line) <= inner {
		return []string{line}
	}
	chunks := tview.WordWrap(line, inner)
	rows := make([]string, 1, len(chunks))
	rows[0] = chunks[0]
	for _, chunk := range chunks[1:] {
		rows = append(rows, indent+strings.TrimLeft(chunk, " "))
	}

	return rows
}
