// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package model

import (
	"strconv"
)

// dangerMark flags a hint whose key destroys work.
const dangerMark = "! "

// MenuHint represents keyboard mnemonic.
type MenuHint struct {
	Mnemonic    string
	Description string
	Visible     bool
	Dangerous   bool
}

// Display returns the description, marked when the action destroys work.
func (m MenuHint) Display() string {
	if !m.Dangerous {
		return m.Description
	}

	return dangerMark + m.Description
}

// IsBlank checks if menu hint is a place holder.
func (m MenuHint) IsBlank() bool {
	return m.Mnemonic == "" && m.Description == "" && !m.Visible
}

// String returns a string representation.
func (m MenuHint) String() string {
	return m.Mnemonic
}

// MenuHints represents a collection of hints.
type MenuHints []MenuHint

// Len returns the hints length.
func (h MenuHints) Len() int {
	return len(h)
}

// Swap swaps to elements.
func (h MenuHints) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

// Less returns true if first hint is less than second. Hints that destroy work sort after the clean ones and in key
// order, so a view lists its destructive keys as one cluster at the end of the menu and of the help column.
func (h MenuHints) Less(i, j int) bool {
	if h[i].Dangerous != h[j].Dangerous {
		return h[j].Dangerous
	}
	if h[i].Dangerous {
		return h[i].Mnemonic < h[j].Mnemonic
	}
	n, err1 := strconv.Atoi(h[i].Mnemonic)
	m, err2 := strconv.Atoi(h[j].Mnemonic)
	if err1 == nil && err2 == nil {
		return n < m
	}
	if err1 == nil && err2 != nil {
		return true
	}
	if err1 != nil && err2 == nil {
		return false
	}
	return h[i].Description < h[j].Description
}
