// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/gitops"
)

func TestHistory_UndoAFreshCommitStagesTheChangeBack(t *testing.T) {
	// given a commit the history recorded
	h := newHarness(t)
	h.write("README.md", "changed\n")
	h.git("add", "README.md")
	ops := h.ops()
	before := h.head()
	_, err := ops.Commit(t.Context(), "change readme")
	require.NoError(t, err)

	// when the newest operation is taken back
	step, err := ops.History().Undo(t.Context())

	// then HEAD stands where it did before the commit and the change is staged again
	require.NoError(t, err)
	assert.Equal(t, gitops.OpCommit, step.Kind)
	assert.Equal(t, "base", step.Subject)
	assert.Equal(t, before, h.head())
	assert.Equal(t, "M  README.md", h.status())
}

func TestHistory_RedoReplaysTheUndoneCommitOntoTheSameTree(t *testing.T) {
	// given a commit that was taken back
	h := newHarness(t)
	h.write("README.md", "changed\n")
	h.git("add", "README.md")
	ops := h.ops()
	_, err := ops.Commit(t.Context(), "change readme")
	require.NoError(t, err)
	undone, tree := h.head(), h.tree()
	_, err = ops.History().Undo(t.Context())
	require.NoError(t, err)

	// when the taken-back operation is replayed
	step, err := ops.History().Redo(t.Context())

	// then the tree is the one the undone commit carried, staged and committed alike
	require.NoError(t, err)
	assert.Equal(t, gitops.OpCommit, step.Kind)
	assert.Equal(t, "change readme", step.Subject)
	assert.Equal(t, undone, h.head(), "the fixed fixture date makes the replay the same commit object")
	assert.Equal(t, tree, h.tree())
	assert.Equal(t, tree, h.indexTree())
	assert.Empty(t, h.status())
}

func TestHistory_UndoAHardResetPutsHeadAndTreeBack(t *testing.T) {
	// given a hard reset of a clean tree onto the parent commit
	h := newHarness(t)
	h.write("next.txt", "next\n")
	h.commitAll("second commit")
	ops := h.ops()
	head, tree := h.head(), h.tree()
	h.confirm, h.ack = true, true
	_, err := ops.ResetHard(t.Context(), "HEAD~1")
	require.NoError(t, err)
	require.Equal(t, "base", h.subject())

	// when the reset is taken back
	step, err := ops.History().Undo(t.Context())

	// then HEAD and the whole tree are the pre-reset ones, and the index carries the same tree
	require.NoError(t, err)
	assert.Equal(t, gitops.OpResetHard, step.Kind)
	assert.Equal(t, head, h.head())
	assert.Equal(t, tree, h.tree())
	assert.Equal(t, tree, h.indexTree())
	assert.True(t, h.exists("next.txt"))
}

func TestHistory_UndoAPushRefusesAndKeepsTheRing(t *testing.T) {
	// given a staged edit behind a commit that reached the shared remote
	h := newHarness(t)
	h.write("published.txt", "published\n")
	h.commitAll("published commit")
	h.write("behind.txt", "behind\n")
	ops := h.ops()
	_, err := ops.Stage(t.Context(), "behind.txt")
	require.NoError(t, err)
	h.confirm, h.ack = true, true
	_, err = ops.Push(t.Context(), "origin", "main")
	require.NoError(t, err)
	head := h.head()

	// when the push is taken back
	step, err := ops.History().Undo(t.Context())

	// then the refusal names the published operation and the step it walls off (pinned 2026-12-07), and nothing moved
	require.ErrorIs(t, err, gitops.ErrCannotUndo)
	assert.Equal(t, "cannot undo: push is not undoable; 1 earlier step is blocked", err.Error())
	assert.Equal(t, gitops.Step{}, step)
	assert.Equal(t, head, h.head())
	assert.Len(t, ops.Journal(), 2, "the ring keeps the operation it refused")
}

