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

// rightAlignedArt is what both surfaces render (g1t-1gnc, 2026-12-07): every row padded on the LEFT to the block's
// widest row, so the block's right edge is flush and no row carries a space past its last glyph.
func rightAlignedArt(art string) []string {
	lines := strings.Split(art, "\n")
	width := 0
	for _, line := range lines {
		width = max(width, runewidth.StringWidth(line))
	}
	for i, line := range lines {
		lines[i] = strings.Repeat(" ", width-runewidth.StringWidth(line)) + line
	}

	return lines
}

func expectedLogoText(color string) string {
	lines := rightAlignedArt(expectedCatArt)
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

// TestLogoArtHugsTheRightEdge pins the owner's right-alignment order for the header (g1t-1gnc, 2026-12-07): the art
// column is the last block of the header, so a flush right edge means the terminal's own right edge.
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

	// then every art row ends in the footprint's last column, with nothing after it
	for y, want := range rightAlignedArt(expectedCatArt) {
		row := logoRow(screen, y)
		assert.Len(t, row, ui.LogoWidth, "art row %d must reach the last column", y)
		assert.True(t, strings.HasSuffix(row, want), "art row %d: %q", y, row)
	}
}

// TestLogoArtCarriesNoTrailingSpace pins the other half of the same order: the alignment pads the left side, so no
// rendered row ends in whitespace.
func TestLogoArtCarriesNoTrailingSpace(t *testing.T) {
	// given a header logo
	v := newLogoTestLogo(config.NewStyles(), true)

	// when the art text it renders is read line by line
	// then no row carries a space past its last glyph
	for y, line := range strings.Split(v.Logo().GetText(false), "\n") {
		assert.Equal(t, strings.TrimRight(line, " "), line, "art row %d carries trailing whitespace", y)
	}
}

// logoRow reads one drawn row of the header footprint back as a string with the blank tail dropped.
func logoRow(screen tcell.Screen, y int) string {
	var row strings.Builder
	for x := range ui.LogoWidth {
		r, _, _, _ := screen.GetContent(x, y)
		row.WriteRune(r)
	}

	return strings.TrimRight(row.String(), " ")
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
			padded := rightAlignedArt(strings.Join(tc.rows, "\n"))
			for y, want := range padded {
				offset := ui.LogoWidth - runewidth.StringWidth(want)
				var row strings.Builder
				for x := range ui.LogoWidth {
					r, _, style, _ := screen.GetContent(x, y)
					row.WriteRune(r)
					if x >= offset {
						fg, _, _ := style.Decompose()
						assert.Equal(t, config.NewStyles().Body().LogoColor.Color(), fg)
					}
				}
				assert.Equal(t, strings.Repeat(" ", offset)+want, strings.TrimRight(row.String(), " "))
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
	// the row is seven columns wide - e plus its combining mark, the tab's four spaces, the wide rune - so the
	// nineteen-cell pad puts it in the last seven columns
	leftPad := ui.LogoWidth - 7
	r, combining, _, _ := screen.GetContent(leftPad, 1)
	assert.Equal(t, 'e', r)
	assert.Equal(t, []rune{'\u0301'}, combining)
	r, _, _, _ = screen.GetContent(ui.LogoWidth-2, 1)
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
