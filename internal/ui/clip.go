// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui

// clipPlan remembers the shape of the table the edge column was last cut for, so a draw of that same shape shows the
// cells it already sized instead of measuring every row again. A big patch holds thousands of rows and a draw happens
// on every keypress; the cut only changes when the viewport or the row count does, or when the cells are rebuilt.
type clipPlan struct {
	width int
	rows  int
	set   bool
}

// stale reports whether the cells must be cut again for a row of width cells and a table of rows rows, and records that
// shape when they must.
func (p *clipPlan) stale(width, rows int) bool {
	if p.set && p.width == width && p.rows == rows {
		return false
	}
	*p = clipPlan{width: width, rows: rows, set: true}

	return true
}

// reset drops the plan, so the next draw cuts the cells a rebuild put the whole text back into.
func (p *clipPlan) reset() {
	p.set = false
}
