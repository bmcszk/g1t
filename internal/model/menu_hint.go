// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package model

import (
	"math"
	"strconv"
)

// dangerMark flags a hint whose key destroys work.
const dangerMark = "! "

// ungroupedRank places the hints no view ranked behind every numbered task block, so the chrome, plugin and hotkey
// hints trail a view's own keys instead of leading them.
const ungroupedRank = math.MaxInt

// MenuHint represents keyboard mnemonic.
type MenuHint struct {
	Mnemonic    string
	Description string
	Group       int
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

// Less returns true if first hint is less than second. The listing reads by task: hints that destroy work sort after
// the clean ones and in key order, so a view lists its destructive keys as one cluster at the end of the menu and of the
// help column whatever rank they carry; the clean hints follow their view's task ranks, and hints sharing a rank read in
// description order.
func (h MenuHints) Less(i, j int) bool {
	if h[i].Dangerous != h[j].Dangerous {
		return h[j].Dangerous
	}
	if h[i].Dangerous {
		return h[i].Mnemonic < h[j].Mnemonic
	}
	if less, decided := digitOrder(h[i].Mnemonic, h[j].Mnemonic); decided {
		return less
	}
	if gi, gj := groupRank(h[i].Group), groupRank(h[j].Group); gi != gj {
		return gi < gj
	}
	if h[i].Description != h[j].Description {
		return h[i].Description < h[j].Description
	}

	return h[i].Mnemonic < h[j].Mnemonic
}

// digitOrder orders the menu's numbered slots ahead of its letter keys and reports whether it decided the pair.
func digitOrder(a, b string) (less, decided bool) {
	na, errA := strconv.Atoi(a)
	nb, errB := strconv.Atoi(b)
	switch {
	case errA == nil && errB == nil:
		return na < nb, true
	case errA == nil:
		return true, true
	case errB == nil:
		return false, true
	default:
		return false, false
	}
}

// groupRank orders a numbered task block ahead of the ungrouped hints.
func groupRank(group int) int {
	if group == 0 {
		return ungroupedRank
	}

	return group
}
