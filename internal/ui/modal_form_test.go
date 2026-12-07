// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui_test

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/ui"
)

func newModalScreen(t *testing.T, width, height int) tcell.SimulationScreen {
	t.Helper()
	screen := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, screen.Init())
	t.Cleanup(screen.Fini)
	screen.SetSize(width, height)

	return screen
}

func modalScreenText(screen tcell.SimulationScreen, width, height int) string {
	var buff strings.Builder
	for y := range height {
		for x := range width {
			r, _, _, _ := screen.GetContent(x, y)
			buff.WriteRune(r)
		}
		buff.WriteRune('\n')
	}

	return buff.String()
}

func TestModalFormDrawsTitleMessageAndForm(t *testing.T) {
	// given
	form := tview.NewForm()
	form.AddInputField("Name", "", 10, nil, nil)
	modal := ui.NewModalForm("<confirm>", form)
	modal.SetText("Delete this resource?")
	screen := newModalScreen(t, 100, 30)

	// when
	modal.Draw(screen)

	// then
	text := modalScreenText(screen, 100, 30)
	assert.Contains(t, text, "<confirm>")
	assert.Contains(t, text, "Delete this resource?")
	assert.Contains(t, text, "Name")
	_, _, _, formHeight := form.GetRect()
	assert.Equal(t, form.GetFormItemCount(), formHeight)
}

func TestModalFormCentersItselfOnScreen(t *testing.T) {
	// given
	modal := ui.NewModalForm("<confirm>", tview.NewForm())
	screen := newModalScreen(t, 100, 30)

	// when
	modal.Draw(screen)

	// then
	x, _, width, _ := modal.GetRect()
	assert.Equal(t, (100-width)/2, x)
}

func TestModalFormDelegatesFocusToItsForm(t *testing.T) {
	// given
	form := tview.NewForm()
	modal := ui.NewModalForm("<confirm>", form)
	var focused tview.Primitive

	// when
	modal.Focus(func(p tview.Primitive) { focused = p })

	// then
	assert.Same(t, form, focused)
	assert.Equal(t, modal.HasFocus(), form.HasFocus())
}

func TestModalFormEscapeReportsCancelledDone(t *testing.T) {
	// given
	form := tview.NewForm()
	form.AddButton("OK", func() {})
	modal := ui.NewModalForm("<confirm>", form)
	var (
		index int
		label string
	)
	modal.SetDoneFunc(func(i int, l string) { index, label = i, l })
	var focus func(p tview.Primitive)
	focus = func(p tview.Primitive) { p.Focus(focus) }
	modal.Focus(focus)

	// when
	modal.InputHandler()(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone), focus)

	// then
	assert.Equal(t, -1, index)
	assert.Empty(t, label)
}
