// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/ui"
)

// TestRecorded_WorktreesAddSwitchAndRemove is the worktrees view's recorded E2E: the session adds a worktree at a typed
// path, switches to it with Enter, comes back to the view from the new worktree, and removes it with d.
func TestRecorded_WorktreesAddSwitchAndRemove(t *testing.T) {
	// given a session in a repository that has no worktree beside it yet, and a path for the one it will add
	repo := buildRecordedRepo(t)
	t.Chdir(repo)
	e := newRecordedApp(t)
	added := filepath.Join(t.TempDir(), "added")
	e.awaitView(string(commitCmd))

	// when `:worktrees` lists the one worktree of the repository and `a` creates a second one
	e.Command(worktreesShortCmd)
	e.awaitView(string(worktreesCmd))
	e.awaitRows(2)
	e.Run(runeEvent(ui.KeyA))
	e.awaitDialog()
	e.Run(append(typedKeys(added), keyEvent(tcell.KeyEnter), keyEvent(tcell.KeyTab), keyEvent(tcell.KeyEnter))...)
	// the branch question is answered with an empty field, so git names the branch after the path. The wait reads the
	// question off the screen: the path dialog is still front while the branch one is pushed, so waiting for "a dialog"
	// would race this step and send the answer to the form being torn down.
	e.awaitScreen("branch (empty names one after the path)")
	e.Run(keyEvent(tcell.KeyTab), keyEvent(tcell.KeyTab), keyEvent(tcell.KeyEnter))

	// then the new worktree exists and the view lists it
	e.await("the added worktree", func() bool {
		_, ok := tryGit(e.t, added, "rev-parse", "--show-toplevel")

		return ok
	})
	e.awaitRows(3)
	awaitSelectedWorktree(e, added)

	// when enter switches the session to that row
	e.Run(keyEvent(tcell.KeyEnter))

	// then the home view titles itself with the new worktree, which stands on the branch git named after the path
	e.awaitView(string(commitCmd))
	title := topValue(t, e, func(c model.Component) string {
		viewer, ok := c.(TableViewer)
		if !ok {
			return ""
		}

		return viewer.GetTable().GetTitle()
	})
	assert.Contains(t, title, "git/commits(")
	assert.Contains(t, title, filepath.Base(added))
	assert.Equal(t, "added", branchOf(e.t, added))

	// when the same view, opened from the new worktree, switches the session back to the repository it came from
	e.Command(worktreesShortCmd)
	e.awaitView(string(worktreesCmd))
	e.awaitRows(3)
	awaitSelectedWorktree(e, repo)
	e.Run(keyEvent(tcell.KeyEnter))
	e.awaitView(string(commitCmd))
	assert.Equal(e.t, repo, strings.TrimSpace(runGit(e.t, repo, "rev-parse", "--show-toplevel")))

	// when d removes the added worktree and the confirm is accepted. The row must be the other one: removing the
	// worktree the session stands in is refused (that is the refuse-current step of this feature), so the session
	// provably has to stand in the repository the worktree was added to
	e.Command(worktreesShortCmd)
	e.awaitView(string(worktreesCmd))
	e.awaitRows(3)
	awaitSelectedWorktree(e, added)
	e.Run(runeEvent(ui.KeyShiftD))
	e.awaitDialog()
	e.Run(keyEvent(tcell.KeyTab), keyEvent(tcell.KeyEnter))

	// then the directory is gone and so is its row
	e.await("the worktree removal", func() bool {
		_, ok := tryGit(e.t, added, "rev-parse", "--show-toplevel")

		return !ok
	})
	e.awaitRows(2)
	paths := topValue(t, e, worktreePathsOf)
	assert.NotContains(t, paths, added)
	require.NotEmpty(t, paths)
}

// awaitSelectedWorktree moves the cursor of the view on top until the selected row's identity is the worktree at path.
func awaitSelectedWorktree(e *recordedApp, path string) {
	e.t.Helper()
	e.await("the row holding "+path, func() bool {
		if strings.Contains(e.selection().Item, path) {
			return true
		}
		e.Run(keyEvent(tcell.KeyDown))

		return strings.Contains(e.selection().Item, path)
	})
}

// worktreePathsOf reads the PATH cells of the worktrees view on top, which is where a row that should be gone is read.
func worktreePathsOf(c model.Component) []string {
	viewer, ok := c.(TableViewer)
	if !ok {
		return nil
	}
	table := viewer.GetTable()
	paths := make([]string, 0, table.GetRowCount())
	for row := 1; row < table.GetRowCount(); row++ {
		paths = append(paths, strings.TrimSpace(table.GetCell(row, 0).Text))
	}

	return paths
}
