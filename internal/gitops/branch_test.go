// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/gitops"
)

func TestCreateBranch_PointsAtHead(t *testing.T) {
	// given
	h := newHarness(t)
	ops := h.ops()

	// when
	record, err := ops.CreateBranch(t.Context(), "topic", "")

	// then
	require.NoError(t, err)
	assert.Equal(t, "main", h.currentBranch())
	assert.Contains(t, h.branches(), "topic")
	assert.Equal(t, h.head(), strings.TrimSpace(h.git("rev-parse", "topic")))
	assert.Equal(t, gitops.OpBranchCreate, record.Kind)
	assert.True(t, record.Undoable)
}

func TestCreateBranch_UndoDeletesIt(t *testing.T) {
	// given
	h := newHarness(t)
	ops := h.ops()
	record, err := ops.CreateBranch(t.Context(), "topic", "")
	require.NoError(t, err)

	// when
	err = record.Inverse(t.Context())

	// then
	require.NoError(t, err)
	assert.NotContains(t, h.branches(), "topic")
}

func TestCreateBranch_FromStartPoint(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("second.txt", "second\n")
	h.commitAll("second")
	older := strings.TrimSpace(h.git("rev-parse", "HEAD~1"))
	ops := h.ops()

	// when
	_, err := ops.CreateBranch(t.Context(), "topic", older)

	// then
	require.NoError(t, err)
	assert.Equal(t, older, strings.TrimSpace(h.git("rev-parse", "topic")))
}

func TestCheckout_SwitchesBranch(t *testing.T) {
	// given
	h := newHarness(t)
	h.git("branch", "topic")
	ops := h.ops()

	// when
	record, err := ops.Checkout(t.Context(), "topic")

	// then
	require.NoError(t, err)
	assert.Equal(t, "topic", h.currentBranch())
	assert.Equal(t, gitops.OpCheckout, record.Kind)
	assert.True(t, record.Undoable)
}

func TestCheckout_UndoReturnsToPreviousBranch(t *testing.T) {
	// given
	h := newHarness(t)
	h.git("branch", "topic")
	ops := h.ops()
	record, err := ops.Checkout(t.Context(), "topic")
	require.NoError(t, err)

	// when
	err = record.Inverse(t.Context())

	// then
	require.NoError(t, err)
	assert.Equal(t, "main", h.currentBranch())
}

func TestCheckout_CurrentBranchIsRefused(t *testing.T) {
	// given
	h := newHarness(t)
	ops := h.ops()

	// when
	_, err := ops.Checkout(t.Context(), "main")

	// then
	require.ErrorIs(t, err, gitops.ErrAlreadyOnBranch)
	assert.Equal(t, "main", h.currentBranch())
	assert.Empty(t, ops.Journal())
}

func TestDeleteBranch_RemovesMergedBranch(t *testing.T) {
	// given
	h := newHarness(t)
	h.git("branch", "topic")
	ops := h.ops()
	h.confirm = true

	// when
	record, err := ops.DeleteBranch(t.Context(), "topic", false)

	// then
	require.NoError(t, err)
	assert.NotContains(t, h.branches(), "topic")
	assert.Equal(t, gitops.OpBranchDelete, record.Kind)
	assert.False(t, record.Undoable, "a deleted branch has no reflog left to rewind")
	assert.Nil(t, record.Inverse)
	require.Len(t, h.prompts, 1)
}

func TestDeleteBranch_DeclinedKeepsIt(t *testing.T) {
	// given
	h := newHarness(t)
	h.git("branch", "topic")
	ops := h.ops()
	h.confirm = false

	// when
	_, err := ops.DeleteBranch(t.Context(), "topic", false)

	// then
	require.ErrorIs(t, err, gitops.ErrDeclined)
	assert.Contains(t, h.branches(), "topic")
	assert.Empty(t, ops.Journal())
}

func TestDeleteBranch_CheckedOutBranchIsRefused(t *testing.T) {
	// given
	h := newHarness(t)
	ops := h.ops()
	h.confirm = true

	// when
	_, err := ops.DeleteBranch(t.Context(), "main", false)

	// then
	require.ErrorIs(t, err, gitops.ErrDeleteHead)
	assert.Contains(t, h.branches(), "main")
	assert.Empty(t, h.prompts)
}

func TestDeleteBranch_ForceNeedsTheBranchNameTyped(t *testing.T) {
	// given
	h := newHarness(t)
	h.git("checkout", "-q", "-b", "topic")
	h.write("topic.txt", "topic\n")
	h.commitAll("topic work")
	h.git("checkout", "-q", "main")
	ops := h.ops()
	h.ack = false

	// when
	_, err := ops.DeleteBranch(t.Context(), "topic", true)

	// then
	require.ErrorIs(t, err, gitops.ErrDeclined)
	assert.Contains(t, h.branches(), "topic")
	require.Len(t, h.prompts, 1)
	assert.Equal(t, "topic", h.prompts[0].phrase)
}

