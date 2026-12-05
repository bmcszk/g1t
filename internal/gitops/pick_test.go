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

func TestCherryPick_ReplaysTheTwoCommitsInAncestryOrder(t *testing.T) {
	// given two commits on a side branch, given newest first the way a sorted selection hands them over
	h := newHarness(t)
	one, two := h.sideHistory()
	ops := h.ops()

	// when
	state, err := ops.CherryPick(t.Context(), []string{two, one})

	// then both patches landed on main oldest first, and the replay is over
	require.NoError(t, err)
	assert.Equal(t, gitops.StateIdle, state.Kind)
	assert.Equal(t, "two commit\none commit\nbase", h.subjects())
	assert.Equal(t, "two\n", h.read("a.txt"))
	assert.Empty(t, h.status())
}

func TestCherryPick_PicksOnlyTheSelectedCommitsOfANonContiguousSelection(t *testing.T) {
	// given three commits on a side branch and a selection that skips the middle one
	h := newHarness(t)
	first, _, third := h.threeCommitSide()
	ops := h.ops()

	// when
	_, err := ops.CherryPick(t.Context(), []string{third, first})

	// then the unselected commit stayed behind
	require.NoError(t, err)
	assert.Equal(t, "third commit\nfirst commit\nbase", h.subjects())
	assert.Equal(t, "first\n", h.read("a.txt"))
	assert.Equal(t, "third\n", h.read("c.txt"))
	assert.False(t, h.exists("b.txt"), "the unselected commit stayed behind")
}

func TestCherryPick_ConflictLandsInProgressAndContinueCompletes(t *testing.T) {
	// given a side commit that rewrites the line main has already rewritten
	h := newHarness(t)
	h.diverged()
	h.git("checkout", "-q", "main")
	side := strings.TrimSpace(h.git("rev-parse", "side"))
	ops := h.ops()

	// when
	state, err := ops.CherryPick(t.Context(), []string{side})

	// then the stop is reported as state, not as an error
	require.NoError(t, err)
	assert.Equal(t, gitops.StateCherryPick, state.Kind)
	assert.Equal(t, "side", state.Step)
	assert.Equal(t, "UU README.md", h.status())

	// when the block is resolved in the picked commit's favor and the pick continued
	h.write("README.md", "side\n")
	h.git("add", "README.md")
	t.Setenv("GIT_EDITOR", noopEditor(t))
	require.NoError(t, ops.Continue(t.Context()))

	// then the pick landed and the operation is over
	state, ok, err := ops.InProgress(t.Context())
	require.NoError(t, err)
	assert.False(t, ok)
	assert.Equal(t, gitops.StateIdle, state.Kind)
	assert.Equal(t, "side\n", h.read("README.md"))
	assert.Empty(t, h.status())
}

func TestCherryPick_AbortRestoresThePrePickState(t *testing.T) {
	// given a cherry-pick stopped on a conflict
	h := newHarness(t)
	h.diverged()
	h.git("checkout", "-q", "main")
	side := strings.TrimSpace(h.git("rev-parse", "side"))
	before := snapshotOf(h)
	ops := h.ops()
	_, err := ops.CherryPick(t.Context(), []string{side})
	require.NoError(t, err)

	// when
	require.NoError(t, ops.Abort(t.Context()))

	// then HEAD, tree, and worktree are exactly where they stood
	assert.Equal(t, before, snapshotOf(h))
	assert.Empty(t, h.status())
}

func TestCherryPick_RefusesADirtyTree(t *testing.T) {
	// given
	h := newHarness(t)
	_, two := h.sideHistory()
	h.git("checkout", "-q", "main")
	h.write("README.md", "scribbled\n")
	head := h.head()

	// when
	_, err := h.ops().CherryPick(t.Context(), []string{two})

	// then
	require.ErrorIs(t, err, gitops.ErrDirtyWorktree)
	assert.Equal(t, head, h.head())
}

func TestCherryPick_RefusesAnEmptySelection(t *testing.T) {
	// given
	h := newHarness(t)

	// when
	_, err := h.ops().CherryPick(t.Context(), nil)

	// then
	require.ErrorIs(t, err, gitops.ErrNoRevision)
}

func TestCherryPick_RefusesAMissingCommit(t *testing.T) {
	// given
	h := newHarness(t)

	// when
	_, err := h.ops().CherryPick(t.Context(), []string{"0000000"})

	// then
	require.ErrorIs(t, err, gitops.ErrNoRevision)
}

func TestCherryPick_RefusesReadOnly(t *testing.T) {
	// given
	h := newHarness(t)
	_, two := h.sideHistory()
	h.git("checkout", "-q", "main")
	ops := h.ops()
	ops.SetReadOnly(true)
	head := h.head()

	// when
	_, err := ops.CherryPick(t.Context(), []string{two})

	// then
	require.ErrorIs(t, err, gitops.ErrReadOnly)
	assert.Equal(t, head, h.head())
}

func TestRevert_RevertsTheSelectedCommit(t *testing.T) {
	// given a base file and one commit on top of it
	h := newHarness(t)
	h.write("a.txt", "start\n")
	h.commitAll("start a")
	h.write("a.txt", "added\n")
	h.commitAll("add a")

	// when
	state, err := h.ops().Revert(t.Context(), []string{h.head()})

	// then the patch of that one commit is undone
	require.NoError(t, err)
	assert.Equal(t, gitops.StateIdle, state.Kind)
	assert.Equal(t, "Revert \"add a\"\nadd a\nstart a\nbase", h.subjects(), "a revert records a new commit on top")
	assert.Equal(t, "start\n", h.read("a.txt"))
	assert.Empty(t, h.status())
}

func TestRevert_MultiRevertAppliesNewestFirst(t *testing.T) {
	// given two commits that rewrite the same line of a tracked file
	h := newHarness(t)
	h.write("a.txt", "start\n")
	h.commitAll("start a")
	h.write("a.txt", "one\n")
	h.commitAll("one")
	oldest := h.head()
	h.write("a.txt", "two\n")
	h.commitAll("two")
	newest := h.head()

	// when the selection arrives oldest first
	state, err := h.ops().Revert(t.Context(), []string{oldest, newest})

	// then both reverse patches applied newest first, which is the only order that does not conflict
	require.NoError(t, err)
	assert.Equal(t, gitops.StateIdle, state.Kind)
	assert.Equal(t, "Revert \"one\"\nRevert \"two\"\ntwo\none\nstart a\nbase", h.subjects())
	assert.Equal(t, "start\n", h.read("a.txt"))
	assert.Empty(t, h.status())
}

func TestRevert_ConflictLandsInProgress(t *testing.T) {
	// given a commit whose line a later commit rewrote
	h := newHarness(t)
	h.write("a.txt", "start\n")
	h.commitAll("start a")
	h.write("a.txt", "one\n")
	h.commitAll("one")
	one := h.head()
	h.write("a.txt", "two\n")
	h.commitAll("two")
	h.write("a.txt", "three\n")
	h.commitAll("three")

	// when the older commit is reverted alone
	state, err := h.ops().Revert(t.Context(), []string{one})

	// then git stopped on the conflict and the menu owns the finish
	require.NoError(t, err)
	assert.Equal(t, gitops.StateRevert, state.Kind)
	assert.Equal(t, "one", state.Step)
	assert.Equal(t, "UU a.txt", h.status())
}
