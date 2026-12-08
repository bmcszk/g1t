// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui_test

import (
	"strings"
	"sync"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/ui"
)

// expectedCatArt is the owner's cat as it was sent (g1t-swwj, 2026-12-07): the six owner rows, verbatim and ragged on
// the right, 17 columns at the widest - inside LogoWidth / LogoArtHeight. Both surfaces render it through
// rightAlignedArt before drawing, so the pin on the art itself stays the art itself.
const expectedCatArt = ` /\_/\      /\
( o.o )    /o \
 > ^ <    / |\ \
/  |  \==(  | o )
|  |  |   \ |  /
(__|__)    \__/`

// artGrid is the owner's art as one rigid grid (g1t-zy05, 2026-12-08): every row verbatim, padded on the RIGHT to the
// grid's own width, so the internal spacing survives and the block has a straight right edge.
func artGrid(art string) []string {
	lines := strings.Split(art, "\n")
	width := artGridWidth(lines)
	for i, line := range lines {
		lines[i] = line + strings.Repeat(" ", width-runewidth.StringWidth(line))
	}

	return lines
}

// artGridWidth is the grid's own width: the widest of the owner's rows, which every other row is padded to.
func artGridWidth(lines []string) int {
	width := 0
	for _, line := range lines {
		width = max(width, runewidth.StringWidth(line))
	}

	return width
}

// leadingSpaces counts the blank cells before a row's first glyph: the column the owner drew that row's glyphs at.
func leadingSpaces(row string) int {
	return runewidth.StringWidth(row) - runewidth.StringWidth(strings.TrimLeft(row, " "))
}

func expectedLogoText(color string) string {
	lines := artGrid(expectedCatArt)
	for i := range lines {
		lines[i] = "[" + color + "::b]" + lines[i]
	}

	return strings.Join(lines, "\n")
}

// TestLogoArt_BothSizesCarryTheOwnersCat pins the two public art blocks the info/version printers and the splash read
// (g1t-swwj, 2026-12-07): one cat, six rows, both sizes.
func TestLogoArt_BothSizesCarryTheOwnersCat(t *testing.T) {
	// given the art the owner sent
	want := strings.Split(expectedCatArt, "\n")

	// when the two public blocks are read
	// then each one carries the cat
	assert.Equal(t, want, ui.LogoSmall, "header/info art")
	assert.Equal(t, want, ui.LogoBig, "splash art")
}

// TestLogoArtHugsTheRightEdge pins the owner's right-anchoring order for the header (g1t-1gnc, 2026-12-07; restated
// for the rigid grid in g1t-zy05): the art column is the last block of the header, so the grid's right edge is the
// footprint's last column, with nothing after it.
func TestLogoArtHugsTheRightEdge(t *testing.T) {
	// given a header logo on its fixed footprint
	screen := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, screen.Init())
	defer screen.Fini()
	screen.SetSize(ui.LogoWidth, ui.LogoArtHeight+1)
	v := newLogoTestLogo(config.NewStyles(), true)
	v.SetRect(0, 0, ui.LogoWidth, ui.LogoArtHeight+1)

	// when it draws
	v.Draw(screen)

	// then every art row is the owner's row padded to the grid width, the grid flush against the last column
	x0 := ui.LogoWidth - artGridWidth(strings.Split(expectedCatArt, "\n"))
	for y, line := range artGrid(expectedCatArt) {
		assert.Equal(t, strings.Repeat(" ", x0)+line, logoRow(screen, y), "art row %d", y)
	}
}

// TestLogoArtKeepsTheOwnersForm pins the shape g1t-1gnc lost (g1t-zy05, 2026-12-08): each row is the owner's row
// verbatim inside the grid, so its first glyph sits at the column the owner drew it at, measured from the grid's left
// edge - not shifted per line by that row's own raggedness.
func TestLogoArtKeepsTheOwnersForm(t *testing.T) {
	// given a header logo on its fixed footprint
	screen := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, screen.Init())
	defer screen.Fini()
	screen.SetSize(ui.LogoWidth, ui.LogoArtHeight+1)
	v := newLogoTestLogo(config.NewStyles(), true)
	v.SetRect(0, 0, ui.LogoWidth, ui.LogoArtHeight+1)

	// when it draws
	v.Draw(screen)

	// then every row's glyphs keep the owner's columns relative to the grid's left edge
	artRows := strings.Split(expectedCatArt, "\n")
	x0 := ui.LogoWidth - artGridWidth(artRows)
	for y, artRow := range artRows {
		drawn := logoRow(screen, y)[x0:]
		assert.True(t, strings.HasPrefix(drawn, artRow), "art row %d lost its glyphs: %q", y, drawn)
		assert.Equal(t, leadingSpaces(artRow), leadingSpaces(drawn), "art row %d shifted off its owner column", y)
	}
}

