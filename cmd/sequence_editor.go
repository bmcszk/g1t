// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package cmd

import (
	"github.com/gdamore/tcell/v2"
	"github.com/spf13/cobra"

	"github.com/bmcszk/g1t/internal/sequence"
)

// sequenceEditorArgs is the todo path git appends to GIT_SEQUENCE_EDITOR.
const sequenceEditorArgs = 1

// sequenceEditorCmd is g1t re-entering itself as git's sequence editor: git runs it with the todo path appended, and
// the main app suspends while it owns the terminal. The edited list lands back in git's own file, which is where git
// reads it from once the program exits.
func sequenceEditorCmd() *cobra.Command {
	return &cobra.Command{
		Use:    "sequence-editor <todo-file>",
		Short:  "Edit git's rebase todo list (run by git as GIT_SEQUENCE_EDITOR)",
		Hidden: true,
		Args:   cobra.ExactArgs(sequenceEditorArgs),
		RunE:   runSequenceEditor,
	}
}

// runSequenceEditor opens the terminal and hands it straight to the editor: tview initializes the screen it is given,
// and a second initialization hangs a real terminal, so the screen is created uninitialized on purpose.
func runSequenceEditor(_ *cobra.Command, args []string) error {
	screen, err := tcell.NewScreen()
	if err != nil {
		return err
	}

	return sequence.Run(args[0], args[0], screen)
}
