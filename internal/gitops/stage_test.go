// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/git"
	"github.com/bmcszk/g1t/internal/gitops"
)

func TestStage_StagesModifiedPath(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("README.md", "changed\n")
	ops := h.ops()

	// when
	record, err := ops.Stage(t.Context(), "README.md")

	// then
	require.NoError(t, err)
	assert.Equal(t, "M  README.md", h.status())
	assert.Equal(t, gitops.OpStage, record.Kind)
	assert.True(t, record.Undoable)
	assert.Equal(t, h.head(), record.Before.Head)
	assert.Equal(t, record.Before, record.After, "staging must not move HEAD")
	require.Len(t, ops.Journal(), 1)
}

func TestStage_UndoLeavesPathUnstaged(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("README.md", "changed\n")
	ops := h.ops()
	record, err := ops.Stage(t.Context(), "README.md")
	require.NoError(t, err)

	// when
	err = record.Inverse(t.Context())

	// then
	require.NoError(t, err)
	assert.Equal(t, " M README.md", h.status())
}

func TestUnstage_ReturnsPathToUnstaged(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("README.md", "changed\n")
	h.git("add", "README.md")
	ops := h.ops()

	// when
	record, err := ops.Unstage(t.Context(), "README.md")

	// then
	require.NoError(t, err)
	assert.Equal(t, " M README.md", h.status())
	assert.Equal(t, gitops.OpUnstage, record.Kind)
	assert.True(t, record.Undoable)
}

func TestUnstage_OnUnbornBranchDropsIndexEntry(t *testing.T) {
	// given
	empty := repo{t: t, dir: t.TempDir()}
	empty.git("init", "-q")
	empty.git("symbolic-ref", "HEAD", "refs/heads/main")
	empty.write("fresh.txt", "fresh\n")
	empty.git("add", "fresh.txt")
	ops := gitops.New(git.Repo{Path: empty.dir}, gitops.Deps{})

	// when
	record, err := ops.Unstage(t.Context(), "fresh.txt")

	// then
	require.NoError(t, err)
	assert.Equal(t, "?? fresh.txt", empty.status())
	assert.True(t, empty.exists("fresh.txt"))
	assert.Equal(t, gitops.OpUnstage, record.Kind)
}

func TestDiscardUnstaged_RestoresTrackedContent(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("README.md", "scribbled\n")
	ops := h.ops()
	h.confirm = true

	// when
	record, err := ops.DiscardUnstaged(t.Context(), "README.md")

	// then
	require.NoError(t, err)
	assert.Equal(t, "base\n", h.read("README.md"))
	assert.Empty(t, h.status())
	assert.Equal(t, gitops.OpDiscardUnstaged, record.Kind)
	assert.False(t, record.Undoable)
	assert.Nil(t, record.Inverse)
	require.Len(t, h.prompts, 1)
	assert.Contains(t, h.prompts[0].body, "README.md")
}

func TestDiscardUnstaged_DeclinedLeavesWorktree(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("README.md", "scribbled\n")
	ops := h.ops()
	h.confirm = false

	// when
	_, err := ops.DiscardUnstaged(t.Context(), "README.md")

	// then
	require.ErrorIs(t, err, gitops.ErrDeclined)
	assert.Equal(t, "scribbled\n", h.read("README.md"))
	assert.Equal(t, " M README.md", h.status())
	assert.Empty(t, ops.Journal())
}

func TestDiscardUnstaged_RefusesMidMerge(t *testing.T) {
	// given
	h := newHarness(t)
	h.conflict()
	ops := h.ops()
	h.confirm = true

	// when
	_, err := ops.DiscardUnstaged(t.Context(), "README.md")

	// then
	require.ErrorIs(t, err, gitops.ErrOpInProgress)
	assert.Equal(t, "<<<<<<< HEAD\nmain\n=======\nside\n>>>>>>> side\n", h.read("README.md"))
	assert.Empty(t, h.prompts)
}

func TestDiscardUntracked_RemovesPathAfterAck(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("notes.txt", "scribbled\n")
	ops := h.ops()
	h.ack = true

	// when
	record, err := ops.DiscardUntracked(t.Context(), "notes.txt")

	// then
	require.NoError(t, err)
	assert.False(t, h.exists("notes.txt"))
	assert.Empty(t, h.status())
	assert.Equal(t, gitops.OpDiscardUntracked, record.Kind)
	assert.False(t, record.Undoable)
	require.Len(t, h.prompts, 1)
	assert.Equal(t, "notes.txt", h.prompts[0].phrase)
}

func TestDiscardUntracked_DeclinedLeavesPath(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("notes.txt", "scribbled\n")
	ops := h.ops()
	h.ack = false

	// when
	_, err := ops.DiscardUntracked(t.Context(), "notes.txt")

	// then
	require.ErrorIs(t, err, gitops.ErrDeclined)
	assert.True(t, h.exists("notes.txt"))
	assert.Empty(t, ops.Journal())
}

func TestStage_RejectsEmptyPathList(t *testing.T) {
	// given
	h := newHarness(t)
	ops := h.ops()

	// when
	_, err := ops.Stage(t.Context())

	// then
	require.ErrorIs(t, err, gitops.ErrNoPaths)
}

func TestUnstage_RejectsGitBelowTheRestoreFloor(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("README.md", "changed\n")
	h.git("add", "README.md")
	ops := h.ops()
	fakeGit(t, "2.17.1")

	// when
	_, err := ops.Unstage(t.Context(), "README.md")

	// then
	require.ErrorIs(t, err, gitops.ErrGitTooOld)
	assert.Contains(t, err.Error(), "2.23")
	assert.Equal(t, "M  README.md", h.status())
}

func TestDiscardUnstaged_RefusesMidCherryPick(t *testing.T) {
	// given
	h := newHarness(t)
	h.git("checkout", "-q", "-b", "side")
	h.write("README.md", "side\n")
	h.commitAll("side")
	h.git("checkout", "-q", "main")
	h.write("README.md", "main\n")
	h.commitAll("main")
	require.Error(t, h.cherryPick("side"))
	ops := h.ops()
	h.confirm = true

	// when
	_, err := ops.DiscardUnstaged(t.Context(), "README.md")

	// then
	require.ErrorIs(t, err, gitops.ErrOpInProgress)
	assert.Contains(t, h.read("README.md"), "<<<<<<<")
}
