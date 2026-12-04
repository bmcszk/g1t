// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dialog

import "github.com/gdamore/tcell/v2"

// dropDownListStyle rebuilds the per-color list styles the pre-convergence fork
// accepted (origin: derailed/tview DropDown.SetListStyles).
func dropDownListStyle(fg, bg tcell.Color) tcell.Style {
	return tcell.StyleDefault.Foreground(fg).Background(bg)
}
