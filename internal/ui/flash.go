// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui

import (
	"context"
	"log/slog"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/icons"
	"github.com/bmcszk/g1t/internal/model"
)

// Flash represents a flash message indicator.
type Flash struct {
	*tview.TextView

	app      *App
	testMode bool
}

// NewFlash returns a new flash view.
func NewFlash(app *App) *Flash {
	f := Flash{
		app:      app,
		TextView: tview.NewTextView(),
	}
	f.SetTextColor(tcell.ColorAqua)
	f.SetDynamicColors(true)
	f.SetTextAlign(tview.AlignCenter)
	f.SetBorderPadding(0, 0, 1, 1)
	f.app.Styles.AddListener(&f)

	return &f
}

// SetTestMode for testing ONLY!
func (f *Flash) SetTestMode(b bool) {
	f.testMode = b
}

// StylesChanged notifies listener the skin changed.
func (f *Flash) StylesChanged(s *config.Styles) {
	f.SetBackgroundColor(s.BgColor())
	f.SetTextColor(s.FgColor())
}

// Watch watches for flash changes.
func (f *Flash) Watch(ctx context.Context, c model.FlashChan) {
	defer slog.Debug("Flash Watch Canceled!")
	for {
		select {
		case <-ctx.Done():
			return
		case msg := <-c:
			f.SetMessage(msg)
		}
	}
}

// SetMessage sets flash message and level.
func (f *Flash) SetMessage(m model.LevelMessage) {
	fn := func() {
		if m.Text == "" {
			f.Clear()
			return
		}
		f.SetTextColor(levelColor(m.Level, f.app.Styles).Color())
		f.SetText(flashLine(m.Level, f.app.Config.G1t.IsNoIcons(), m.Text))
	}

	if f.testMode {
		fn()
	} else {
		f.app.QueueUpdateDraw(fn)
	}
}

// flashLine is the one shape all three flash surfaces print: the level's glyph, a space, the message.
func flashLine(l model.FlashLevel, noIcons bool, msg string) string {
	return levelGlyph(l, noIcons) + " " + msg
}

// levelGlyph is the icon each flash surface prefixes its message with.
func levelGlyph(l model.FlashLevel, noIcons bool) string {
	switch l {
	case model.FlashWarn:
		return icons.Glyph(icons.Warn, noIcons)
	case model.FlashErr:
		return icons.Glyph(icons.Error, noIcons)
	default:
		return icons.Glyph(icons.Info, noIcons)
	}
}

// levelColor is the skin entry each flash surface paints its message with.
func levelColor(l model.FlashLevel, styles *config.Styles) config.Color {
	switch l {
	case model.FlashWarn:
		return styles.Body().LogoColorWarn
	case model.FlashErr:
		return styles.Body().LogoColorError
	default:
		return styles.Body().LogoColorInfo
	}
}