func TestHistory_UndoADroppedStashRefuses(t *testing.T) {
	// given a stash entry that was dropped
	h := newHarness(t)
	h.write("README.md", "wip\n")
	ops := h.ops()
	_, err := ops.StashPush(t.Context(), "wip")
	require.NoError(t, err)
	h.confirm = true
	_, err = ops.StashDrop(t.Context(), "stash@{0}")
	require.NoError(t, err)
	require.Equal(t, 0, h.stashCount())

	// when the drop is taken back
	_, err = ops.History().Undo(t.Context())

	// then the refusal names the operation whose ref is gone
	require.ErrorIs(t, err, gitops.ErrCannotUndo)
	assert.Equal(t, "cannot undo: stash-drop is not undoable; 1 earlier step is blocked", err.Error())
	assert.Equal(t, 0, h.stashCount())
	assert.Len(t, ops.Journal(), 2)
}

func TestHistory_UndoADeletedBranchRefuses(t *testing.T) {
	// given a branch that was deleted
	h := newHarness(t)
	ops := h.ops()
	_, err := ops.CreateBranch(t.Context(), "topic", "")
	require.NoError(t, err)
	h.confirm = true
	_, err = ops.DeleteBranch(t.Context(), "topic", false)
	require.NoError(t, err)
	require.NotContains(t, h.branches(), "topic")

	// when the delete is taken back
	_, err = ops.History().Undo(t.Context())

	// then the refusal names the operation whose ref is gone
	require.ErrorIs(t, err, gitops.ErrCannotUndo)
	assert.Equal(t, "cannot undo: branch-delete is not undoable; 1 earlier step is blocked", err.Error())
	assert.NotContains(t, h.branches(), "topic")
}

func TestHistory_UndoWithoutARecordRefuses(t *testing.T) {
	// given a session that recorded nothing
	h := newHarness(t)
	head := h.head()

	// when undo runs
	_, err := h.ops().History().Undo(t.Context())

	// then it says there is nothing to take back
	require.ErrorIs(t, err, gitops.ErrNothingToUndo)
	assert.Equal(t, "nothing to undo", err.Error())
	assert.Equal(t, head, h.head())
}

func TestHistory_RedoWithoutAnUndoneRecordRefuses(t *testing.T) {
	// given a session whose only operation was never taken back
	h := newHarness(t)
	h.write("README.md", "changed\n")
	h.git("add", "README.md")
	ops := h.ops()
	_, err := ops.Commit(t.Context(), "change readme")
	require.NoError(t, err)
	head := h.head()

	// when redo runs
	_, err = ops.History().Redo(t.Context())

	// then it says there is nothing to replay and the commit stands
	require.ErrorIs(t, err, gitops.ErrNothingToRedo)
	assert.Equal(t, "nothing to redo", err.Error())
	assert.Equal(t, head, h.head())
}

func TestHistory_UndoRefusesOnceAnotherWriterMovedHead(t *testing.T) {
	// given a commit this session made and a later one another writer landed
	h := newHarness(t)
	h.write("README.md", "changed\n")
	h.git("add", "README.md")
	ops := h.ops()
	_, err := ops.Commit(t.Context(), "change readme")
	require.NoError(t, err)
	h.write("later.txt", "later\n")
	h.commitAll("later work")

	// when the recorded commit is taken back
	_, err = ops.History().Undo(t.Context())

	// then the history refuses because the repository moved past it
	require.ErrorIs(t, err, gitops.ErrHeadMoved)
	assert.Equal(t, "later work", h.subject())
	assert.Len(t, ops.Journal(), 1, "the refused operation stays on the ring")
}

func TestHistory_ANewOperationDropsTheRedoStack(t *testing.T) {
	// given an undone commit
	h := newHarness(t)
	h.write("README.md", "changed\n")
	h.git("add", "README.md")
	ops := h.ops()
	_, err := ops.Commit(t.Context(), "change readme")
	require.NoError(t, err)
	_, err = ops.History().Undo(t.Context())
	require.NoError(t, err)

	// when a new operation records itself on top
	h.write("other.txt", "other\n")
	h.git("add", "other.txt")
	_, err = ops.Stage(t.Context(), "other.txt")
	require.NoError(t, err)

	// then the redo stack is gone: that branch of the history was left behind
	_, err = ops.History().Redo(t.Context())
	require.ErrorIs(t, err, gitops.ErrNothingToRedo)
}
