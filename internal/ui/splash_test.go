// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui_test

import (
	"strings"
	"testing"

	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/ui"
)

// expectedBigArt is the roomier splash lockup of the same g1t wordmark (g1t-lkuv, 2026-12-05).
const (
	expectedBigArt = `                 _           |
  __ _          /|          _|_
 / _' |          |           |
| (_| |          |           |
 \__, |         _|_          |_
 |___/`
	expectedBigWidth = 31
)

func TestSplash_LogoDrawsTheG1tWordmark(t *testing.T) {
	// given
	styles := config.NewStyles()

	// when
	s := ui.NewSplash(styles, "v9.9.9")

	// then
	art := strings.Join(paddedArt(expectedBigArt, expectedBigWidth), "\n[#ffa500::b]")
	assert.Equal(t, "\n\n[#ffa500::b]"+art+"\n", s.GetItem(0).(*tview.TextView).GetText(false))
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
	rev := s.GetItem(1).(*tview.TextView).GetText(false)
	assert.Contains(t, rev, "#123456")
	assert.NotContains(t, rev, "[red")
}
