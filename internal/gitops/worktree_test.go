// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/gitops"
)

func TestAddWorktree_CreatesTheDirectoryAndItsBranch(t *testing.T) {
	// given a calling worktree and a path beside it
	h := newHarness(t)
	linked := filepath.Join(t.TempDir(), "linked")
	ops := h.ops()

	// when
	record, err := ops.AddWorktree(t.Context(), linked, "topic")

	// then the worktree stands on its own branch, and the calling worktree did not move
	require.NoError(t, err)
	assert.DirExists(t, linked)
	assert.Equal(t, "topic", strings.TrimSpace(h.gitIn(linked, "symbolic-ref", "--short", "HEAD")))
	assert.Contains(t, h.git("branch", "--list", "topic"), "topic")
	assert.Equal(t, gitops.OpWorktreeAdd, record.Kind)
	assert.True(t, record.Undoable)
	assert.NotNil(t, record.Inverse)
	assert.Equal(t, record.Before, record.After, "adding a worktree leaves the calling worktree where it was")
}

func TestAddWorktree_UndoRemovesTheWorktreeAndTheBranchItMade(t *testing.T) {
	// given an added worktree, which is the only thing standing on its new branch
	h := newHarness(t)
	linked := filepath.Join(t.TempDir(), "linked")
	ops := h.ops()
	record, err := ops.AddWorktree(t.Context(), linked, "topic")
	require.NoError(t, err)
	require.NoError(t, record.Inverse(t.Context()))

	// then the directory is gone and so is the branch. git itself keeps the branch when a worktree is removed, so the
	// inverse deletes it: leaving it behind would make "undo" a lie about the branch it created
	assert.NoDirExists(t, linked)
	assert.NotContains(t, h.git("branch", "--list", "topic"), "topic")
	assert.Equal(t, "main", strings.TrimSpace(h.git("symbolic-ref", "--short", "HEAD")))
}

func TestAddWorktree_UndoNamesABranchGitNamedAfterThePath(t *testing.T) {
	// given an add with no branch, which git documents as "a new branch named after the final component of <path>"
	h := newHarness(t)
	linked := filepath.Join(t.TempDir(), "linked")
	ops := h.ops()
	record, err := ops.AddWorktree(t.Context(), linked, "")
	require.NoError(t, err)
	require.Contains(t, h.git("branch", "--list", "linked"), "linked")

	// when
	require.NoError(t, record.Inverse(t.Context()))

	// then undo took the branch git named, not one the caller guessed
	assert.NoDirExists(t, linked)
	assert.NotContains(t, h.git("branch", "--list", "linked"), "linked")
}

func TestAddWorktree_UndoRefusesOnceTheCallingWorktreeMoved(t *testing.T) {
	// given an added worktree and a new commit in the calling one
	h := newHarness(t)
	linked := filepath.Join(t.TempDir(), "linked")
	ops := h.ops()
	record, err := ops.AddWorktree(t.Context(), linked, "topic")
	require.NoError(t, err)
	h.write("later.txt", "later\n")
	h.commitAll("later work")

	// when
	err = record.Inverse(t.Context())

	// then the guard refuses and the worktree stays, which is what keeps an undo from deleting work it cannot see
	require.ErrorIs(t, err, gitops.ErrHeadMoved)
	assert.DirExists(t, linked)
}

func TestAddWorktree_RefusesABlankPath(t *testing.T) {
	// given
	h := newHarness(t)

	// when
	_, err := h.ops().AddWorktree(t.Context(), "  ", "topic")

	// then
	require.Error(t, err)
	assert.ErrorIs(t, err, gitops.ErrNoPaths)
}

func TestRemoveWorktree_RemovesACleanLinkedWorktree(t *testing.T) {
	// given a linked worktree beside the calling one
	h := newHarness(t)
	linked := h.addWorktree()
	ops := h.ops()
	h.confirm = true

	// when
	record, err := ops.RemoveWorktree(t.Context(), linked)

	// then the directory is gone, its branch survives (git's own rule), and the record says it cannot come back
	require.NoError(t, err)
	assert.NoDirExists(t, linked)
	assert.Contains(t, h.git("branch", "--list", "topic"), "topic")
	assert.Equal(t, gitops.OpWorktreeRemove, record.Kind)
	assert.False(t, record.Undoable)
	assert.Nil(t, record.Inverse)
	require.Len(t, ops.Journal(), 1)
	assert.Equal(t, gitops.OpWorktreeRemove, ops.Journal()[0].Kind)
}

