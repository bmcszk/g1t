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

func TestCreateTag_LightweightPointsStraightAtTheCommit(t *testing.T) {
	// given
	h := newHarness(t)
	ops := h.ops()

	// when
	record, err := ops.CreateTag(t.Context(), "v1.0.0", "")

	// then
	require.NoError(t, err)
	assert.Equal(t, h.head(), strings.TrimSpace(h.git("rev-parse", "v1.0.0")))
	assert.Equal(t, "commit", strings.TrimSpace(h.git("cat-file", "-t", "v1.0.0")))
	assert.Equal(t, gitops.OpTagCreate, record.Kind)
	assert.True(t, record.Undoable)
}

func TestCreateTag_AnnotatedCarriesTheMessage(t *testing.T) {
	// given
	h := newHarness(t)
	ops := h.ops()

	// when
	_, err := ops.CreateTag(t.Context(), "v2.0.0", "release two")

	// then
	require.NoError(t, err)
	assert.Equal(t, "tag", strings.TrimSpace(h.git("cat-file", "-t", "v2.0.0")))
	subject := strings.TrimSpace(h.git("for-each-ref", "--format=%(contents:subject)", "refs/tags/v2.0.0"))
	assert.Equal(t, "release two", subject)
}

func TestCreateTag_UndoDeletesIt(t *testing.T) {
	// given
	h := newHarness(t)
	ops := h.ops()
	record, err := ops.CreateTag(t.Context(), "v1.0.0", "")
	require.NoError(t, err)

	// when
	err = record.Inverse(t.Context())

	// then
	require.NoError(t, err)
	assert.NotContains(t, h.git("tag", "-l"), "v1.0.0")
}

func TestCreateTag_RejectsABlankName(t *testing.T) {
	// given
	h := newHarness(t)
	ops := h.ops()

	// when
	_, err := ops.CreateTag(t.Context(), "  ", "")

	// then
	require.ErrorIs(t, err, gitops.ErrNoTag)
}

func TestDeleteTag_DeclinedKeepsIt(t *testing.T) {
	// given
	h := newHarness(t)
	h.git("tag", "v1.0.0")
	ops := h.ops()
	h.confirm = false

	// when
	_, err := ops.DeleteTag(t.Context(), "v1.0.0")

	// then
	require.ErrorIs(t, err, gitops.ErrDeclined)
	assert.Contains(t, h.git("tag", "-l"), "v1.0.0")
	require.Len(t, h.prompts, 1)
	assert.Equal(t, "Delete tag", h.prompts[0].title)
}

func TestDeleteTag_RemovesItAfterConfirm(t *testing.T) {
	// given
	h := newHarness(t)
	h.git("tag", "v1.0.0")
	ops := h.ops()
	h.confirm = true

	// when
	record, err := ops.DeleteTag(t.Context(), "v1.0.0")

	// then
	require.NoError(t, err)
	assert.NotContains(t, h.git("tag", "-l"), "v1.0.0")
	assert.Equal(t, gitops.OpTagDelete, record.Kind)
	assert.Nil(t, record.Inverse)
}

func TestPushTag_PublishesTheTag(t *testing.T) {
	// given
	h := newHarness(t)
	h.git("tag", "v1.0.0")
	ops := h.ops()
	h.confirm = true

	// when
	record, err := ops.PushTag(t.Context(), "origin", "v1.0.0")

	// then
	require.NoError(t, err)
	assert.Contains(t, h.git("ls-remote", "--tags", "origin"), "refs/tags/v1.0.0")
	assert.Equal(t, gitops.OpTagPush, record.Kind)
}

func TestPushTag_DeclinedKeepsItOffTheRemote(t *testing.T) {
	// given
	h := newHarness(t)
	h.git("tag", "v1.0.0")
	ops := h.ops()
	h.confirm = false

	// when
	_, err := ops.PushTag(t.Context(), "origin", "v1.0.0")

	// then
	require.ErrorIs(t, err, gitops.ErrDeclined)
	assert.NotContains(t, h.git("ls-remote", "--tags", "origin"), "refs/tags/v1.0.0")
	require.Len(t, h.prompts, 1)
}

func TestSetUpstream_PointsTheBranchAtTheRemoteBranch(t *testing.T) {
	// given
	h := newHarness(t)
	h.git("checkout", "-q", "-b", "topic")
	h.git("push", "-q", "origin", "topic")
	h.git("checkout", "-q", "main")
	ops := h.ops()

	// when
	record, err := ops.SetUpstream(t.Context(), "topic", "origin/topic")

	// then
	require.NoError(t, err)
	assert.Equal(t, "origin/topic", strings.TrimSpace(h.git("rev-parse", "--abbrev-ref", "topic@{upstream}")))
	assert.Equal(t, gitops.OpBranchUpstream, record.Kind)
}

func TestSetUpstream_RejectsABlankUpstream(t *testing.T) {
	// given
	h := newHarness(t)
	ops := h.ops()

	// when
	_, err := ops.SetUpstream(t.Context(), "main", " ")

	// then
	require.ErrorIs(t, err, gitops.ErrNoBranch)
}

func TestPrune_DropsStaleRemoteTrackingBranches(t *testing.T) {
	// given
	h := newHarness(t)
	h.git("push", "-q", "origin", "main:topic")
	h.git("fetch", "-q", "origin")
	h.gitIn(h.bare, "branch", "-D", "topic")
	ops := h.ops()
	h.ack = true

	// when
	record, err := ops.Prune(t.Context(), "origin")

	// then
	require.NoError(t, err)
	assert.NotContains(t, h.git("branch", "-r"), "origin/topic")
	assert.Equal(t, gitops.OpRemotePrune, record.Kind)
}

func TestPrune_DeclinedLeavesTheTrackingBranch(t *testing.T) {
	// given
	h := newHarness(t)
	h.git("push", "-q", "origin", "main:topic")
	h.git("fetch", "-q", "origin")
	ops := h.ops()
	h.ack = false

	// when
	_, err := ops.Prune(t.Context(), "origin")

	// then
	require.ErrorIs(t, err, gitops.ErrDeclined)
	assert.Contains(t, h.git("branch", "-r"), "origin/topic")
	require.Len(t, h.prompts, 1)
	assert.Equal(t, "Prune remote", h.prompts[0].title)
	assert.Equal(t, "prune", h.prompts[0].phrase)
}