func TestDeleteBranch_ForceDeletesUnmergedBranch(t *testing.T) {
	// given
	h := newHarness(t)
	h.git("checkout", "-q", "-b", "topic")
	h.write("topic.txt", "topic\n")
	h.commitAll("topic work")
	h.git("checkout", "-q", "main")
	ops := h.ops()
	h.ack = true

	// when
	_, err := ops.DeleteBranch(t.Context(), "topic", true)

	// then
	require.NoError(t, err)
	assert.NotContains(t, h.branches(), "topic")
}

func TestRenameBranch_RenamesAndUndoes(t *testing.T) {
	// given
	h := newHarness(t)
	h.git("branch", "topic")
	ops := h.ops()

	// when
	record, err := ops.RenameBranch(t.Context(), "topic", "renamed")

	// then
	require.NoError(t, err)
	assert.NotContains(t, h.branches(), "topic")
	assert.Contains(t, h.branches(), "renamed")
	assert.True(t, record.Undoable)
	require.NoError(t, record.Inverse(t.Context()))
	assert.Contains(t, h.branches(), "topic")
	assert.NotContains(t, h.branches(), "renamed")
}

func TestDeleteRemoteBranch_NeedsTheRemoteBranchTyped(t *testing.T) {
	// given
	h := newHarness(t)
	h.git("push", "-q", "origin", "main:topic")
	ops := h.ops()
	h.ack = false

	// when
	_, err := ops.DeleteRemoteBranch(t.Context(), "origin", "topic")

	// then
	require.ErrorIs(t, err, gitops.ErrDeclined)
	assert.Contains(t, h.git("ls-remote", "--heads", "origin"), "refs/heads/topic")
	require.Len(t, h.prompts, 1)
	assert.Equal(t, "origin/topic", h.prompts[0].phrase)
}

func TestDeleteRemoteBranch_DeletesAfterAck(t *testing.T) {
	// given
	h := newHarness(t)
	h.git("push", "-q", "origin", "main:topic")
	ops := h.ops()
	h.ack = true

	// when
	record, err := ops.DeleteRemoteBranch(t.Context(), "origin", "topic")

	// then
	require.NoError(t, err)
	assert.NotContains(t, h.git("ls-remote", "--heads", "origin"), "refs/heads/topic")
	assert.Equal(t, gitops.OpRemoteBranchDelete, record.Kind)
	assert.False(t, record.Undoable)
}

func TestCheckoutTracking_CreatesTheLocalTwin(t *testing.T) {
	// given a remote branch no local branch tracks
	h := newHarness(t)
	h.git("push", "-q", "origin", "main:topic")
	h.git("fetch", "-q", "origin")
	ops := h.ops()

	// when
	record, err := ops.CheckoutTracking(t.Context(), "origin", "topic")

	// then
	require.NoError(t, err)
	assert.Equal(t, "topic", h.currentBranch())
	assert.Equal(t, "origin/topic", strings.TrimSpace(h.git("rev-parse", "--abbrev-ref", "topic@{upstream}")))
	assert.Equal(t, gitops.OpCheckoutTracking, record.Kind)
	assert.True(t, record.Undoable)
}

func TestCheckoutTracking_UndoReturnsToThePreviousBranchAndDropsTheTwin(t *testing.T) {
	// given
	h := newHarness(t)
	h.git("push", "-q", "origin", "main:topic")
	h.git("fetch", "-q", "origin")
	ops := h.ops()
	record, err := ops.CheckoutTracking(t.Context(), "origin", "topic")
	require.NoError(t, err)

	// when
	err = record.Inverse(t.Context())

	// then
	require.NoError(t, err)
	assert.Equal(t, "main", h.currentBranch())
	assert.NotContains(t, h.branches(), "topic")
}

func TestCheckoutTracking_AnExistingLocalBranchIsRefusedByGit(t *testing.T) {
	// given a local branch already named after the remote one
	h := newHarness(t)
	h.git("push", "-q", "origin", "main:topic")
	h.git("fetch", "-q", "origin")
	h.git("branch", "topic")
	ops := h.ops()

	// when
	_, err := ops.CheckoutTracking(t.Context(), "origin", "topic")

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "already exists", "git's own refusal surfaces verbatim")
	assert.Equal(t, "main", h.currentBranch())
	assert.Empty(t, ops.Journal())
}

func TestCheckoutTracking_EmptyRemoteIsRefused(t *testing.T) {
	// given
	h := newHarness(t)
	ops := h.ops()

	// when
	_, err := ops.CheckoutTracking(t.Context(), " ", "topic")

	// then
	require.ErrorIs(t, err, gitops.ErrNoRemote)
}

func TestCheckoutTracking_UndoRefusesOnceHEADMoved(t *testing.T) {
	// given
	h := newHarness(t)
	h.git("push", "-q", "origin", "main:topic")
	h.git("fetch", "-q", "origin")
	ops := h.ops()
	record, err := ops.CheckoutTracking(t.Context(), "origin", "topic")
	require.NoError(t, err)
	h.write("later.txt", "later\n")
	h.commitAll("later work")

	// when
	err = record.Inverse(t.Context())

	// then
	require.ErrorIs(t, err, gitops.ErrHeadMoved)
	assert.Equal(t, "topic", h.currentBranch())
}
