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

func TestKeyActionsHintsDropTheActionsThatCannotApply(t *testing.T) {
	// given one binding that cannot apply on this view instance and one that can
	kk := ui.NewKeyActionsFromMap(ui.KeyMap{
		ui.KeyF: ui.NewKeyActionWithOpts("fred", nil, ui.ActionOpts{Visible: true, Applies: func() bool { return false }}),
		ui.KeyB: ui.NewKeyActionWithOpts("blee", nil, ui.ActionOpts{Visible: true, Applies: func() bool { return true }}),
	})

	// when
	hh := kk.Hints()

	// then only the applying binding is offered
	assert.Equal(t, model.MenuHints{{Mnemonic: "b", Description: "blee", Visible: true}}, hh)
}

func TestKeyActionsHintsKeepTheActionsWithoutAnAppliesTest(t *testing.T) {
	// given a binding that carries no applicability func
	kk := ui.NewKeyActionsFromMap(ui.KeyMap{
		ui.KeyF: ui.NewKeyAction("fred", nil, true),
	})

	// when
	hh := kk.Hints()

	// then it is offered, because nil means it always applies
	assert.Equal(t, model.MenuHints{{Mnemonic: "f", Description: "fred", Visible: true}}, hh)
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
