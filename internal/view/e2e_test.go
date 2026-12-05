// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"

	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/ui"
)

const (
	recordedCommitMessage = "e2e: record the core views"

	thirdContent   = "third\n"
	stashedContent = "stashed\n"
)

// TestRecordedScript_CoreViews replays one recorded keystroke session through the real application: each step types its
// keys into the running app, then asserts the repository through git plumbing and the drawn screen through the
// simulation screen.
func TestRecordedScript_CoreViews(t *testing.T) {
	// given a disposable repository, a fixed-message editor behind the Editor seam, and a booted application
	dir := buildRecordedRepo(t)
	t.Chdir(dir)
	t.Setenv("GIT_EDITOR", fixedMessageEditor(t, recordedCommitMessage))
	e := newRecordedApp(t)

	// when the session runs the recorded script
	replayHistory(e, dir)
	replaySearch(e, dir)
	replayBranch(e, dir)
	replayStash(e, dir)
	stageAndCommit(e, dir)
}

// replayHistory walks the boot view: browse a commit, drill into its patch, walk back, and check the cursor came with.
func replayHistory(e *recordedApp, dir string) {
	e.t.Helper()
	// given the session booted on the repository history
	e.awaitView(string(commitCmd))
	e.awaitRows(4)
	e.expectScreen("GRAPH", "COMMIT", "SUBJECT", "third commit")

	// when the down arrow browses one commit
	e.Run(keyEvent(tcell.KeyDown))

	// then the cursor sits on the parent commit, by its full SHA
	e.await("the cursor to move", func() bool { return e.selection().Row == 2 })
	assert.Equal(e.t, revParse(e.t, dir, "HEAD~1"), e.selection().Item)
	e.expectScreen("second commit")

	// when enter drills into the selected commit
	e.Run(keyEvent(tcell.KeyEnter))

	// then the diff view paints that commit's patch
	e.awaitView(string(diffCmd))
	e.await("the commit patch", func() bool { return strings.Contains(e.screenText(), "b.txt") })
	assert.Equal(e.t, revParse(e.t, dir, "HEAD~1"), topValue(e.t, e, func(c model.Component) string { return c.(*Diff).rev }))

	// when escape walks back
	e.Run(keyEvent(tcell.KeyEscape))

	// then the history view returns with its cursor where it was
	e.awaitView(string(commitCmd))
	e.await("the restored cursor", func() bool { return e.selection().Row == 2 })
	assert.Equal(e.t, revParse(e.t, dir, "HEAD~1"), e.selection().Item)
}

// replaySearch filters the history list with `/` and keeps the filtered page while n is pressed on it.
func replaySearch(e *recordedApp, dir string) {
	e.t.Helper()
	// given the whole history page
	e.awaitRows(4)

	// when `/` searches the list for one commit
	e.Run(append(typedKeys("/second"), keyEvent(tcell.KeyEnter))...)

	// then only the matching commit is left
	e.awaitScreen("second commit")
	e.awaitRows(2)

	// when n is pressed on the filtered list
	e.Run(runeEvent(ui.KeyN))

	// then the filter and the cursor survive it: a git table binds no n at all (Next/Prev Match belong to the text
	// views, and the k8s-era Copy Namespace binding never reaches a git address), so the page must not move
	e.await("the filtered page to settle", func() bool { return e.rows() == 2 })
	assert.Equal(e.t, revParse(e.t, dir, "HEAD~1"), e.selection().Item)

	// when escape clears the filter
	e.Run(keyEvent(tcell.KeyEscape))

	// then the whole page is back
	e.awaitRows(4)
}

// replayBranch creates a branch from the branches view, finds it with `/`, and checks it out with space.
func replayBranch(e *recordedApp, dir string) {
	e.t.Helper()
	// given the branches view, opened through the command port
	e.Command(branchesShortCmd)
	e.awaitView(string(branchesCmd))

	// when n names a new branch and the dialog is accepted
	e.Run(runeEvent(ui.KeyN))
	e.awaitDialog()
	e.Run(append(typedKeys("feature/e2e"), keyEvent(tcell.KeyEnter), keyEvent(tcell.KeyTab), keyEvent(tcell.KeyEnter))...)

	// then the branch points at the commit the session stands on
	e.await("the branch to exist", func() bool {
		sha, ok := tryGit(e.t, dir, "rev-parse", "--verify", "refs/heads/feature/e2e")

		return ok && sha == revParse(e.t, dir, "HEAD")
	})

	// when `/` finds the new branch in the list and space checks it out
	e.Run(append(typedKeys("/feature/e2e"), keyEvent(tcell.KeyEnter))...)
	e.awaitScreen("feature/e2e")
	e.awaitRows(2)
	before := branchOf(e.t, dir)
	e.Run(runeEvent(ui.KeySpace))

	// then the worktree moved off that branch onto the new one: a wait whose condition already held before the
	// keystroke would pass without the checkout
	e.await("the checkout", func() bool {
		now := branchOf(e.t, dir)

		return now != before && now == "feature/e2e"
	})
}

