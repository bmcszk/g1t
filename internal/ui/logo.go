// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui

import (
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/gdamore/tcell/v2"
	"github.com/mattn/go-runewidth"
	"github.com/rivo/tview"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/model"
)

const (
	// LogoWidth is the maximum width of header art in terminal columns.
	LogoWidth = 26
	// LogoArtHeight is the fixed number of art rows, excluding status.
	LogoArtHeight = 6
	// LogoBandHeight is the whole header band: the art rows plus the status row under them.
	LogoBandHeight = LogoArtHeight + 1
)

// Logo is the header art.
type Logo struct {
	*tview.Flex

	logo, status *tview.TextView
	lines        []string
	app          *App
	styles       *config.Styles
	mx           sync.Mutex
}

// NewLogo returns a new logo.
func NewLogo(app *App, styles *config.Styles) *Logo {
	l := Logo{
		Flex:   tview.NewFlex(),
		app:    app,
		logo:   logo(),
		status: status(),
		lines:  slices.Clone(LogoSmall),
		styles: styles,
	}
	l.SetDirection(tview.FlexRow)
	l.AddItem(l.logo, LogoArtHeight, 0, false)
	l.AddItem(l.status, 1, 0, false)
	l.refreshLogo(styles.Body().LogoColor)
	l.SetBackgroundColor(styles.BgColor())
	styles.AddListener(&l)

	return &l
}

// Logo returns the logo viewer.
func (l *Logo) Logo() *tview.TextView {
	return l.logo
}

// Status returns the status viewer.
func (l *Logo) Status() *tview.TextView {
	return l.status
}

// SetLogo updates the logo art.
func (l *Logo) SetLogo(art string) {
	l.mx.Lock()
	defer l.mx.Unlock()
	lines := logoLines(art)
	if slices.Equal(l.lines, lines) {
		return
	}
	l.lines = lines
	l.refreshLogo(l.styles.Body().LogoColor)
}

// Draw synchronizes rendering with logo and style updates.
func (l *Logo) Draw(screen tcell.Screen) {
	l.mx.Lock()
	defer l.mx.Unlock()
	l.Flex.Draw(screen)
}

// StylesChanged notifies the skin changed.
func (l *Logo) StylesChanged(s *config.Styles) {
	l.mx.Lock()
	defer l.mx.Unlock()
	l.styles = s
	l.applyStyles()
}

func (l *Logo) applyStyles() {
	l.SetBackgroundColor(l.styles.BgColor())
	l.status.SetBackgroundColor(l.styles.BgColor())
	l.logo.SetBackgroundColor(l.styles.BgColor())
	l.refreshLogo(l.styles.Body().LogoColor)
}

// IsBenchmarking checks if benchmarking is active or not.
func (l *Logo) IsBenchmarking() bool {
	l.mx.Lock()
	defer l.mx.Unlock()
	txt := l.Status().GetText(true)
	return strings.Contains(txt, "Bench")
}

// Reset clears out the logo view and resets colors.
func (l *Logo) Reset() {
	l.mx.Lock()
	defer l.mx.Unlock()
	l.status.Clear()
	l.applyStyles()
}

// Err displays a log error state.
func (l *Logo) Err(msg string) {
	l.mx.Lock()
	defer l.mx.Unlock()
	l.update(msg, model.FlashErr)
}

// Warn displays a log warning state.
func (l *Logo) Warn(msg string) {
	l.mx.Lock()
	defer l.mx.Unlock()
	l.update(msg, model.FlashWarn)
}

// Info displays a log info state.
func (l *Logo) Info(msg string) {
	l.mx.Lock()
	defer l.mx.Unlock()
	l.update(msg, model.FlashInfo)
}

func (l *Logo) update(msg string, lvl model.FlashLevel) {
	c := levelColor(lvl, l.styles)
	l.refreshStatus(msg, lvl, c)
	l.refreshLogo(c)
}

func (l *Logo) refreshStatus(msg string, lvl model.FlashLevel, c config.Color) {
	l.status.SetBackgroundColor(c.Color())
	l.status.SetText(
		fmt.Sprintf("[%s::b]%s", l.styles.Body().LogoColorMsg, l.statusLine(lvl, msg)),
	)
}

func (l *Logo) statusLine(lvl model.FlashLevel, msg string) string {
	return flashLine(lvl, l.app.Config.G1t.IsNoIcons(), msg)
}

func (l *Logo) refreshLogo(c config.Color) {
	l.logo.Clear()
	lines := rightAlignedArt(l.lines)
	for i, s := range lines {
		_, _ = fmt.Fprintf(l.logo, "[%s::b]%s", c, tview.Escape(s))
		if i+1 < len(lines) {
			_, _ = fmt.Fprintf(l.logo, "\n")
		}
	}
	l.logo.ScrollToBeginning()
}

func logoLines(art string) []string {
	art = strings.ReplaceAll(art, "\r\n", "\n")
	art = strings.TrimRight(art, "\n")
	if strings.TrimSpace(art) == "" {
		return slices.Clone(LogoSmall)
	}

	lines := strings.SplitN(art, "\n", LogoArtHeight+1)
	lines = lines[:min(len(lines), LogoArtHeight)]
	for i, line := range lines {
		line = strings.ReplaceAll(line, "\t", strings.Repeat(" ", tview.TabSize))
		lines[i] = clipToWidth(line, LogoWidth)
	}
	return lines
}

// clipToWidth drops trailing runes that would overflow the logo footprint, so a
// wide rune cannot paint over the neighboring menu column.
func clipToWidth(line string, width int) string {
	var (
		b     strings.Builder
		total int
	)
	for _, r := range line {
		w := runewidth.RuneWidth(r)
		if total+w > width {
			break
		}
		total += w
		b.WriteRune(r)
	}

	return b.String()
}

func logo() *tview.TextView {
	v := tview.NewTextView()
	v.SetWordWrap(false)
	v.SetWrap(false)
	v.SetTextAlign(tview.AlignRight)
	v.SetDynamicColors(true)

	return v
}

func status() *tview.TextView {
	v := tview.NewTextView()
	v.SetWordWrap(false)
	v.SetWrap(false)
	v.SetTextAlign(tview.AlignCenter)
	v.SetDynamicColors(true)

	return v
}
