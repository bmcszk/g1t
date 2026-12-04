// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops_test

import (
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