// TestLogoArtGridStopsAtItsRightEdge replaces the g1t-1gnc no-trailing-space pin (g1t-zy05, 2026-12-08): trailing
// spaces INSIDE the grid are the owner's form, so what must not exist is anything past the grid's right edge.
func TestLogoArtGridStopsAtItsRightEdge(t *testing.T) {
	// given a header logo
	v := newLogoTestLogo(config.NewStyles(), true)
	gridWidth := artGridWidth(strings.Split(expectedCatArt, "\n"))

	// when the art text it renders is read line by line
	rows := strings.Split(v.Logo().GetText(true), "\n")

	// then every row stops at the grid's right edge, with nothing after it
	require.Len(t, rows, len(artGrid(expectedCatArt)))
	for y, row := range rows {
		assert.Equal(t, gridWidth, runewidth.StringWidth(row), "art row %d overruns the grid's right edge", y)
	}
	// and the short rows keep the trailing cells that carry the shape
	assert.True(t, strings.HasSuffix(rows[0], " "), "art row 0 lost its trailing grid cells: %q", rows[0])
}

// logoRow reads one drawn row of the header footprint back as a string.
func logoRow(screen tcell.Screen, y int) string {
	var row strings.Builder
	for x := range ui.LogoWidth {
		r, _, _, _ := screen.GetContent(x, y)
		row.WriteRune(r)
	}

	return row.String()
}

// TestLogoArt_FitsTheHeaderFootprint pins the measured art against the layout constants, which is what lets the header
// column and the splash block keep their sizes (g1t-swwj, 2026-12-07).
func TestLogoArt_FitsTheHeaderFootprint(t *testing.T) {
	// given the two public art blocks

	// when every row and the row count are measured
	// then no row overflows LogoWidth and no block is taller than LogoArtHeight
	for name, art := range map[string][]string{"small": ui.LogoSmall, "big": ui.LogoBig} {
		assert.LessOrEqual(t, len(art), ui.LogoArtHeight, name)
		for _, line := range art {
			assert.LessOrEqual(t, runewidth.StringWidth(line), ui.LogoWidth, "%s %q", name, line)
		}
	}
}

func TestNewLogoView(t *testing.T) {
	v := newLogoTestLogo(config.NewStyles(), true)
	v.Reset()

	assert.Equal(t, expectedLogoText("#ffa500"), v.Logo().GetText(false))
	assert.Empty(t, v.Status().GetText(false))
}

func TestLogoCustomArt(t *testing.T) {
	v := newLogoTestLogo(config.NewStyles(), true)
	v.SetLogo("AB\n C")

	assert.Equal(t, "[#ffa500::b]AB\n[#ffa500::b] C", v.Logo().GetText(false))
}

func TestLogoRendering(t *testing.T) {
	for name, tc := range map[string]struct {
		art  string
		rows []string
	}{
		"brackets":             {"[red] [x] [::b]", []string{"[red] [x] [::b]"}},
		"tabs and indentation": {" A\tB", []string{" A    B"}},
		"CRLF":                 {" A\r\nB\r\n", []string{" A", "B"}},
		"wide art":             {strings.Repeat("A", 30), []string{strings.Repeat("A", ui.LogoWidth)}},
		"partial wide rune":    {strings.Repeat("A", 25) + "\u754c", []string{strings.Repeat("A", 25)}},
		"tall art":             {"1\n2\n3\n4\n5\n6\n7\n8", []string{"1", "2", "3", "4", "5", "6"}},
	} {
		t.Run(name, func(t *testing.T) {
			screen := tcell.NewSimulationScreen("UTF-8")
			require.NoError(t, screen.Init())
			defer screen.Fini()
			screen.SetSize(ui.LogoWidth, ui.LogoArtHeight+1)
			v := newLogoTestLogo(config.NewStyles(), true)
			v.SetRect(0, 0, ui.LogoWidth, ui.LogoArtHeight+1)
			v.SetLogo(tc.art)
			v.Draw(screen)
			grid := artGrid(strings.Join(tc.rows, "\n"))
			x0 := ui.LogoWidth - artGridWidth(strings.Split(strings.Join(tc.rows, "\n"), "\n"))
			for y, want := range grid {
				var row strings.Builder
				for x := range ui.LogoWidth {
					r, _, style, _ := screen.GetContent(x, y)
					row.WriteRune(r)
					if x >= x0 {
						fg, _, _ := style.Decompose()
						assert.Equal(t, config.NewStyles().Body().LogoColor.Color(), fg)
					}
				}
				assert.Equal(t, strings.Repeat(" ", x0)+want, row.String())
			}
		})
	}
}

