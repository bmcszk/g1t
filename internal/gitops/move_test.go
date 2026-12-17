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

func TestMoveUnpushedToBranch_StackedKeepsCurrentCheckedOutAndMovesTheRange(t *testing.T) {
	// given a feature branch tracking origin/feature with two unpushed commits and a dirty worktree
	h, featureTip := unpushedFeature(t)
	oldHead := h.head()

	// when the unpushed commits move to a branch stacked on the current branch
	record, err := h.ops().MoveUnpushedToBranch(t.Context(), "moved", gitops.MoveBaseStacked)

	// then the new branch carries the unpushed commits, the current branch reset to its upstream, and the worktree kept
	require.NoError(t, err)
	assert.Equal(t, gitops.OpMoveUnpushed, record.Kind)
	assert.Equal(t, "feature", h.currentBranch())
	assert.Equal(t, featureTip, h.head())
	assert.Equal(t, oldHead, strings.TrimSpace(h.git("rev-parse", "moved")))
	assert.Equal(t, []string{"two commit", "one commit", "feature commit", "base"}, logSubjects(h, "moved"))
	assert.Equal(t, []string{"feature commit", "base"}, logSubjects(h, "feature"))
	assert.Equal(t, "worktree edit\n", h.read("README.md"))
	assert.Equal(t, "one\n", h.read("one.txt"))
	assert.Equal(t, "two\n", h.read("two.txt"))
	assert.Equal(t, featureTip, h.remoteHead("feature"))
}

func TestMoveUnpushedToBranch_MainBaseReplaysTheRangeOntoMain(t *testing.T) {
	// given a feature branch tracking origin/feature with two unpushed commits and a dirty worktree
	h, featureTip := unpushedFeature(t)
	mainTip := strings.TrimSpace(h.git("rev-parse", "main"))

	// when the unpushed commits move to a branch based on main
	record, err := h.ops().MoveUnpushedToBranch(t.Context(), "moved", gitops.MoveBaseMain)

	// then the new branch holds the two commits on main without the pushed feature commit, and the current branch reset
	require.NoError(t, err)
	assert.Equal(t, gitops.OpMoveUnpushed, record.Kind)
	assert.Equal(t, "feature", h.currentBranch())
	assert.Equal(t, featureTip, h.head())
	assert.Equal(t, []string{"two commit", "one commit", "base"}, logSubjects(h, "moved"))
	assert.Equal(t, []string{"feature commit", "base"}, logSubjects(h, "feature"))
	assert.Equal(t, "worktree edit\n", h.read("README.md"))
	assert.Equal(t, "one\n", h.read("one.txt"))
	assert.Equal(t, "two\n", h.read("two.txt"))
	assert.Equal(t, featureTip, h.remoteHead("feature"))
	assert.Equal(t, mainTip, h.remoteHead("main"))
}

func TestMoveUnpushedToBranch_NothingUnpushedIsRefused(t *testing.T) {
	// given a branch with every commit published
	h := newHarness(t)
	h.git("checkout", "-q", "-b", "feature")
	h.write("feature.txt", "feature\n")
	h.commitAll("feature commit")
	h.git("push", "-q", "-u", "origin", "feature")
	before := h.head()
	ops := h.ops()

	// when the unpushed range is empty
	_, err := ops.MoveUnpushedToBranch(t.Context(), "moved", gitops.MoveBaseStacked)

	// then the op refuses without moving anything or recording a step
	require.ErrorIs(t, err, gitops.ErrNothingUnpushed)
	assert.Equal(t, "feature", h.currentBranch())
	assert.Equal(t, before, h.head())
	assert.NotContains(t, h.branches(), "moved")
	assert.Empty(t, ops.Journal())
}

// unpushedFeature lays out a feature branch tracking origin/feature with two unpushed commits on top and a dirty
// worktree file, returning the harness and the pushed feature tip.
func unpushedFeature(t *testing.T) (h *harness, featureTip string) {
	t.Helper()
	h = newHarness(t)
	h.git("checkout", "-q", "-b", "feature")
	h.write("feature.txt", "feature\n")
	h.commitAll("feature commit")
	h.git("push", "-q", "-u", "origin", "feature")
	featureTip = h.head()
	h.write("one.txt", "one\n")
	h.commitAll("one commit")
	h.write("two.txt", "two\n")
	h.commitAll("two commit")
	h.write("README.md", "worktree edit\n")

	return h, featureTip
}

func logSubjects(h *harness, rev string) []string {
	h.t.Helper()

	return strings.Split(strings.TrimSpace(h.git("log", "--format=%s", rev)), "\n")
}
