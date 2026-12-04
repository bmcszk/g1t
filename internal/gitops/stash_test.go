// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/gitops"
)

func TestStashPush_SavesTheWorktree(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("README.md", "scribbled\n")
	ops := h.ops()

	// when
	record, err := ops.StashPush(t.Context(), "wip")

	// then
	require.NoError(t, err)
	assert.Empty(t, h.status())
	assert.Equal(t, 1, h.stashCount())
	assert.Equal(t, gitops.OpStashPush, record.Kind)
	assert.True(t, record.Undoable)
}

func TestStashPush_UndoPopsTheEntryBack(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("README.md", "scribbled\n")
	ops := h.ops()
	record, err := ops.StashPush(t.Context(), "wip")
	require.NoError(t, err)

	// when
	err = record.Inverse(t.Context())

	// then
	require.NoError(t, err)
	assert.Equal(t, "scribbled\n", h.read("README.md"))
	assert.Equal(t, 0, h.stashCount())
}

func TestStashPush_UndoRefusedOnceAnotherStashLanded(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("README.md", "scribbled\n")
	ops := h.ops()
	record, err := ops.StashPush(t.Context(), "wip")
	require.NoError(t, err)
	h.write("README.md", "later\n")
	h.git("stash", "push", "-q", "-m", "later")

	// when
	err = record.Inverse(t.Context())

	// then
	require.ErrorIs(t, err, gitops.ErrStashMoved)
	assert.Equal(t, 2, h.stashCount())
}

func TestStashPush_RefusesMidMerge(t *testing.T) {
	// given
	h := newHarness(t)
	h.conflict()
	ops := h.ops()

	// when
	_, err := ops.StashPush(t.Context(), "wip")

	// then
	require.ErrorIs(t, err, gitops.ErrOpInProgress)
	assert.Equal(t, 0, h.stashCount())
}

func TestStashPop_RestoresAndDropsTheEntry(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("README.md", "scribbled\n")
	h.git("stash", "push", "-q", "-m", "wip")
	ops := h.ops()

	// when
	record, err := ops.StashPop(t.Context(), "stash@{0}")

	// then
	require.NoError(t, err)
	assert.Equal(t, "scribbled\n", h.read("README.md"))
	assert.Equal(t, 0, h.stashCount())
	assert.Equal(t, gitops.OpStashPop, record.Kind)
	assert.False(t, record.Undoable, "a dropped stash entry leaves no ref to rewind")
}

func TestStashApply_KeepsTheEntry(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("README.md", "scribbled\n")
	h.git("stash", "push", "-q", "-m", "wip")
	ops := h.ops()

	// when
	_, err := ops.StashApply(t.Context(), "stash@{0}")

	// then
	require.NoError(t, err)
	assert.Equal(t, "scribbled\n", h.read("README.md"))
	assert.Equal(t, 1, h.stashCount())
}

func TestStashDrop_DeclinedKeepsTheEntry(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("README.md", "scribbled\n")
	h.git("stash", "push", "-q", "-m", "wip")
	ops := h.ops()
	h.confirm = false

	// when
	_, err := ops.StashDrop(t.Context(), "stash@{0}")

	// then
	require.ErrorIs(t, err, gitops.ErrDeclined)
	assert.Equal(t, 1, h.stashCount())
	assert.Empty(t, ops.Journal())
}

func TestStashDrop_DropsAfterConfirm(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("README.md", "scribbled\n")
	h.git("stash", "push", "-q", "-m", "wip")
	ops := h.ops()
	h.confirm = true

	// when
	record, err := ops.StashDrop(t.Context(), "stash@{0}")

	// then
	require.NoError(t, err)
	assert.Equal(t, 0, h.stashCount())
	assert.Equal(t, gitops.OpStashDrop, record.Kind)
	assert.False(t, record.Undoable)
	require.Len(t, h.prompts, 1)
}

func TestStashBranch_CreatesABranchFromTheStashAndTakesTheEntry(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("README.md", "scribbled\n")
	ops := h.ops()
	_, err := ops.StashPush(t.Context(), "wip")
	require.NoError(t, err)

	// when
	record, err := ops.StashBranch(t.Context(), "wip-branch", "stash@{0}")

	// then
	require.NoError(t, err)
	assert.Equal(t, "wip-branch", h.currentBranch())
	assert.Equal(t, "scribbled\n", h.read("README.md"))
	assert.Equal(t, 0, h.stashCount())
	assert.Equal(t, gitops.OpStashBranch, record.Kind)
}

func TestStashBranch_RefusesABlankName(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("README.md", "scribbled\n")
	ops := h.ops()
	_, err := ops.StashPush(t.Context(), "wip")
	require.NoError(t, err)

	// when
	_, err = ops.StashBranch(t.Context(), " ", "stash@{0}")

	// then
	require.ErrorIs(t, err, gitops.ErrNoBranch)
	assert.Equal(t, "main", h.currentBranch())
	assert.Equal(t, 1, h.stashCount())
}
