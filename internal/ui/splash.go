// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/mattn/go-runewidth"
	"github.com/rivo/tview"

	"github.com/bmcszk/g1t/internal/config"
)

// splashLogoHeight is the art view's fixed height: the two breathing rows above the cat plus its six rows.
const splashLogoHeight = 10

// LogoSmall is the owner's cat (g1t-swwj, 2026-12-07), printed by the info command and shown in the header: six rows,
// 17 columns at the widest, verbatim and ragged on the right, inside LogoWidth and LogoArtHeight.
var LogoSmall = []string{
	` /\_/\      /\`,
	`( o.o )    /o \`,
	` > ^ <    / |\ \`,
	`/  |  \==(  | o )`,
	`|  |  |   \ |  /`,
	`(__|__)    \__/`,
}

// LogoBig is the splash page's art: the same six rows, which the splash lays out as one grid flush right (g1t-1gnc,
// g1t-zy05).
var LogoBig = slices.Clone(LogoSmall)

// Splash represents a splash screen.
type Splash struct {
	*tview.Flex
}

// NewSplash instantiates a new splash screen with product and company info.
func NewSplash(styles *config.Styles, version string) *Splash {
	s := Splash{Flex: tview.NewFlex()}
	s.SetBackgroundColor(styles.BgColor())

	logo := tview.NewTextView()
	logo.SetDynamicColors(true)
	logo.SetTextAlign(tview.AlignRight)
	s.layoutLogo(logo, styles)

	vers := tview.NewTextView()
	vers.SetDynamicColors(true)
	vers.SetTextAlign(tview.AlignCenter)
	s.layoutRev(vers, version, styles)

	s.SetDirection(tview.FlexRow)
	s.AddItem(menuBand(styles), LogoBandHeight, 1, false)
	s.AddItem(logo, splashLogoHeight, 1, false)
	s.AddItem(vers, 1, 1, false)

	return &s
}

// menuBand is the blank block the splash reserves above its own art. The splash page is drawn after the main page, so
// anything it paints in the header band is a race against the menu hints repainted over the same rows (g1t-swwj).
func menuBand(styles *config.Styles) *tview.Box {
	band := tview.NewBox()
	band.SetBackgroundColor(styles.BgColor())

	return band
}

func (*Splash) layoutLogo(t *tview.TextView, styles *config.Styles) {
	logo := strings.Join(artGrid(LogoBig), fmt.Sprintf("\n[%s::b]", styles.Body().LogoColor))
	_, _ = fmt.Fprintf(t, "%s[%s::b]%s\n",
		strings.Repeat("\n", 2),
		styles.Body().LogoColor,
		logo)
}

// artGrid pads every art row on the RIGHT to the grid's own width: the owner's art is one rigid rectangle whose rows
// keep their own glyph columns (g1t-zy05, 2026-12-08), and the views anchor that rectangle flush right. Padding on the
// left instead would move each row by its own raggedness and break the drawing (the g1t-1gnc shape).
func artGrid(art []string) []string {
	width := 0
	for _, row := range art {
		width = max(width, runewidth.StringWidth(row))
	}

	rows := make([]string, len(art))
	for i, row := range art {
		rows[i] = row + strings.Repeat(" ", width-runewidth.StringWidth(row))
	}

	return rows
}

func (*Splash) layoutRev(t *tview.TextView, rev string, styles *config.Styles) {
	_, _ = fmt.Fprintf(t, "[%s::b]Revision [%s::b]%s", styles.Body().FgColor, styles.Body().LogoColor, rev)
}