// replayStash pushes a worktree change from the status view and applies it back from the stashes view.
func replayStash(e *recordedApp, dir string) {
	e.t.Helper()
	// given a changed worktree and the status view
	writeFile(e.t, dir, "a.txt", stashedContent)
	e.Command(statusShortCmd)
	e.awaitView(string(statusCmd))
	e.awaitRows(2)
	e.expectScreen("SECTION", "CODE", "PATH", "unstaged", "a.txt")

	// when s stashes the change
	e.Run(runeEvent(ui.KeyS))

	// then the entry exists and the file went back to its committed content. The wait reads the worktree file and the
	// stash list, never `git status`: a status probe refreshes the index and would race the write op for its lock. The
	// reloaded status view is the second fence, painting an empty page only once the stash run returned.
	e.await("the stash push", func() bool {
		return len(stashEntries(e.t, dir)) == 1 && readFile(e.t, dir, "a.txt") == thirdContent
	})
	e.awaitRows(1)
	assert.Empty(e.t, porcelain(e.t, dir))

	// when `:stashes` applies that entry and the confirm is accepted
	e.Command(stashesShortCmd)
	e.awaitView(string(stashesCmd))
	e.awaitRows(2)
	e.Run(runeEvent(ui.KeySpace))
	e.awaitDialog()
	e.Run(keyEvent(tcell.KeyTab), keyEvent(tcell.KeyEnter))

	// then the change is back in the worktree and the entry stayed in the list
	e.await("the stash apply", func() bool { return readFile(e.t, dir, "a.txt") == stashedContent })
	assert.Len(e.t, stashEntries(e.t, dir), 1)
	assert.Contains(e.t, porcelain(e.t, dir), "a.txt")
}

// stageAndCommit stages the change with space and commits it through the editor seam with c.
func stageAndCommit(e *recordedApp, dir string) {
	e.t.Helper()
	// given the status view showing the change
	e.Command(statusShortCmd)
	e.awaitView(string(statusCmd))
	e.awaitRows(2)
	committed := revParse(e.t, dir, "HEAD")

	// when space stages the path
	e.Run(runeEvent(ui.KeySpace))

	// then the index holds the path while the committed tree still does not
	e.await("the stage", func() bool { return stagedPaths(e.t, dir) == "a.txt" })
	assert.NotEqual(e.t, revParse(e.t, dir, "HEAD^{tree}"), writeTree(e.t, dir))

	// when c commits through the editor seam
	e.Run(runeEvent(ui.KeyC))

	// then the editor's fixed message is the new subject and the index matches the new commit
	e.await("the commit", func() bool { return revParse(e.t, dir, "HEAD") != committed })
	assert.Equal(e.t, recordedCommitMessage, subject(e.t, dir))
	assert.Empty(e.t, porcelain(e.t, dir))
	assert.Equal(e.t, revParse(e.t, dir, "HEAD^{tree}"), writeTree(e.t, dir))
}

// TestRecordedScript_HelpFromAView is the second recording on the same harness: it proves the boot, the key injection,
// and the assertions are reusable for a flow outside the four core views.
func TestRecordedScript_HelpFromAView(t *testing.T) {
	// given a booted session on the repository history
	dir := buildRecordedRepo(t)
	t.Chdir(dir)
	e := newRecordedApp(t)
	e.awaitView(string(commitCmd))
	e.awaitRows(4)

	// when ? opens the help view
	e.Run(runeEvent(ui.KeyHelp))

	// then the help view lists this view's bindings and the global keys
	e.awaitView("help")
	e.expectScreen("RESOURCE", "GENERAL", "View Commit", "Stop Loading")

	// when escape walks back
	e.Run(keyEvent(tcell.KeyEscape))

	// then the history view is on top again, still holding its page
	e.awaitView(string(commitCmd))
	e.awaitRows(4)
}
