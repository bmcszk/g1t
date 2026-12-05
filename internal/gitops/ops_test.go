// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/gitops"
)

func TestSetReadOnly_RefusesEveryWriteOperation(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("README.md", "scribbled\n")
	h.write("notes.txt", "untracked\n")
	h.git("stash", "push", "-q", "-m", "wip", "README.md")
	h.write("README.md", "scribbled\n")
	h.git("add", "README.md")
	ops := h.ops()
	ops.SetReadOnly(true)
	h.confirm, h.ack = true, true

	calls := []struct {
		name string
		run  func() error
	}{
		{name: "Stage", run: func() error { _, err := ops.Stage(t.Context(), "README.md"); return err }},
		{name: "Unstage", run: func() error { _, err := ops.Unstage(t.Context(), "README.md"); return err }},
		{name: "DiscardUnstaged", run: func() error { _, err := ops.DiscardUnstaged(t.Context(), "README.md"); return err }},
		{name: "DiscardUntracked", run: func() error { _, err := ops.DiscardUntracked(t.Context(), "notes.txt"); return err }},
		{name: "Commit", run: func() error { _, err := ops.Commit(t.Context(), "msg"); return err }},
		{name: "Amend", run: func() error { _, err := ops.Amend(t.Context(), "msg"); return err }},
		{name: "CreateBranch", run: func() error { _, err := ops.CreateBranch(t.Context(), "topic", ""); return err }},
		{name: "Checkout", run: func() error { _, err := ops.Checkout(t.Context(), "topic"); return err }},
		{name: "DeleteBranch", run: func() error { _, err := ops.DeleteBranch(t.Context(), "topic", false); return err }},
		{name: "RenameBranch", run: func() error { _, err := ops.RenameBranch(t.Context(), "topic", "other"); return err }},
		{name: "DeleteRemoteBranch", run: func() error { _, err := ops.DeleteRemoteBranch(t.Context(), "origin", "topic"); return err }},
		{name: "StashPush", run: func() error { _, err := ops.StashPush(t.Context(), "wip"); return err }},
		{name: "StashPop", run: func() error { _, err := ops.StashPop(t.Context(), "stash@{0}"); return err }},
		{name: "StashApply", run: func() error { _, err := ops.StashApply(t.Context(), "stash@{0}"); return err }},
		{name: "StashDrop", run: func() error { _, err := ops.StashDrop(t.Context(), "stash@{0}"); return err }},
		{name: "Push", run: func() error { _, err := ops.Push(t.Context(), "origin", "main"); return err }},
		{name: "PushForce", run: func() error { _, err := ops.PushForce(t.Context(), "origin", "main"); return err }},
		{name: "Pull", run: func() error { _, err := ops.Pull(t.Context(), "origin", "main"); return err }},
		{name: "Fetch", run: func() error { _, err := ops.Fetch(t.Context(), "origin"); return err }},
	}

	for _, call := range calls {
		// when
		err := call.run()

		// then
		require.ErrorIsf(t, err, gitops.ErrReadOnly, "%s ran while read-only", call.name)
	}
	assert.Empty(t, ops.Journal())
	assert.Empty(t, h.prompts, "a refused op must not ask anything")
}

func TestSetReadOnly_OffLeavesTheGateOpen(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("README.md", "scribbled\n")
	ops := h.ops()
	ops.SetReadOnly(true)
	ops.SetReadOnly(false)

	// when
	_, err := ops.Stage(t.Context(), "README.md")

	// then
	require.NoError(t, err)
	assert.Equal(t, "M  README.md", h.status())
}

func TestJournal_KeepsTheNewestOperationsOnly(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("README.md", "scribbled\n")
	ops := h.ops()
	for range 40 {
		_, err := ops.Stage(t.Context(), "README.md")
		require.NoError(t, err)
		_, err = ops.Unstage(t.Context(), "README.md")
		require.NoError(t, err)
	}

	// when
	journal := ops.Journal()

	// then
	require.Len(t, journal, 32)
	assert.Equal(t, gitops.OpUnstage, journal[0].Kind, "newest first")
	assert.Equal(t, gitops.OpStage, journal[len(journal)-1].Kind, "the oldest 48 operations fell out of the ring")
}

func TestJournal_ReturnsACopy(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("README.md", "scribbled\n")
	ops := h.ops()
	_, err := ops.Stage(t.Context(), "README.md")
	require.NoError(t, err)

	// when
	ops.Journal()[0] = gitops.OpRecord{Kind: "tampered"}

	// then
	assert.Equal(t, gitops.OpStage, ops.Journal()[0].Kind)
}

func TestCommitUndo_RefusesOnceHeadMoved(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("README.md", "changed\n")
	h.git("add", "README.md")
	ops := h.ops()
	record, err := ops.Commit(t.Context(), "change readme")
	require.NoError(t, err)
	h.write("later.txt", "later\n")
	h.commitAll("later work")

	// when
	err = record.Inverse(t.Context())

	// then
	require.ErrorIs(t, err, gitops.ErrHeadMoved)
	assert.Equal(t, "later work", h.subject())
}
