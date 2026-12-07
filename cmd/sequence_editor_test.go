// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSequenceEditorCommand_NeedsTheTodoPath(t *testing.T) {
	// given
	cmd := sequenceEditorCmd()

	// when
	err := cmd.Args(cmd, nil)

	// then
	require.Error(t, err)
}

func TestSequenceEditorCommand_TakesExactlyOnePath(t *testing.T) {
	// given
	cmd := sequenceEditorCmd()
	todo := filepath.Join(t.TempDir(), "git-rebase-todo")
	require.NoError(t, os.WriteFile(todo, []byte("pick aaa1111 one\n"), 0o600))

	// when
	err := cmd.Args(cmd, []string{todo})

	// then
	require.NoError(t, err)
	assert.True(t, cmd.Hidden, "the subcommand is git's own entry point, not a user command")
	assert.Equal(t, "sequence-editor <todo-file>", cmd.Use)
}
