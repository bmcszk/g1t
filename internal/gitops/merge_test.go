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

func TestMerge_FastForwardsWhenTheBranchIsAhead(t *testing.T) {
	// given a branch one commit ahead of main
	h := newHarness(t)
	feature := h.mergeBranch()

	// when
	state, err := h.ops().Merge(t.Context(), "feature", gitops.MergeDefault)

	// then main moved onto that commit without a merge commit
	require.NoError(t, err)
	assert.Equal(t, gitops.StateIdle, state.Kind)
	assert.Equal(t, feature, h.head())
	assert.Equal(t, "feature\nbase", h.subjects())
	assert.Equal(t, "feature\n", h.read("f.txt"))
}

func TestMerge_NoFFRecordsAMergeCommit(t *testing.T) {
	// given
	h := newHarness(t)
	h.mergeBranch()

	// when
	state, err := h.ops().Merge(t.Context(), "feature", gitops.MergeNoFF)

	// then the merge commit has two parents and the branch's file is in the tree
	require.NoError(t, err)
	assert.Equal(t, gitops.StateIdle, state.Kind)
	assert.Equal(t, "Merge branch 'feature'", h.subject())
	assert.Len(t, h.parentsOf("HEAD"), 2, "a merge commit joins two parents")
	assert.Equal(t, "feature\n", h.read("f.txt"))
}

func TestMerge_SquashLeavesTheChangesStaged(t *testing.T) {
	// given
	h := newHarness(t)
	base := h.head()
	h.mergeBranch()

	// when
	state, err := h.ops().Merge(t.Context(), "feature", gitops.MergeSquash)

	// then HEAD did not move and the branch's file sits in the index
	require.NoError(t, err)
	assert.Equal(t, gitops.StateIdle, state.Kind)
	assert.Equal(t, base, h.head())
	assert.Equal(t, "A  f.txt", h.status())
	assert.Equal(t, "f.txt", strings.TrimSpace(h.git("diff", "--cached", "--name-only")))
}

func TestMerge_FFOnlyRefusesADivergedBranch(t *testing.T) {
	// given a branch and main that both added their own file
	h := newHarness(t)
	h.mergeBranch()
	h.write("m.txt", "main\n")
	h.commitAll("main edit")
	head := h.head()

	// when
	_, err := h.ops().Merge(t.Context(), "feature", gitops.MergeFFOnly)

	// then nothing merged and the worktree is untouched
	require.Error(t, err)
	assert.Equal(t, head, h.head())
	assert.Empty(t, h.status())
}

func TestMerge_ConflictLandsInProgress(t *testing.T) {
	// given two branches that rewrote the same line
	h := newHarness(t)
	h.diverged()

	// when
	state, err := h.ops().Merge(t.Context(), "side", gitops.MergeDefault)

	// then the stop is reported as state and the menu owns the finish
	require.NoError(t, err)
	assert.Equal(t, gitops.StateMerge, state.Kind)
	assert.Equal(t, "side", state.Step)
	assert.Equal(t, "UU README.md", h.status())
}

func TestMerge_AbortRestoresHeadIndexAndTree(t *testing.T) {
	// given a merge stopped on a conflict
	h := newHarness(t)
	h.diverged()
	before := snapshotOf(h)
	ops := h.ops()
	_, err := ops.Merge(t.Context(), "side", gitops.MergeDefault)
	require.NoError(t, err)

	// when
	require.NoError(t, ops.Abort(t.Context()))

	// then HEAD, the index, the tree, and the worktree are exactly where they stood
	assert.Equal(t, before, snapshotOf(h))
}

func TestMerge_RefusesAMissingBranch(t *testing.T) {
	// given
	h := newHarness(t)

	// when
	_, err := h.ops().Merge(t.Context(), "", gitops.MergeDefault)

	// then
	require.ErrorIs(t, err, gitops.ErrNoBranch)
}

func TestMerge_RefusesReadOnly(t *testing.T) {
	// given
	h := newHarness(t)
	h.mergeBranch()
	ops := h.ops()
	ops.SetReadOnly(true)
	head := h.head()

	// when
	_, err := ops.Merge(t.Context(), "feature", gitops.MergeDefault)

	// then
	require.ErrorIs(t, err, gitops.ErrReadOnly)
	assert.Equal(t, head, h.head())
}

// mergeBranch adds a branch "feature" holding one commit that adds f.txt, and leaves main checked out.
func (h *harness) mergeBranch() string {
	h.t.Helper()

	h.git("checkout", "-q", "-b", "feature")
	h.write("f.txt", "feature\n")
	h.commitAll("feature")
	sha := h.head()
	h.git("checkout", "-q", "main")

	return sha
}

func (h *harness) parentsOf(rev string) []string {
	return strings.Fields(h.git("rev-list", "--parents", "-n", "1", rev))[1:]
}
