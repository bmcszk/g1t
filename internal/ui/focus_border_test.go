// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui_test

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"

	"github.com/bmcszk/g1t/internal/ui"
)

func TestFocusBorderTintsBorderWhileFocused(t *testing.T) {
	// given
	box := tview.NewBox()
	box.SetBorder(true)
	box.SetBorderColor(tcell.ColorWhite)
	ui.FocusBorder(box, box, tcell.ColorRed)

	// when
	box.Focus(func(tview.Primitive) {})

	// then
	assert.Equal(t, tcell.ColorRed, box.GetBorderColor())
}

func TestFocusBorderRestoresBaseColorOnBlur(t *testing.T) {
	// given
	box := tview.NewBox()
	box.SetBorder(true)
	box.SetBorderColor(tcell.ColorWhite)
	ui.FocusBorder(box, box, tcell.ColorRed)
	box.Focus(func(tview.Primitive) {})

	// when
	box.Blur()

	// then
	assert.Equal(t, tcell.ColorWhite, box.GetBorderColor())
}

func TestFocusBorderTintsBorderWhenWatchedChildTakesFocus(t *testing.T) {
	// given
	pane := tview.NewFlex()
	pane.SetBorder(true)
	pane.SetBorderColor(tcell.ColorWhite)
	content := tview.NewBox()
	pane.AddItem(content, 0, 1, true)
	ui.FocusBorder(pane, content, tcell.ColorRed)

	// when
	content.Focus(func(tview.Primitive) {})

	// then
	assert.Equal(t, tcell.ColorRed, pane.GetBorderColor())
}
