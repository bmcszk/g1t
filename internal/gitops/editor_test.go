// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/gitops"
)

func env(pairs map[string]string) func(string) string {
	return func(key string) string {
		return pairs[key]
	}
}

func TestResolveEditorCommand_FollowsGitPrecedence(t *testing.T) {
	cases := []struct {
		name       string
		gitEditor  string
		coreEditor string
		visual     string
		editor     string
		want       string
	}{
		{name: "GIT_EDITOR wins", gitEditor: "git-ed", coreEditor: "core-ed", visual: "vis", editor: "ed", want: "git-ed"},
		{name: "core.editor beats VISUAL", coreEditor: "core-ed", visual: "vis", editor: "ed", want: "core-ed"},
		{name: "VISUAL beats EDITOR", visual: "vis", editor: "ed", want: "vis"},
		{name: "EDITOR last", editor: "ed", want: "ed"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// when
			got, err := gitops.ResolveEditorCommand(env(map[string]string{
				"GIT_EDITOR": tc.gitEditor,
				"VISUAL":     tc.visual,
				"EDITOR":     tc.editor,
			}), tc.coreEditor)

			// then
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestResolveEditorCommand_WithoutCandidatesIsRefused(t *testing.T) {
	// when
	_, err := gitops.ResolveEditorCommand(env(nil), "")

	// then
	require.ErrorIs(t, err, gitops.ErrNoEditor)
}

func TestNewEditor_RunsTheCommandWithTheFile(t *testing.T) {
	// given
	dir := t.TempDir()
	script := filepath.Join(dir, "editor.sh")
	content := "#!/bin/sh\nprintf 'written by the editor\\n' > \"$1\"\n"
	require.NoError(t, os.WriteFile(script, []byte(content), 0o600))
	require.NoError(t, os.Chmod(script, 0o700))
	target := filepath.Join(dir, "COMMIT_EDITMSG")

	// when
	editor, err := gitops.NewEditor(script)
	require.NoError(t, err)
	err = editor(target)

	// then
	require.NoError(t, err)
	raw, readErr := os.ReadFile(target)
	require.NoError(t, readErr)
	assert.Equal(t, "written by the editor\n", string(raw))
}

func TestNewEditor_RefusesAnUnknownCommand(t *testing.T) {
	// when
	_, err := gitops.NewEditor("no-such-editor-binary --wait")

	// then
	require.Error(t, err)
}

func TestDefaultEditor_UsesCoreEditor(t *testing.T) {
	// given
	h := newHarness(t)
	script := filepath.Join(t.TempDir(), "core-editor.sh")
	content := "#!/bin/sh\nprintf 'typed in core editor\\n' > \"$1\"\n"
	require.NoError(t, os.WriteFile(script, []byte(content), 0o600))
	require.NoError(t, os.Chmod(script, 0o700))
	h.git("config", "core.editor", script)
	t.Setenv("GIT_EDITOR", "")
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")
	ops := h.ops()
	target := filepath.Join(t.TempDir(), "COMMIT_EDITMSG")

	// when
	editor, err := ops.DefaultEditor(t.Context())
	require.NoError(t, err)
	err = editor(target)

	// then
	require.NoError(t, err)
	raw, readErr := os.ReadFile(target)
	require.NoError(t, readErr)
	assert.Equal(t, "typed in core editor\n", string(raw))
}

func TestDefaultEditor_WithoutAnyCandidateIsRefused(t *testing.T) {
	// given
	h := newHarness(t)
	t.Setenv("GIT_EDITOR", "")
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")
	ops := h.ops()

	// when
	_, err := ops.DefaultEditor(t.Context())

	// then
	require.ErrorIs(t, err, gitops.ErrNoEditor)
}
