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

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/ui"
)

// splashFrame is the terminal the splash layout test draws on: tall enough for the menu band and the whole cat.
const (
	splashFrameWidth  = 120
	splashFrameHeight = 36
)

func TestSplash_LogoDrawsTheOwnersCat(t *testing.T) {
	// given
	styles := config.NewStyles()

	// when
	s := ui.NewSplash(styles, "v9.9.9")

	// then
	art := strings.Join(paddedArt(expectedCatArt, expectedCatWidth), "\n[#ffa500::b]")
	assert.Equal(t, "\n\n[#ffa500::b]"+art+"\n", splashLogo(s).GetText(false))
}

// TestSplash_ArtStaysOutOfTheMenuBand pins the first-frames fix (g1t-swwj, 2026-12-07). The main page's menu occupies
// the header band - LogoArtHeight art rows plus the logo's status row - and the splash page is drawn after it, so any
// splash ink in that band is a race against the menu hints. The band stays blank and the cat starts below it.
func TestSplash_ArtStaysOutOfTheMenuBand(t *testing.T) {
	// given a splash laid out on a terminal with room for the menu band and the whole cat
	screen := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, screen.Init())
	defer screen.Fini()
	screen.SetSize(splashFrameWidth, splashFrameHeight)
	s := ui.NewSplash(config.NewStyles(), "v9.9.9")
	s.SetRect(0, 0, splashFrameWidth, splashFrameHeight)

	// when it draws
	s.Draw(screen)

	// then the menu band is blank, the logo block starts below it, and the cat is painted below it
	band := ui.LogoArtHeight + 1
	for y := range band {
		assert.Empty(t, strings.TrimSpace(screenRow(screen, y)), "menu band row %d", y)
	}
	_, logoY, _, _ := splashLogo(s).GetRect()
	assert.GreaterOrEqual(t, logoY, band)
	below := screenRows(screen, band, splashFrameHeight)
	assert.Contains(t, below, "_/\\")
	assert.Contains(t, below, "(__|__)")
}

func TestNewSplash(t *testing.T) {
	s := ui.NewSplash(config.NewStyles(), "bozo")

	x, y, w, h := s.GetRect()
	assert.Equal(t, 0, x)
	assert.Equal(t, 0, y)
	assert.Equal(t, 15, w)
	assert.Equal(t, 10, h)
}

func TestSplash_RevisionTakesItsColorFromTheSkin(t *testing.T) {
	// given a skin whose logo accent is not the terminal's palette red
	styles := config.NewStyles()
	styles.G1t.Body.LogoColor = "#123456"

	// when
	s := ui.NewSplash(styles, "v9.9.9")

	// then
	rev := s.GetItem(2).(*tview.TextView).GetText(false)
	assert.Contains(t, rev, "#123456")
	assert.NotContains(t, rev, "[red")
}

// splashLogo is the splash's art view: the page reserves the menu band first, so the art sits at index 1.
func splashLogo(s *ui.Splash) *tview.TextView {
	return s.GetItem(1).(*tview.TextView)
}

// screenRow reads one drawn screen row back as a string.
func screenRow(s tcell.Screen, y int) string {
	var row strings.Builder
	for x := range splashFrameWidth {
		r, _, _, _ := s.GetContent(x, y)
		row.WriteRune(r)
	}

	return row.String()
}

// screenRows reads the drawn screen from row y down to the bottom.
func screenRows(s tcell.Screen, y, height int) string {
	rows := make([]string, 0, height-y)
	for row := y; row < height; row++ {
		rows = append(rows, screenRow(s, row))
	}

	return strings.Join(rows, "\n")
}
