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

	"github.com/bmcszk/g1t/internal/git"
	"github.com/bmcszk/g1t/internal/gitops"
)

func TestCommit_RecordsMessageInHistory(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("README.md", "changed\n")
	h.git("add", "README.md")
	ops := h.ops()

	// when
	record, err := ops.Commit(t.Context(), "change readme")

	// then
	require.NoError(t, err)
	assert.Equal(t, "change readme", h.subject())
	assert.Equal(t, gitops.OpCommit, record.Kind)
	assert.True(t, record.Undoable)
	assert.Equal(t, record.After.Head, h.head())
	assert.NotEqual(t, record.Before.Head, record.After.Head)
	assert.Equal(t, record.After.Tree, h.tree())
	assert.Empty(t, h.status())
}

func TestCommit_UndoRestoresStagedChanges(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("README.md", "changed\n")
	h.git("add", "README.md")
	ops := h.ops()
	base := h.head()
	record, err := ops.Commit(t.Context(), "change readme")
	require.NoError(t, err)

	// when
	err = record.Inverse(t.Context())

	// then
	require.NoError(t, err)
	assert.Equal(t, base, h.head())
	assert.Equal(t, "M  README.md", h.status(), "undo keeps the work staged")
}

func TestCommit_UsesEditorWhenMessageIsEmpty(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("README.md", "changed\n")
	h.git("add", "README.md")
	edited := ""
	h.editor = func(path string) error {
		edited = path

		return os.WriteFile(path, []byte("edited subject\n\nbody line\n"), 0o600)
	}
	ops := h.ops()

	// when
	_, err := ops.Commit(t.Context(), "")

	// then
	require.NoError(t, err)
	assert.True(t, strings.HasSuffix(edited, "COMMIT_EDITMSG"), "editor path %q", edited)
	assert.Equal(t, "edited subject", h.subject())
	assert.Contains(t, h.git("log", "-1", "--format=%B"), "body line")
}

func TestCommit_EmptyEditorMessageIsRefused(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("README.md", "changed\n")
	h.git("add", "README.md")
	h.editor = func(path string) error {
		return os.WriteFile(path, []byte("\n# only a comment\n"), 0o600)
	}
	ops := h.ops()

	// when
	_, err := ops.Commit(t.Context(), "")

	// then
	require.ErrorIs(t, err, gitops.ErrEmptyMessage)
	assert.Equal(t, "base", h.subject())
	assert.Empty(t, ops.Journal())
}

func TestCommit_WithoutMessageOrEditorIsRefused(t *testing.T) {
	// given
	h := newHarness(t)
	h.write("README.md", "changed\n")
	h.git("add", "README.md")
	ops := gitops.New(git.Repo{Path: h.dir}, gitops.Deps{})

	// when
	_, err := ops.Commit(t.Context(), "")

	// then
	require.ErrorIs(t, err, gitops.ErrNoEditor)
	assert.Equal(t, "base", h.subject())
}

func TestAmend_RewritesTheMessage(t *testing.T) {
	// given
	h := newHarness(t)
	ops := h.ops()
	before := h.head()

	// when
	record, err := ops.Amend(t.Context(), "base, reworded")

	// then
	require.NoError(t, err)
	assert.Equal(t, "base, reworded", h.subject())
	assert.Equal(t, "1", strings.TrimSpace(h.git("rev-list", "--count", "HEAD")))
	assert.Equal(t, gitops.OpAmend, record.Kind)
	assert.Equal(t, before, record.Before.Head)
	assert.NotEqual(t, before, record.After.Head)
	assert.True(t, record.Undoable)
}

func TestAmend_PrefillsEditorWithCurrentMessage(t *testing.T) {
	// given
	h := newHarness(t)
	template := ""
	h.editor = func(path string) error {
		raw, err := os.ReadFile(filepath.Clean(path))
		require.NoError(t, err)
		template = string(raw)

		return os.WriteFile(path, []byte("reworded in editor\n"), 0o600)
	}
	ops := h.ops()

	// when
	_, err := ops.Amend(t.Context(), "")

	// then
	require.NoError(t, err)
	assert.Contains(t, template, "base")
	assert.Equal(t, "reworded in editor", h.subject())
}

func TestAmend_UndoRestoresTheOldCommit(t *testing.T) {
	// given
	h := newHarness(t)
	ops := h.ops()
	before := h.head()
	record, err := ops.Amend(t.Context(), "base, reworded")
	require.NoError(t, err)

	// when
	err = record.Inverse(t.Context())

	// then
	require.NoError(t, err)
	assert.Equal(t, before, h.head())
	assert.Equal(t, "base", h.subject())
}
