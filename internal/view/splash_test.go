// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/ui"
)

// splashFrame is the terminal the boot-paint tests draw on: wide enough for the menu column and the logo column.
const (
	splashFrameWidth  = 120
	splashFrameHeight = 36
)

// newBootSplash lays out a booting session and returns the splash page the app paints first, framed for the test screen.
func newBootSplash(t *testing.T) *ui.Splash {
	t.Helper()
	config.AppContextsDir = t.TempDir()
	a := NewApp(config.NewConfig())
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	a.layout(ctx)

	page, ok := a.Main.GetPage("splash").(*ui.Splash)
	require.True(t, ok, "the splash page is the boot surface")
	page.SetRect(0, 0, splashFrameWidth, splashFrameHeight)

	return page
}

// TestSplash_ArtStartsBelowTheHeaderBand is the first-frames pin on the app side (g1t-swwj, 2026-12-07). The main page's
// header band - the logo art plus its status row - is where the menu hints live, and the splash paints over the whole
// screen first, so its art block has to start at or below that band's bottom row.
func TestSplash_ArtStartsBelowTheHeaderBand(t *testing.T) {
	// given a laid-out boot session and the splash page it shows first
	splash := newBootSplash(t)

	// when the splash draws on the boot frame
	screen := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, screen.Init())
	t.Cleanup(screen.Fini)
	screen.SetSize(splashFrameWidth, splashFrameHeight)
	splash.Draw(screen)

	// then the header band is blank and the owner's whole art block sits below it
	band := ui.LogoBandHeight
	assert.Empty(t, strings.TrimSpace(drawnRows(screen, 0, band)), "the header band stays blank")
	below := drawnRows(screen, band, splashFrameHeight)
	for _, line := range ui.LogoBig {
		assert.Contains(t, below, line)
	}
	assert.Contains(t, below, "Revision")
}

// drawnRows reads the drawn screen from row y down to row height, trimming trailing spaces per row.
func drawnRows(screen tcell.SimulationScreen, y, height int) string {
	rows := make([]string, 0, height-y)
	for row := y; row < height; row++ {
		var line strings.Builder
		for x := range splashFrameWidth {
			r, _, _, _ := screen.GetContent(x, row)
			line.WriteRune(r)
		}
		rows = append(rows, strings.TrimRight(line.String(), " "))
	}

	return strings.Join(rows, "\n")
}
