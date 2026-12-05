// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/ui"
)

func TestKeyActionsHints(t *testing.T) {
	kk := ui.NewKeyActionsFromMap(ui.KeyMap{
		ui.KeyF: ui.NewKeyAction("fred", nil, true),
		ui.KeyB: ui.NewKeyAction("blee", nil, true),
		ui.KeyZ: ui.NewKeyAction("zorg", nil, false),
	})

	hh := kk.Hints()

	assert.Len(t, hh, 3)
	assert.Equal(t, model.MenuHint{Mnemonic: "b", Description: "blee", Visible: true}, hh[0])
}

func TestKeyActionsHintsDangerous(t *testing.T) {
	// given
	kk := ui.NewKeyActionsFromMap(ui.KeyMap{
		ui.KeyD: ui.NewKeyActionWithOpts("discard", nil, ui.ActionOpts{Visible: true, Dangerous: true}),
	})

	// when
	hh := kk.Hints()

	// then
	assert.Equal(t, model.MenuHint{Mnemonic: "d", Description: "discard", Visible: true, Dangerous: true}, hh[0])
}
