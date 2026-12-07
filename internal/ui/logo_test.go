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

// expectedCatArt is the owner's cat as the header prints it (g1t-swwj, 2026-12-07): the six owner-sent rows, verbatim
// and ragged on the right, 17 columns at the widest - inside LogoWidth / LogoArtHeight. The header aligns the block
// left, so the pin is the art itself and not a padded rectangle.
const expectedCatArt = ` /\_/\      /\
( o.o )    /o \
 > ^ <    / |\ \
/  |  \==(  | o )
|  |  |   \ |  /
(__|__)    \__/`

// expectedCatWidth is the art's widest row, which is the rectangle the splash pads its rows to.
const expectedCatWidth = 17

// paddedArt right-pads every row to width: the splash centers each line on its own, so it needs the rectangle; the
// header aligns left and does not.
func paddedArt(art string, width int) []string {
	lines := strings.Split(art, "\n")
	for i, line := range lines {
		lines[i] = line + strings.Repeat(" ", width-len(line))
	}

	return lines
}

func expectedLogoText(color string) string {
	lines := strings.Split(expectedCatArt, "\n")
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
			for y, want := range tc.rows {
				var row strings.Builder
				for x := range ui.LogoWidth {
					r, _, style, _ := screen.GetContent(x, y)
					row.WriteRune(r)
					if x < len(want) {
						fg, _, _ := style.Decompose()
						assert.Equal(t, config.NewStyles().Body().LogoColor.Color(), fg)
					}
				}
				assert.Equal(t, want, strings.TrimRight(row.String(), " "))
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
	for x := 0; x < ui.LogoWidth; x += 2 {
		r, _, _, width := screen.GetContent(x, 0)
		assert.Equal(t, '\u754c', r)
		assert.Equal(t, 2, width)
	}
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
	r, _, _, _ := screen.GetContent(0, 0)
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
