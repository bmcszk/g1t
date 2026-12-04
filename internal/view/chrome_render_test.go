// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/ui"
)

func renderChrome(t *testing.T, a *App, width, height int) tcell.SimulationScreen {
	t.Helper()
	screen := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, screen.Init())
	t.Cleanup(screen.Fini)
	screen.SetSize(width, height)
	main, ok := a.Main.GetPage("main").(*ui.Flex)
	require.True(t, ok)
	main.SetRect(0, 0, width, height)
	main.Draw(screen)

	return screen
}

func screenRow(screen tcell.SimulationScreen, y, width int) string {
	var row strings.Builder
	for x := range width {
		r, _, _, _ := screen.GetContent(x, y)
		row.WriteRune(r)
	}

	return row.String()
}

func TestChromeRendersMenuLogoAndCrumbs(t *testing.T) {
	// given
	a, main, _ := newHeaderTestApp(t)
	a.Menu().HydrateMenu(model.MenuHints{
		{Mnemonic: "a", Description: "Aliases", Visible: true},
		{Mnemonic: "d", Description: "Describe", Visible: true},
	})
	art := a.Logo().Logo().GetText(false)

	// when
	screen := renderChrome(t, a, 120, 20)

	// then
	assert.Contains(t, art, "#ffa500")
	assert.Contains(t, screenRow(screen, 0, 120), "<a>")
	assert.Contains(t, screenRow(screen, 0, 120), "Aliases")
	assert.Contains(t, screenRow(screen, 1, 120), "<d>")
	header, ok := main.ItemAt(0).(*tview.Flex)
	require.True(t, ok)
	assert.Same(t, a.Menu(), header.GetItem(0))
	assert.Same(t, a.Logo(), header.GetItem(1))
	assert.Same(t, a.Crumbs(), main.ItemAt(2))
}

func TestChromeInsertsPromptAboveContentWhenBufferActivates(t *testing.T) {
	// given
	a, main, _ := newHeaderTestApp(t)
	require.Equal(t, 4, main.GetItemCount())

	// when
	a.BufferActive(true, model.CommandBuffer)

	// then
	assert.Equal(t, 5, main.GetItemCount())
	assert.Same(t, a.Prompt(), main.ItemAt(1))
}

func TestChromePromptRendersCommandLine(t *testing.T) {
	// given
	a, main, _ := newHeaderTestApp(t)
	a.Menu().HydrateMenu(model.MenuHints{{Mnemonic: "a", Description: "Aliases", Visible: true}})
	a.Prompt().SetModel(a.CmdBuff())
	a.CmdBuff().AddListener(a.Prompt())
	for _, r := range ":help" {
		a.CmdBuff().Add(r)
	}
	a.BufferActive(true, model.CommandBuffer)
	require.Same(t, a.Prompt(), main.ItemAt(1))
	main.SetRect(0, 0, 120, 20)

	// when
	screen := renderChrome(t, a, 120, 20)

	// then
	assert.Contains(t, a.Prompt().GetText(false), "help")
	assert.Contains(t, allScreenText(screen, 120, 20), "help")
}

func allScreenText(screen tcell.SimulationScreen, width, height int) string {
	var buff strings.Builder
	for y := range height {
		buff.WriteString(screenRow(screen, y, width))
		buff.WriteRune('\n')
	}

	return buff.String()
}
