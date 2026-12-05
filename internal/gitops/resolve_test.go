// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/gitops"
)

func TestConflictBlocks_ReadsTheMarkerSides(t *testing.T) {
	// given a merge stopped on a conflict of side into main
	h := newHarness(t)
	h.conflict()

	// when
	blocks, err := h.ops().ConflictBlocks(t.Context(), "README.md")

	// then the current branch is ours and the merged branch is theirs
	require.NoError(t, err)
	require.Len(t, blocks, 1)
	assert.Equal(t, []string{"main\n"}, blocks[0].Ours)
	assert.Equal(t, []string{"side\n"}, blocks[0].Theirs)
}

func TestResolveConflict_WritesAndStagesTheChosenSide(t *testing.T) {
	// given a merge stopped on a conflict
	h := newHarness(t)
	h.conflict()
	ops := h.ops()

	// when the block is resolved in the merged branch's favor
	require.NoError(t, ops.ResolveConflict(t.Context(), "README.md", []gitops.ConflictSide{gitops.SideTheirs}))

	// then the file holds that side and the index carries it, with no markers left
	assert.Equal(t, "side\n", h.read("README.md"))
	assert.Equal(t, "M  README.md", h.status())
}

func TestResolveConflict_ThenTheMenuFinishesTheMerge(t *testing.T) {
	// given a merge stopped on a conflict and resolved through the picker
	h := newHarness(t)
	h.conflict()
	ops := h.ops()
	require.NoError(t, ops.ResolveConflict(t.Context(), "README.md", []gitops.ConflictSide{gitops.SideTheirs}))

	// when the in-progress menu continues
	require.NoError(t, ops.Continue(t.Context()))

	// then the merge commit landed and the worktree is clean
	state, open, err := ops.InProgress(t.Context())
	require.NoError(t, err)
	assert.False(t, open)
	assert.Equal(t, gitops.StateIdle, state.Kind)
	assert.Equal(t, "Merge branch 'side'", h.subject())
	assert.Len(t, h.parentsOf("HEAD"), 2)
	assert.Equal(t, "side\n", h.read("README.md"))
	assert.Empty(t, h.status())
}

func TestResolveConflict_RefusesAPathWithoutMarkers(t *testing.T) {
	// given a merge stopped on a conflict and another file that never conflicted
	h := newHarness(t)
	h.conflict()
	h.write("notes.txt", "plain\n")

	// when
	err := h.ops().ResolveConflict(t.Context(), "notes.txt", nil)

	// then
	require.ErrorIs(t, err, gitops.ErrNoConflicts)
}

func TestResolveConflict_RefusesAMissingChoice(t *testing.T) {
	// given
	h := newHarness(t)
	h.conflict()

	// when
	err := h.ops().ResolveConflict(t.Context(), "README.md", nil)

	// then
	require.ErrorIs(t, err, gitops.ErrConflictChoiceCount)
}

func TestResolveConflict_RefusesAPathOutsideTheWorktree(t *testing.T) {
	// given
	h := newHarness(t)

	// when
	err := h.ops().ResolveConflict(t.Context(), "../outside.txt", []gitops.ConflictSide{gitops.SideOurs})

	// then
	require.ErrorIs(t, err, gitops.ErrConflictedPath)
}

func TestResolveConflict_RefusesReadOnly(t *testing.T) {
	// given
	h := newHarness(t)
	h.conflict()
	ops := h.ops()
	ops.SetReadOnly(true)

	// when
	err := ops.ResolveConflict(t.Context(), "README.md", []gitops.ConflictSide{gitops.SideOurs})

	// then
	require.ErrorIs(t, err, gitops.ErrReadOnly)
	assert.Equal(t, "UU README.md", h.status())
}

func TestUndoResolveConflict_RestoresTheMarkerBlocks(t *testing.T) {
	// given a conflict resolved and staged
	h := newHarness(t)
	h.conflict()
	ops := h.ops()
	require.NoError(t, ops.ResolveConflict(t.Context(), "README.md", []gitops.ConflictSide{gitops.SideTheirs}))

	// when the resolution is undone
	require.NoError(t, ops.UndoResolveConflict(t.Context(), "README.md"))

	// then git's marker blocks are back and the path is unmerged again
	assert.Equal(t, "UU README.md", h.status())
	assert.Contains(t, h.read("README.md"), "<<<<<<<")
	assert.Contains(t, h.read("README.md"), ">>>>>>>")
}
