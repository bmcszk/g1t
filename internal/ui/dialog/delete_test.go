// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dialog

import (
	"testing"

	"github.com/derailed/tview"
	"github.com/stretchr/testify/assert"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/ui"
)

func TestDeleteDialog(t *testing.T) {
	p := ui.NewPages()

	okFunc := func(propagation string, force bool) {
		assert.Equal(t, propagationOptions[defaultPropagationIdx], propagation)
		assert.True(t, force)
	}
	ShowDelete(new(config.Dialog), p, "Yo", okFunc, func() {})

	d := p.GetPrimitive(dialogKey).(*tview.ModalForm)
	assert.NotNil(t, d)

	dismiss(p)
	assert.Nil(t, p.GetPrimitive(dialogKey))
}
