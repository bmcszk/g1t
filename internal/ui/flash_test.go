// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui_test

import (
	"context"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/ui"
)

func TestFlash(t *testing.T) {
	const delay = 10 * time.Millisecond
	uu := map[string]struct {
		l            model.FlashLevel
		i, nerd, asc string
	}{
		"info": {l: model.FlashInfo, i: "hello", nerd: "\uea74 hello", asc: "i hello"},
		"warn": {l: model.FlashWarn, i: "hello", nerd: "\uea6c hello", asc: "! hello"},
		"err":  {l: model.FlashErr, i: "hello", nerd: "\uea87 hello", asc: "x hello"},
	}

	a := ui.NewApp(config.NewConfig(), "test")
	f := ui.NewFlash(a)
	f.SetTestMode(true)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go f.Watch(ctx, a.Flash().Channel())

	for k := range uu {
		u := uu[k]
		for _, noIcons := range []bool{false, true} {
			t.Run(k+"/"+variant(noIcons), func(t *testing.T) {
				// given
				a.Config.G1t.UI.NoIcons = noIcons
				e := u.nerd
				if noIcons {
					e = u.asc
				}

				// when
				a.Flash().SetMessage(u.l, u.i)
				time.Sleep(delay)

				// then
				assert.Equal(t, e, f.GetText(false))
			})
		}
	}
}

func variant(noIcons bool) string {
	if noIcons {
		return "ascii"
	}

	return "nerd"
}

// flashLineColor draws the flash line and reports the color the first glyph is painted in.
func flashLineColor(t *testing.T, f *ui.Flash) tcell.Color {
	t.Helper()
	const width = 40
	screen := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, screen.Init())
	t.Cleanup(screen.Fini)
	screen.SetSize(width, 1)
	f.SetRect(0, 0, width, 1)
	f.Draw(screen)
	for x := range width {
		r, _, style, _ := screen.GetContent(x, 0)
		if r == ' ' || r == 0 {
			continue
		}
		fg, _, _ := style.Decompose()

		return fg
	}
	t.Fatal("no flash text was drawn")

	return tcell.ColorDefault
}

// TestFlash_SkinPaintsEveryLevel pins the bottom bar's colors to the skin entries (g1t-h6of, 2026-12-07): the bar
// drew fixed tcell colors, so the skin the user picked - including the shipped deuteranopia ones - never reached the
// flash line the owner reads most.
func TestFlash_SkinPaintsEveryLevel(t *testing.T) {
	// given a skin whose three flash entries carry values the fixed palette never used
	a := ui.NewApp(config.NewConfig(), "test")
	a.Styles.G1t.Body.LogoColorInfo = "#010101"
	a.Styles.G1t.Body.LogoColorWarn = "#020202"
	a.Styles.G1t.Body.LogoColorError = "#030303"
	f := ui.NewFlash(a)
	f.SetTestMode(true)

	// when each level flashes
	// then the line is drawn in that level's skin entry
	for name, tc := range map[string]struct {
		level model.FlashLevel
		want  string
	}{
		"info": {level: model.FlashInfo, want: "#010101"},
		"warn": {level: model.FlashWarn, want: "#020202"},
		"err":  {level: model.FlashErr, want: "#030303"},
	} {
		t.Run(name, func(t *testing.T) {
			f.SetMessage(model.LevelMessage{Level: tc.level, Text: "hello"})

			assert.Equal(t, config.Color(tc.want).Color(), flashLineColor(t, f))
		})
	}
}
