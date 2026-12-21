// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/gitops"
)

func TestPush_PublishesTheBranch(t *testing.T) {
	// given
	h := newHarness(t)
	h.git("checkout", "-q", "-b", "topic")
	h.write("topic.txt", "topic\n")
	h.commitAll("topic work")
	ops := h.ops()

	// when
	record, err := ops.Push(t.Context(), "origin", "topic")

	// then
	require.NoError(t, err)
	assert.Contains(t, h.git("ls-remote", "--heads", "origin"), "refs/heads/topic")
	assert.Equal(t, gitops.OpPush, record.Kind)
	assert.False(t, record.Undoable)
	assert.Nil(t, record.Inverse)
}

func TestPull_FastForwardsToTheRemoteCommit(t *testing.T) {
	// given
	h := newHarness(t)
	other := h.clone()
	other.write("shared.txt", "from the other clone\n")
	other.commitAll("other work")
	other.git("push", "-q", "origin", "main")
	ops := h.ops()

	// when
	record, err := ops.Pull(t.Context(), "origin", "main")

	// then
	require.NoError(t, err)
	assert.Equal(t, other.head(), h.head())
	assert.Equal(t, "from the other clone\n", h.read("shared.txt"))
	assert.Equal(t, gitops.OpPull, record.Kind)
	assert.NotEqual(t, record.Before.Head, record.After.Head)
	assert.False(t, record.Undoable)
}

func TestFetch_AdvancesTheRemoteTrackingRefOnly(t *testing.T) {
	// given
	h := newHarness(t)
	before := h.head()
	other := h.clone()
	other.write("shared.txt", "later\n")
	other.commitAll("later work")
	other.git("push", "-q", "origin", "main")
	ops := h.ops()

	// when
	record, err := ops.Fetch(t.Context(), "origin")

	// then
	require.NoError(t, err)
	assert.Equal(t, other.head(), strings.TrimSpace(h.git("rev-parse", "origin/main")))
	assert.Equal(t, before, h.head())
	assert.False(t, h.exists("shared.txt"))
	assert.Equal(t, gitops.OpFetch, record.Kind)
	assert.False(t, record.Undoable)
}

func TestPushForce_NeedsTheRemoteBranchTyped(t *testing.T) {
	// given
	h := newHarness(t)
	h.git("commit", "-q", "--amend", "-m", "rewritten base")
	ops := h.ops()
	h.ack = false

	// when
	_, err := ops.PushForce(t.Context(), "origin", "main")

	// then
	require.ErrorIs(t, err, gitops.ErrDeclined)
	assert.NotEqual(t, h.head(), h.remoteHead("main"))
	require.Len(t, h.prompts, 1)
	assert.Equal(t, "origin/main", h.prompts[0].phrase)
}

func TestPushForce_OverwritesWithLease(t *testing.T) {
	// given
	h := newHarness(t)
	h.git("commit", "-q", "--amend", "-m", "rewritten base")
	ops := h.ops()
	h.ack = true

	// when
	record, err := ops.PushForce(t.Context(), "origin", "main")

	// then
	require.NoError(t, err)
	assert.Equal(t, h.head(), h.remoteHead("main"))
	assert.Equal(t, gitops.OpPushForce, record.Kind)
	assert.False(t, record.Undoable)
}

func TestPush_RejectsBlankRemote(t *testing.T) {
	// given
	h := newHarness(t)
	ops := h.ops()

	// when
	_, err := ops.Push(t.Context(), " ", "main")

	// then
	require.ErrorIs(t, err, gitops.ErrNoRemote)
}

func TestPrune_JournalRecordsItAsNotUndoable(t *testing.T) {
	// given a stale tracking branch and the phrase typed back
	h := newHarness(t)
	h.git("push", "-q", "origin", "main:topic")
	h.git("fetch", "-q", "origin")
	h.gitIn(h.bare, "branch", "-D", "topic")
	ops := h.ops()
	h.ack = true

	// when
	record, err := ops.Prune(t.Context(), "origin")

	// then the pruned refs' object names are not captured, so the undo stack has a wall in front of it
	require.NoError(t, err)
	assert.False(t, record.Undoable)
	assert.Nil(t, record.Inverse)
	require.Len(t, ops.Journal(), 1)
	assert.Equal(t, gitops.OpRemotePrune, ops.Journal()[0].Kind)
	assert.False(t, ops.Journal()[0].Undoable)
}

func TestAddRemote_AddsTheFixtureRemote(t *testing.T) {
	// given a bare fixture remote beside the origin one
	h := newHarness(t)
	mirror := filepath.Join(t.TempDir(), "mirror.git")
	h.gitIn(filepath.Dir(mirror), "init", "-q", "--bare", mirror)
	ops := h.ops()

	// when AddRemote names it
	record, err := ops.AddRemote(t.Context(), "mirror", mirror)

	// then git remote -v carries the new remote and the record names the op
	require.NoError(t, err)
	assert.Contains(t, h.git("remote", "-v"), "mirror\t"+mirror)
	assert.Equal(t, gitops.OpRemoteAdd, record.Kind)
}

func TestSetRemoteURL_ChangesTheFixtureURL(t *testing.T) {
	// given a second bare fixture remote and the existing origin
	h := newHarness(t)
	mirror := filepath.Join(t.TempDir(), "mirror.git")
	h.gitIn(filepath.Dir(mirror), "init", "-q", "--bare", mirror)
	ops := h.ops()

	// when SetRemoteURL points origin at it
	record, err := ops.SetRemoteURL(t.Context(), "origin", mirror)

	// then both fetch and push URL follow and the record names the op
	require.NoError(t, err)
	remoteLine := h.git("remote", "-v")
	assert.Contains(t, remoteLine, "origin\t"+mirror+" (fetch)")
	assert.Contains(t, remoteLine, "origin\t"+mirror+" (push)")
	assert.Equal(t, gitops.OpRemoteSetURL, record.Kind)
}

func TestRemoveRemote_AsksAndRemovesIt(t *testing.T) {
	// given a confirmed removal
	h := newHarness(t)
	h.confirm = true
	ops := h.ops()

	// when RemoveRemote runs
	record, err := ops.RemoveRemote(t.Context(), "origin")

	// then the remote is gone and the question was asked
	require.NoError(t, err)
	assert.NotContains(t, h.git("remote", "-v"), "origin")
	assert.Equal(t, gitops.OpRemoteRemove, record.Kind)
	require.Len(t, h.prompts, 1)
	assert.Equal(t, "Remove remote", h.prompts[0].title)
}

func TestRemoveRemote_DeclinedKeepsIt(t *testing.T) {
	// given a declined removal
	h := newHarness(t)
	h.confirm = false
	ops := h.ops()

	// when RemoveRemote runs
	_, err := ops.RemoveRemote(t.Context(), "origin")

	// then the remote stays and the call reports the decline
	require.ErrorIs(t, err, gitops.ErrDeclined)
	assert.Contains(t, h.git("remote", "-v"), "origin")
}