func TestRemoveWorktree_RefusesTheCurrentWorktree(t *testing.T) {
	// given the worktree this session stands in
	h := newHarness(t)
	ops := h.ops()

	// when
	_, err := ops.RemoveWorktree(t.Context(), h.dir)

	// then the refusal is its own error and nothing was written
	require.ErrorIs(t, err, gitops.ErrRemoveCurrentWorktree)
	assert.DirExists(t, h.dir)
	assert.Empty(t, ops.Journal())
}

func TestRemoveWorktree_RefusesADirtyWorktreeWithGitsOwnWords(t *testing.T) {
	// given a linked worktree holding an uncommitted file, which v1 never forces past
	h := newHarness(t)
	linked := h.addWorktree()
	h.writeIn(linked, "wip.txt", "wip\n")
	ops := h.ops()
	h.confirm = true

	// when
	_, err := ops.RemoveWorktree(t.Context(), linked)

	// then git's own refusal stands and the directory is untouched
	require.Error(t, err)
	assert.Contains(t, err.Error(), "contains modified or untracked files")
	assert.DirExists(t, linked)
	assert.Empty(t, ops.Journal())
}

func TestRemoveWorktree_AsksBeforeRemoving(t *testing.T) {
	// given a declined confirm
	h := newHarness(t)
	linked := h.addWorktree()
	ops := h.ops()
	h.confirm = false

	// when
	_, err := ops.RemoveWorktree(t.Context(), linked)

	// then
	require.ErrorIs(t, err, gitops.ErrDeclined)
	assert.DirExists(t, linked)
	require.Len(t, h.prompts, 1)
	assert.Equal(t, "Remove worktree", h.prompts[0].title)
}

func TestPruneWorktrees_DropsAStaleRecord(t *testing.T) {
	// given a linked worktree whose directory was deleted behind git's back
	h := newHarness(t)
	linked := h.addWorktree()
	require.NoError(t, os.RemoveAll(linked))
	require.Contains(t, h.git("worktree", "list", "--porcelain"), linked)
	ops := h.ops()
	h.ack = true

	// when
	record, err := ops.PruneWorktrees(t.Context())

	// then the stale record is gone and the journal says the op cannot be taken back
	require.NoError(t, err)
	assert.NotContains(t, h.git("worktree", "list", "--porcelain"), linked)
	assert.Equal(t, gitops.OpWorktreePrune, record.Kind)
	assert.False(t, record.Undoable)
	assert.Nil(t, record.Inverse)
	require.Len(t, h.prompts, 1)
	assert.Equal(t, "prune", h.prompts[0].phrase)
}

func TestPruneWorktrees_DeclinesWithoutThePhrase(t *testing.T) {
	// given a stale record and the phrase not typed back
	h := newHarness(t)
	linked := h.addWorktree()
	require.NoError(t, os.RemoveAll(linked))
	ops := h.ops()
	h.ack = false

	// when
	_, err := ops.PruneWorktrees(t.Context())

	// then
	require.ErrorIs(t, err, gitops.ErrDeclined)
	assert.Contains(t, h.git("worktree", "list", "--porcelain"), linked)
	assert.Empty(t, ops.Journal())
}

func TestWorktreeOps_RefusedInReadOnlyMode(t *testing.T) {
	// given
	h := newHarness(t)
	ops := h.ops()
	ops.SetReadOnly(true)
	linked := filepath.Join(t.TempDir(), "linked")

	// when
	_, addErr := ops.AddWorktree(t.Context(), linked, "topic")
	_, removeErr := ops.RemoveWorktree(t.Context(), h.dir)
	_, pruneErr := ops.PruneWorktrees(t.Context())

	// then
	for _, err := range []error{addErr, removeErr, pruneErr} {
		assert.ErrorIs(t, err, gitops.ErrReadOnly)
	}
}

// addWorktree lays out one clean linked worktree beside the harness repository, the shape the remove and prune
// probes act on.
func (h *harness) addWorktree() string {
	h.t.Helper()
	path := filepath.Join(h.t.TempDir(), "linked")
	h.git("worktree", "add", "-q", path, "-b", "topic")

	return path
}

// writeIn writes one file inside another worktree of the same repository.
func (h *harness) writeIn(dir, name, content string) {
	h.t.Helper()
	require.NoError(h.t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600))
}
