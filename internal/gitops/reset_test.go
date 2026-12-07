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

func TestResetHard_MovesTheHeadAndTheWorktree(t *testing.T) {
	// given
	h := newHarness(t)
	base := h.head()
	h.write("README.md", "later\n")
	h.commitAll("later")
	ops := h.ops()
	h.ack = true

	// when
	record, err := ops.ResetHard(t.Context(), base)

	// then
	require.NoError(t, err)
	assert.Equal(t, base, h.head())
	assert.Equal(t, "base\n", h.read("README.md"))
	assert.Equal(t, gitops.OpResetHard, record.Kind)
	assert.True(t, record.Undoable)
}

func TestResetHard_DeclinedLeavesTheHeadAlone(t *testing.T) {
	// given
	h := newHarness(t)
	base := h.head()
	h.write("README.md", "later\n")
	h.commitAll("later")
	current := h.head()
	ops := h.ops()
	h.ack = false

	// when
	_, err := ops.ResetHard(t.Context(), base)

	// then
	require.ErrorIs(t, err, gitops.ErrDeclined)
	assert.Equal(t, current, h.head())
	require.Len(t, h.prompts, 1)
	assert.Equal(t, "Reset --hard", h.prompts[0].title)
	assert.Equal(t, base[:7], h.prompts[0].phrase)
}

func TestResetHard_UndoReturnsToThePreviousHead(t *testing.T) {
	// given
	h := newHarness(t)
	base := h.head()
	h.write("README.md", "later\n")
	h.commitAll("later")
	later := h.head()
	ops := h.ops()
	h.ack = true
	record, err := ops.ResetHard(t.Context(), base)
	require.NoError(t, err)

	// when
	err = record.Inverse(t.Context())

	// then
	require.NoError(t, err)
	assert.Equal(t, later, h.head())
}

func TestResetSoft_MovesTheHeadAndKeepsTheIndex(t *testing.T) {
	// given a commit on top of the base
	h := newHarness(t)
	h.write("README.md", "later\n")
	h.commitAll("later")
	laterTree := strings.TrimSpace(h.git("rev-parse", "HEAD^{tree}"))
	base := strings.TrimSpace(h.git("rev-parse", "HEAD~1"))
	ops := h.ops()
	h.confirm = true

	// when
	record, err := ops.Reset(t.Context(), base, gitops.ResetSoft)

	// then HEAD moved and the later content is still staged
	require.NoError(t, err)
	assert.Equal(t, base, h.head())
	assert.Equal(t, laterTree, strings.TrimSpace(h.git("write-tree")))
	assert.Equal(t, "M  README.md", h.status())
	assert.Equal(t, gitops.OpResetSoft, record.Kind)
	assert.False(t, record.Undoable)
}

func TestResetMixed_MovesTheHeadAndKeepsTheWorktree(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("README.md", "later\n")
	h.commitAll("later")
	base := strings.TrimSpace(h.git("rev-parse", "HEAD~1"))
	baseTree := strings.TrimSpace(h.git("rev-parse", "HEAD~1^{tree}"))
	ops := h.ops()
	h.confirm = true

	// when
	record, err := ops.Reset(t.Context(), base, gitops.ResetMixed)

	// then HEAD moved, the index is back at the base tree, and the edit is unstaged
	require.NoError(t, err)
	assert.Equal(t, base, h.head())
	assert.Equal(t, baseTree, strings.TrimSpace(h.git("write-tree")))
	assert.Equal(t, " M README.md", h.status())
	assert.Equal(t, "later\n", h.read("README.md"))
	assert.Equal(t, gitops.OpResetMixed, record.Kind)
}

func TestResetHard_DiscardsTheIndexAndTheWorktree(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("README.md", "later\n")
	h.commitAll("later")
	base := strings.TrimSpace(h.git("rev-parse", "HEAD~1"))
	baseTree := strings.TrimSpace(h.git("rev-parse", "HEAD~1^{tree}"))
	ops := h.ops()
	h.ack = true

	// when
	_, err := ops.Reset(t.Context(), base, gitops.ResetHard)

	// then HEAD, the index, and the worktree all stand at the base commit
	require.NoError(t, err)
	assert.Equal(t, base, h.head())
	assert.Equal(t, baseTree, strings.TrimSpace(h.git("write-tree")))
	assert.Empty(t, h.status())
	assert.Equal(t, "base\n", h.read("README.md"))
}

func TestResetSoft_AsksThePlainConfirm(t *testing.T) {
	// given
	h := newHarness(t)
	base := h.head()
	h.write("README.md", "later\n")
	h.commitAll("later")
	ops := h.ops()
	h.confirm = false

	// when
	_, err := ops.Reset(t.Context(), base, gitops.ResetSoft)

	// then the plain confirm named the mode, no phrase was asked, and nothing moved
	require.ErrorIs(t, err, gitops.ErrDeclined)
	require.Len(t, h.prompts, 1)
	assert.Equal(t, "Reset --soft", h.prompts[0].title)
	assert.Empty(t, h.prompts[0].phrase)
}

func TestResetHard_RefusesADirtyTree(t *testing.T) {
	// given an unstaged edit on top of the base
	h := newHarness(t)
	base := h.head()
	h.write("README.md", "scribbled\n")
	ops := h.ops()
	h.ack = true

	// when
	_, err := ops.Reset(t.Context(), base, gitops.ResetHard)

	// then nothing moved and nothing was asked
	require.ErrorIs(t, err, gitops.ErrDirtyWorktree)
	assert.Equal(t, "scribbled\n", h.read("README.md"))
	assert.Empty(t, h.prompts)
}

func TestResetUpstream_AcksEvenForASoftReset(t *testing.T) {
	// given a branch whose upstream is one commit behind
	h := newHarness(t)
	h.write("README.md", "later\n")
	h.commitAll("later")
	ops := h.ops()
	h.ack = false

	// when
	_, err := ops.Reset(t.Context(), "@{u}", gitops.ResetSoft)

	// then the upstream reset asked for the phrase typed back and the decline left HEAD alone
	require.ErrorIs(t, err, gitops.ErrDeclined)
	require.Len(t, h.prompts, 1)
	assert.Equal(t, "@{u}", h.prompts[0].phrase)
	assert.Equal(t, "later", h.subject())
}

func TestReset_RefusesAMissingRevision(t *testing.T) {
	// given
	h := newHarness(t)

	// when
	_, err := h.ops().Reset(t.Context(), "", gitops.ResetMixed)

	// then
	require.ErrorIs(t, err, gitops.ErrNoRevision)
}

func TestReset_RefusesAnUnknownMode(t *testing.T) {
	// given
	h := newHarness(t)

	// when
	_, err := h.ops().Reset(t.Context(), "HEAD", gitops.ResetMode("keep"))

	// then
	require.ErrorIs(t, err, gitops.ErrUnknownResetMode)
}
