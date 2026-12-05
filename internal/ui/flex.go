// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui

import (
	"slices"

	"github.com/rivo/tview"
)

// Flex is a flex layout whose items stay addressable by index; upstream tview
// only appends (origin: derailed/tview Flex.ItemAt/AddItemAtIndex/RemoveItemAtIndex).
type Flex struct {
	*tview.Flex

	items []flexItem
}

type flexItem struct {
	primitive  tview.Primitive
	fixedSize  int
	proportion int
	focus      bool
}

// NewFlex returns a new index-addressable flex.
func NewFlex() *Flex {
	return &Flex{Flex: tview.NewFlex()}
}

// AddItem appends a primitive to the layout.
func (f *Flex) AddItem(primitive tview.Primitive, fixedSize, proportion int, focus bool) *Flex {
	f.items = append(f.items, flexItem{primitive, fixedSize, proportion, focus})
	f.layout()

	return f
}

// AddItemAtIndex inserts a primitive at index, appending when index is out of range.
func (f *Flex) AddItemAtIndex(index int, primitive tview.Primitive, fixedSize, proportion int, focus bool) *Flex {
	if index < 0 || index > len(f.items) {
		return f.AddItem(primitive, fixedSize, proportion, focus)
	}
	f.items = slices.Insert(f.items, index, flexItem{primitive, fixedSize, proportion, focus})
	f.layout()

	return f
}

// RemoveItemAtIndex drops the primitive at index, ignoring an out-of-range index.
func (f *Flex) RemoveItemAtIndex(index int) *Flex {
	if index < 0 || index >= len(f.items) {
		return f
	}
	f.items = slices.Delete(f.items, index, index+1)
	f.layout()

	return f
}

// ItemAt returns the primitive at index, or nil when index is out of range.
func (f *Flex) ItemAt(index int) tview.Primitive {
	if index < 0 || index >= len(f.items) {
		return nil
	}

	return f.items[index].primitive
}

// layout replays the tracked order onto the embedded flex.
func (f *Flex) layout() {
	f.Flex.Clear()
	for _, item := range f.items {
		f.Flex.AddItem(item.primitive, item.fixedSize, item.proportion, item.focus)
	}
}
