// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type borderTarget interface {
	GetBorderColor() tcell.Color
	GetBorderAttributes() tcell.AttrMask
	GetBackgroundColor() tcell.Color
	SetBorderStyle(style tcell.Style) *tview.Box
}

type focusWatch interface {
	SetFocusFunc(callback func()) *tview.Box
	SetBlurFunc(callback func()) *tview.Box
	HasFocus() bool
}

// FocusBorder mirrors derailed/tview's Box.SetBorderFocusColor: target's border
// takes color while watch, usually target itself, holds focus.
func FocusBorder(target borderTarget, watch focusWatch, color tcell.Color) {
	base := tcell.StyleDefault.
		Foreground(target.GetBorderColor()).
		Background(target.GetBackgroundColor()).
		Attributes(target.GetBorderAttributes())
	focused := base.Foreground(color)
	watch.SetFocusFunc(func() { target.SetBorderStyle(focused) })
	watch.SetBlurFunc(func() { target.SetBorderStyle(base) })
	if watch.HasFocus() {
		target.SetBorderStyle(focused)
	}
}