func TestLogoWideRunesAndCombiningCharacters(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, screen.Init())
	defer screen.Fini()
	screen.SetSize(ui.LogoWidth, ui.LogoArtHeight+1)
	v := newLogoTestLogo(config.NewStyles(), true)
	v.SetRect(0, 0, ui.LogoWidth, ui.LogoArtHeight+1)
	v.SetLogo(strings.Repeat("\u754c", 13) + "X\ne\u0301\t\u754c")
	v.Draw(screen)
	// then the wide rune fills the row and the second row's glyphs sit at its right edge, where the alignment puts
	// them (g1t-1gnc)
	for x := 0; x < ui.LogoWidth; x += 2 {
		r, _, _, width := screen.GetContent(x, 0)
		assert.Equal(t, '\u754c', r)
		assert.Equal(t, 2, width)
	}
	// the row is seven columns wide - e plus its combining mark, the tab's four spaces, the wide rune - and the grid
	// is as wide as the first row, so the padding that fills it sits on the RIGHT (g1t-zy05)
	r, combining, _, _ := screen.GetContent(0, 1)
	assert.Equal(t, 'e', r)
	assert.Equal(t, []rune{'\u0301'}, combining)
	r, _, _, _ = screen.GetContent(5, 1)
	assert.Equal(t, '\u754c', r)
}

func TestLogoFixedFootprint(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, screen.Init())
	defer screen.Fini()
	screen.SetSize(ui.LogoWidth, ui.LogoArtHeight+1)
	v := newLogoTestLogo(config.NewStyles(), true)
	v.SetLogo("A\nB\nC\nD")
	v.Info("status")
	v.SetRect(0, 0, ui.LogoWidth, ui.LogoArtHeight+1)
	v.Draw(screen)
	_, _, _, artHeight := v.Logo().GetRect()
	_, statusY, _, statusHeight := v.Status().GetRect()
	assert.Equal(t, ui.LogoArtHeight, artHeight)
	assert.Equal(t, ui.LogoArtHeight, statusY)
	assert.Equal(t, 1, statusHeight)
	// the art is right-aligned (g1t-1gnc), so a one-column row lands in the footprint's last column
	r, _, _, _ := screen.GetContent(ui.LogoWidth-1, 0)
	assert.Equal(t, 'A', r)
}

func TestLogoConcurrentUpdates(t *testing.T) {
	styles := config.NewStyles()
	v := newLogoTestLogo(styles, true)
	screen := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, screen.Init())
	defer screen.Fini()
	screen.SetSize(ui.LogoWidth, ui.LogoArtHeight+1)
	v.SetRect(0, 0, ui.LogoWidth, ui.LogoArtHeight+1)
	var wg sync.WaitGroup
	for _, update := range []func(){
		func() { v.SetLogo("[red]\t\u754c\nsecond") },
		func() { v.StylesChanged(styles) },
		func() { v.Info("Bench"); v.Warn("warn"); v.Err("err"); v.Reset() },
		func() { v.IsBenchmarking() },
		func() { v.Draw(screen) },
	} {
		wg.Go(func() {
			for range 100 {
				update()
			}
		})
	}
	wg.Wait()
}

func TestLogoCustomArtFallsBack(t *testing.T) {
	v := newLogoTestLogo(config.NewStyles(), true)
	v.SetLogo(" \n\t\n")

	assert.Equal(t, expectedLogoText("#ffa500"), v.Logo().GetText(false))
}

