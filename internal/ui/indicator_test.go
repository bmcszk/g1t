// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/ui"
)

func newIndicatorTestIndicator() *ui.StatusIndicator {
	return ui.NewStatusIndicator(ui.NewApp(config.NewConfig(), ""), config.NewStyles())
}

func showIndicatorLevel(i *ui.StatusIndicator, l model.FlashLevel, msg string) {
	switch l {
	case model.FlashWarn:
		i.Warn(msg)
	case model.FlashErr:
		i.Err(msg)
	default:
		i.Info(msg)
	}
}

func TestIndicatorReset(t *testing.T) {
	i := newIndicatorTestIndicator()
	i.SetPermanent("Blee")
	i.Info("duh")
	i.Reset()

	assert.Equal(t, "Blee", i.GetText(false))
}

func TestIndicatorInfo(t *testing.T) {
	i := newIndicatorTestIndicator()
	i.Info("Blee")

	assert.Equal(t, "[#008000::b]i Blee", i.GetText(false))
}

func TestIndicatorWarn(t *testing.T) {
	i := newIndicatorTestIndicator()
	i.Warn("Blee")

	assert.Equal(t, "[#c71585::b]! Blee", i.GetText(false))
}

func TestIndicatorErr(t *testing.T) {
	i := newIndicatorTestIndicator()
	i.Err("Blee")

	assert.Equal(t, "[#ff0000::b]x Blee", i.GetText(false))
}

// TestIndicator_SpeaksTheBarVocabulary pins the collapsed indicator to the vocabulary all three flash surfaces share
// (g1t-h6of, 2026-12-07): the bottom bar's glyph, then the message. The indicator used to draw a bare angle-bracket
// label with no glyph at all, so a collapsed header could not tell a warning from an error by shape.
func TestIndicator_SpeaksTheBarVocabulary(t *testing.T) {
	for name, tc := range map[string]struct {
		level model.FlashLevel
		want  string
	}{
		"info": {level: model.FlashInfo, want: "[#008000::b]i Blee"},
		"warn": {level: model.FlashWarn, want: "[#c71585::b]! Blee"},
		"err":  {level: model.FlashErr, want: "[#ff0000::b]x Blee"},
	} {
		t.Run(name, func(t *testing.T) {
			// given a fresh indicator
			i := newIndicatorTestIndicator()

			// when that level shows
			showIndicatorLevel(i, tc.level, "Blee")

			// then it reads exactly like the bottom bar's line
			assert.Equal(t, tc.want, i.GetText(false))
		})
	}
}

// TestIndicator_LevelColorsComeFromTheSkin pins the indicator's colors to the skin entries (g1t-h6of, 2026-12-07):
// the indicator hardcoded mediumvioletred/orangered/lawngreen, so no skin - including the shipped deuteranopia ones -
// could repaint the one surface that answers "which level was that".
func TestIndicator_LevelColorsComeFromTheSkin(t *testing.T) {
	// given a skin whose three flash entries carry values none of the old literals carried
	styles := config.NewStyles()
	styles.G1t.Body.LogoColorInfo = "#010101"
	styles.G1t.Body.LogoColorWarn = "#020202"
	styles.G1t.Body.LogoColorError = "#030303"
	i := ui.NewStatusIndicator(ui.NewApp(config.NewConfig(), ""), styles)

	// when each level shows
	// then the painted tag carries that level's skin entry
	for name, tc := range map[string]struct {
		level model.FlashLevel
		want  string
	}{
		"info": {level: model.FlashInfo, want: "[#010101::b]"},
		"warn": {level: model.FlashWarn, want: "[#020202::b]"},
		"err":  {level: model.FlashErr, want: "[#030303::b]"},
	} {
		t.Run(name, func(t *testing.T) {
			showIndicatorLevel(i, tc.level, "Blee")

			assert.Contains(t, i.GetText(false), tc.want)
		})
	}
}

// TestIndicator_FlashDelayIsTheModels pins the indicator's clear delay to the model's one delay (g1t-h6of,
// 2026-12-07): the indicator kept its own 5s timer while the model cleared every flash at 6s, so a message lasted a
// different time depending on whether the header was collapsed.
func TestIndicator_FlashDelayIsTheModels(t *testing.T) {
	// given a fresh indicator
	i := newIndicatorTestIndicator()

	// when its clear delay is read
	// then it is the model's flash delay, the delay the bottom bar already uses
	assert.Equal(t, model.DefaultFlashDelay, i.FlashDelay())
}
