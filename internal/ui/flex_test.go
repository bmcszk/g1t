// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui_test

import (
	"testing"

	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"

	"github.com/bmcszk/g1t/internal/ui"
)

func TestFlexAddItemAtIndexKeepsOrder(t *testing.T) {
	// given
	f := ui.NewFlex()
	first, last := tview.NewBox(), tview.NewBox()
	f.AddItem(first, 1, 1, false)
	f.AddItem(last, 1, 1, false)
	inserted := tview.NewBox()

	// when
	f.AddItemAtIndex(1, inserted, 3, 1, false)

	// then
	assert.Same(t, first, f.ItemAt(0))
	assert.Same(t, inserted, f.ItemAt(1))
	assert.Same(t, last, f.ItemAt(2))
	assert.Equal(t, 3, f.GetItemCount())
	assert.Same(t, inserted, f.GetItem(1))
}

func TestFlexRemoveItemAtIndexShiftsFollowingItems(t *testing.T) {
	// given
	f := ui.NewFlex()
	first, second, third := tview.NewBox(), tview.NewBox(), tview.NewBox()
	f.AddItem(first, 1, 1, false)
	f.AddItem(second, 1, 1, false)
	f.AddItem(third, 1, 1, false)

	// when
	f.RemoveItemAtIndex(1)

	// then
	assert.Same(t, first, f.ItemAt(0))
	assert.Same(t, third, f.ItemAt(1))
	assert.Equal(t, 2, f.GetItemCount())
	assert.Same(t, third, f.GetItem(1))
}

func TestFlexItemAtOutOfRangeReturnsNil(t *testing.T) {
	// given
	f := ui.NewFlex()
	f.AddItem(tview.NewBox(), 1, 1, false)

	// when
	below, above := f.ItemAt(-1), f.ItemAt(1)

	// then
	assert.Nil(t, below)
	assert.Nil(t, above)
}