func TestLogoStatus(t *testing.T) {
	uu := map[string]struct {
		logo, msg, e string
	}{
		"info": {
			expectedLogoText("#008000"),
			"blee",
			"[#ffffff::b]i blee",
		},
		"warn": {
			expectedLogoText("#c71585"),
			"blee",
			"[#ffffff::b]! blee",
		},
		"err": {
			expectedLogoText("#ff0000"),
			"blee",
			"[#ffffff::b]x blee",
		},
	}

	v := newLogoTestLogo(config.NewStyles(), true)
	for n := range uu {
		k, u := n, uu[n]
		t.Run(k, func(t *testing.T) {
			switch k {
			case "info":
				v.Info(u.msg)
			case "warn":
				v.Warn(u.msg)
			case "err":
				v.Err(u.msg)
			}
			assert.Equal(t, u.logo, v.Logo().GetText(false))
			assert.Equal(t, u.e, v.Status().GetText(false))
		})
	}
}

// newLogoTestLogo builds the logo over an app so the terminal's icon mode is readable, as it is for the flash bar and
// the collapsed indicator.
func newLogoTestLogo(styles *config.Styles, noIcons bool) *ui.Logo {
	app := ui.NewApp(config.NewConfig(), "test")
	app.Config.G1t.UI.NoIcons = noIcons

	return ui.NewLogo(app, styles)
}

func showLogoLevel(l *ui.Logo, lvl model.FlashLevel, msg string) {
	switch lvl {
	case model.FlashWarn:
		l.Warn(msg)
	case model.FlashErr:
		l.Err(msg)
	default:
		l.Info(msg)
	}
}

// TestLogoStatus_SpeaksTheBarVocabulary pins the logo flash to the vocabulary all three surfaces share (g1t-h6of,
// 2026-12-07): the bottom bar's glyph in front of the message. The logo drew skin colors but no glyph, so on the
// header surface a warning and an error differed by color only.
func TestLogoStatus_SpeaksTheBarVocabulary(t *testing.T) {
	for name, tc := range map[string]struct {
		level model.FlashLevel
		want  string
	}{
		"info": {level: model.FlashInfo, want: "[#ffffff::b]i blee"},
		"warn": {level: model.FlashWarn, want: "[#ffffff::b]! blee"},
		"err":  {level: model.FlashErr, want: "[#ffffff::b]x blee"},
	} {
		t.Run(name, func(t *testing.T) {
			// given a logo on a terminal without a nerd font
			v := newLogoTestLogo(config.NewStyles(), true)

			// when that level flashes
			showLogoLevel(v, tc.level, "blee")

			// then the status line reads exactly like the bottom bar's line
			assert.Equal(t, tc.want, v.Status().GetText(false))
		})
	}
}

// TestLogoStatus_GlyphFollowsTheIconMode pins the logo's glyph to the same icon mode switch the bottom bar reads
// (g1t-h6of, 2026-12-07): a nerd-font terminal gets the icon, every other terminal the ASCII fallback.
func TestLogoStatus_GlyphFollowsTheIconMode(t *testing.T) {
	// given a logo on a nerd-font terminal
	v := newLogoTestLogo(config.NewStyles(), false)

	// when a warning flashes
	v.Warn("blee")

	// then the nerd glyph leads the message
	assert.Equal(t, "[#ffffff::b]\uea6c blee", v.Status().GetText(false))
}

// TestLogoStatus_LevelColorsComeFromTheSkin pins the logo flash's level color to the skin entries (g1t-h6of,
// 2026-12-07), the same three entries the bar and the indicator read.
func TestLogoStatus_LevelColorsComeFromTheSkin(t *testing.T) {
	// given a skin whose three flash entries carry values the stock palette never uses
	styles := config.NewStyles()
	styles.G1t.Body.LogoColorInfo = "#010101"
	styles.G1t.Body.LogoColorWarn = "#020202"
	styles.G1t.Body.LogoColorError = "#030303"
	v := newLogoTestLogo(styles, true)

	// when each level flashes
	// then the status band carries that level's skin entry
	for name, tc := range map[string]struct {
		level model.FlashLevel
		want  string
	}{
		"info": {level: model.FlashInfo, want: "#010101"},
		"warn": {level: model.FlashWarn, want: "#020202"},
		"err":  {level: model.FlashErr, want: "#030303"},
	} {
		t.Run(name, func(t *testing.T) {
			showLogoLevel(v, tc.level, "blee")

			assert.Equal(t, config.Color(tc.want).Color(), v.Status().GetBackgroundColor())
		})
	}
}
