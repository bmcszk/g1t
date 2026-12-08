// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClipPlan_CutsAColumnTheFirstTimeItSeesAShape(t *testing.T) {
	// given
	var plan clipPlan

	// when
	stale := plan.stale(116, 8502)

	// then
	assert.True(t, stale, "a plan that never cut the cells must cut them")
}

func TestClipPlan_KeepsTheCutForARepeatOfTheSameShape(t *testing.T) {
	// given
	var plan clipPlan
	plan.stale(116, 8502)

	// when a draw of the same width and row count arrives
	stale := plan.stale(116, 8502)

	// then the cells it already sized are the cells this draw shows
	assert.False(t, stale, "the same shape must not be measured again")
}

func TestClipPlan_CutsAgainWhenTheWidthChanges(t *testing.T) {
	// given
	var plan clipPlan
	plan.stale(116, 8502)

	// when the viewport widens
	stale := plan.stale(120, 8502)

	// then
	assert.True(t, stale, "a wider row keeps more cells than the old cut")
}

func TestClipPlan_CutsAgainWhenTheRowCountChanges(t *testing.T) {
	// given
	var plan clipPlan
	plan.stale(116, 500)

	// when a load appends rows under the same width
	stale := plan.stale(116, 1000)

	// then
	assert.True(t, stale, "rows the plan never cut must be cut")
}

func TestClipPlan_CutsAgainAfterTheCellsWereRebuilt(t *testing.T) {
	// given
	var plan clipPlan
	plan.stale(116, 8502)

	// when the table clears its cells, which puts the uncut text back
	plan.reset()
	stale := plan.stale(116, 8502)

	// then
	assert.True(t, stale, "rebuilt cells carry the whole text, not the old cut")
}
