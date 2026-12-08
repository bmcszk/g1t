// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/ui"
)

func TestApp_ZAndShiftZAreSharedAppActions(t *testing.T) {
	// given a booted application
	a := newViewApp(t)

	// when the app-level bindings are read
	undo, undoOK := a.GetActions().Get(ui.KeyZ)
	redo, redoOK := a.GetActions().Get(ui.KeyShiftZ)

	// then both are shared, so only a view's own binding on the same stroke wins
	require.True(t, undoOK, "z is bound at the app level")
	require.True(t, redoOK, "Z is bound at the app level")
	assert.Equal(t, "Undo", undo.Description)
	assert.Equal(t, "Redo", redo.Description)
	assert.True(t, undo.Opts.Shared)
	assert.True(t, redo.Opts.Shared)
}

func TestStatus_ZPutsHeadAndIndexBackBeforeTheCommit(t *testing.T) {
	// given a commit the status view recorded
	dir := buildStatusRepo(t)
	t.Chdir(dir)
	writeFile(t, dir, "README.md", "changed\n")
	runGit(t, dir, "add", "README.md")
	head, tree := revParse(t, dir, "HEAD"), revParse(t, dir, "HEAD^{tree}")
	v := launchStatus(t)
	v.deps = (&fakeAnswers{message: "readme change"}).deps()
	press(t, v, ui.KeyC)
	require.Equal(t, "readme change", subject(t, dir))
	committedTree := revParse(t, dir, "HEAD^{tree}")

	// when z takes the commit back
	pressApp(t, v.App(), ui.KeyZ)

	// then HEAD is the commit it was before, the index still carries the change, and the flash names both
	assert.Equal(t, head, revParse(t, dir, "HEAD"))
	assert.Equal(t, tree, revParse(t, dir, "HEAD^{tree}"))
	assert.Equal(t, committedTree, writeTree(t, dir))
	assert.Equal(t, "M  README.md", porcelain(t, dir))
	assert.Contains(t, flashText(t, v), "undid commit")
	assert.Contains(t, flashText(t, v), "base")
	assert.Equal(t, "staged", statusSectionOf(t, v, "README.md"), "the view re-read the worktree")
}

// redoCommitDate is the fixed pair of commit stamps the redo test pins, so that replaying a commit reproduces its SHA.
const redoCommitDate = "2026-01-02T03:04:05Z"

func TestStatus_ShiftZReplaysTheCommitItTookBack(t *testing.T) {
	// given a commit that z took back, with the commit stamps pinned: the redo replays the very same commit, and git
	// would otherwise stamp the replay with the second it ran in, so a replay crossing a wall-clock second would
	// produce a different SHA with an identical tree
	dir := buildStatusRepo(t)
	t.Setenv("GIT_AUTHOR_DATE", redoCommitDate)
	t.Setenv("GIT_COMMITTER_DATE", redoCommitDate)
	t.Chdir(dir)
	writeFile(t, dir, "README.md", "changed\n")
	runGit(t, dir, "add", "README.md")
	v := launchStatus(t)
	v.deps = (&fakeAnswers{message: "readme change"}).deps()
	press(t, v, ui.KeyC)
	committed, committedTree := revParse(t, dir, "HEAD"), revParse(t, dir, "HEAD^{tree}")
	pressApp(t, v.App(), ui.KeyZ)
	require.Equal(t, "base", subject(t, dir))

	// when Z replays it
	pressApp(t, v.App(), ui.KeyShiftZ)

	// then the commit is back with the same tree and a clean worktree
	assert.Equal(t, committed, revParse(t, dir, "HEAD"))
	assert.Equal(t, committedTree, revParse(t, dir, "HEAD^{tree}"))
	assert.Equal(t, committedTree, writeTree(t, dir))
	assert.Empty(t, porcelain(t, dir))
	assert.Contains(t, flashText(t, v), "redid commit")
	assert.Contains(t, flashText(t, v), "readme change")
}

func TestStatus_ZOnAFreshSessionSaysNothingToUndo(t *testing.T) {
	// given a session that recorded no operation
	dir := buildStatusRepo(t)
	t.Chdir(dir)
	v := launchStatus(t)
	head := revParse(t, dir, "HEAD")

	// when z runs
	pressApp(t, v.App(), ui.KeyZ)

	// then it says so and nothing moved
	assert.Equal(t, "nothing to undo", flashText(t, v))
	assert.Equal(t, head, revParse(t, dir, "HEAD"))
}

func TestStatus_ShiftZWithoutAnUndoneRecordSaysNothingToRedo(t *testing.T) {
	// given a session whose only operation was never taken back
	dir := buildStatusRepo(t)
	t.Chdir(dir)
	writeFile(t, dir, "README.md", "changed\n")
	runGit(t, dir, "add", "README.md")
	v := launchStatus(t)
	v.deps = (&fakeAnswers{message: "readme change"}).deps()
	press(t, v, ui.KeyC)

	// when Z runs
	pressApp(t, v.App(), ui.KeyShiftZ)

	// then it says so and the commit stands
	assert.Equal(t, "nothing to redo", flashText(t, v))
	assert.Equal(t, "readme change", subject(t, dir))
}

// TestStatus_CommitFlashSaysZUndoesIt pins the pointer every recorded write ends with (pinned 2026-12-07: a recorded
// write said nothing about z, so the key that takes it back was undiscoverable until after it was pressed).
func TestStatus_CommitFlashSaysZUndoesIt(t *testing.T) {
	// given a staged change and a session that will commit it
	dir := buildStatusRepo(t)
	t.Chdir(dir)
	writeFile(t, dir, "README.md", "changed\n")
	runGit(t, dir, "add", "README.md")
	v := launchStatus(t)
	v.deps = (&fakeAnswers{message: "readme change"}).deps()

	// when c records the commit
	press(t, v, ui.KeyC)

	// then the info flash names the commit and the key that takes it back
	assert.Equal(t, model.FlashInfo, v.App().Flash().Last().Level)
	assert.Equal(t, "Committed readme change — z undoes this", flashText(t, v))
}

// TestStatus_StageFlashSaysZUndoesIt covers the recorded write that leaves no message of its own and moves no HEAD: the
// pointer names the step itself, because naming the commit underneath would read as a commit nobody made.
func TestStatus_StageFlashSaysZUndoesIt(t *testing.T) {
	// given a modified path in a session standing on the base commit
	dir := buildStatusRepo(t)
	t.Chdir(dir)
	writeFile(t, dir, "README.md", "changed\n")
	v := launchStatus(t)

	// when space records the stage
	press(t, v, ui.KeySpace)

	// then the info flash names the recorded step and the key that takes it back
	assert.Equal(t, model.FlashInfo, v.App().Flash().Last().Level)
	assert.Equal(t, "stage — z undoes this", flashText(t, v))
}

// TestDiff_StageFlashKeepsItsOwnWordsAndGainsThePointer pins the suffix shape: a write that already said what it did
// keeps that message and only gains the pointer.
func TestDiff_StageFlashKeepsItsOwnWordsAndGainsThePointer(t *testing.T) {
	// given one hunk picked in a worktree diff
	v := launchStageDiff(t, false, stageChange)
	v.GetTable().Select(diffRowWith(t, v, " line19"), 0)

	// when space records the stage
	pressDiffKey(t, v, ui.KeySpace)

	// then the view's own count stands and the pointer is appended
	assert.Equal(t, model.FlashInfo, v.App().Flash().Last().Level)
	assert.Equal(t, "Staged 2 line(s) of f.txt — z undoes this", v.App().Flash().Last().Text)
}

func TestRemotes_ZAfterAPushSaysCannotUndo(t *testing.T) {
	// given a branch the session pushed
	dir, _ := buildRefsRepo(t)
	t.Chdir(dir)
	writeFile(t, dir, "README.md", "second\n")
	runGit(t, dir, "commit", "-q", "-am", "second")
	v := launchRemotes(t)
	v.deps = (&fakeAnswers{confirm: true}).deps()
	selectRemote(t, v)
	pressKey(t, v.Actions(), ui.KeyP)
	pushed := revParse(t, dir, "HEAD")
	require.Equal(t, pushed, remoteHeadOfMain(t, dir))
	require.NotContains(t, flashText(t, v), "z undoes this", "a push cannot be undone, so no flash may promise it")

	// when z tries to take the push back
	pressApp(t, v.App(), ui.KeyZ)

	// then the flash is an error naming the blocker and the steps it walls off (pinned 2026-12-07: it read as a
	// warning with only "(already published / ref deleted)", which made a working wall look like broken undo)
	assert.Equal(t, model.FlashErr, v.App().Flash().Last().Level)
	assert.Equal(t, "cannot undo: push is not undoable; 0 earlier steps are blocked", flashText(t, v))
	assert.Equal(t, pushed, revParse(t, dir, "HEAD"))
	assert.Equal(t, pushed, remoteHeadOfMain(t, dir))
}

func TestStashes_ZAfterADropSaysCannotUndo(t *testing.T) {
	// given a stash entry the session dropped
	dir := buildStashRepo(t)
	t.Chdir(dir)
	v := launchStashes(t)
	v.deps = (&fakeAnswers{confirm: true}).deps()
	pressKey(t, v.Actions(), ui.KeyShiftD)
	require.Equal(t, 0, stashCount(t, dir))

	// when z tries to take the drop back
	pressApp(t, v.App(), ui.KeyZ)

	// then the flash names the operation whose ref is gone and the entry stays gone
	assert.Equal(t, model.FlashErr, v.App().Flash().Last().Level)
	assert.Equal(t, "cannot undo: stash-drop is not undoable; 0 earlier steps are blocked", flashText(t, v))
	assert.Equal(t, 0, stashCount(t, dir))
}

func TestBranches_ZAfterADeleteSaysCannotUndo(t *testing.T) {
	// given a branch the session deleted
	dir, _ := buildRefsRepo(t)
	t.Chdir(dir)
	v := launchBranches(t)
	v.deps = (&fakeAnswers{confirm: true}).deps()
	selectBranch(t, v, "dev")
	pressKey(t, v.Actions(), ui.KeyShiftD)
	require.NotContains(t, localBranchesOf(t, dir), "dev")

	// when z tries to take the delete back
	pressApp(t, v.App(), ui.KeyZ)

	// then the flash names the operation whose ref is gone and the branch stays deleted
	assert.Equal(t, model.FlashErr, v.App().Flash().Last().Level)
	assert.Equal(t, "cannot undo: branch-delete is not undoable; 0 earlier steps are blocked", flashText(t, v))
	assert.NotContains(t, localBranchesOf(t, dir), "dev")
}

func TestApp_ZWhileTypingACommandLeavesTheHistoryAlone(t *testing.T) {
	// given a commit and the command line open
	dir := buildStatusRepo(t)
	t.Chdir(dir)
	writeFile(t, dir, "README.md", "changed\n")
	runGit(t, dir, "add", "README.md")
	v := launchStatus(t)
	v.deps = (&fakeAnswers{message: "readme change"}).deps()
	press(t, v, ui.KeyC)
	committed := revParse(t, dir, "HEAD")
	v.App().ResetPrompt(v.App().CmdBuff())

	// when z is typed into the command line
	pressApp(t, v.App(), ui.KeyZ)

	// then the commit stands: a text input owns the keystroke
	assert.Equal(t, committed, revParse(t, dir, "HEAD"))
	assert.NotContains(t, flashText(t, v), "undid")
}

func TestStatus_ZAfterAnotherWriterMovedHeadSaysTheStateMoved(t *testing.T) {
	// given a commit this session made and a later one another writer landed
	dir := buildStatusRepo(t)
	t.Chdir(dir)
	writeFile(t, dir, "README.md", "changed\n")
	runGit(t, dir, "add", "README.md")
	v := launchStatus(t)
	v.deps = (&fakeAnswers{message: "readme change"}).deps()
	press(t, v, ui.KeyC)
	writeFile(t, dir, "later.txt", "later\n")
	runGit(t, dir, "add", "later.txt")
	runGit(t, dir, "commit", "-q", "-m", "later work")
	later := revParse(t, dir, "HEAD")

	// when z tries to take the recorded commit back
	pressApp(t, v.App(), ui.KeyZ)

	// then the flash says the state moved and nothing was rewritten
	assert.Contains(t, flashText(t, v), "the state has moved since")
	assert.Equal(t, later, revParse(t, dir, "HEAD"))
	assert.Equal(t, "later work", subject(t, dir))
}

// pressApp runs the app-level binding for a key, which is what the input capture reaches before any view sees it.
func pressApp(t *testing.T, a *App, key tcell.Key) {
	t.Helper()
	action, ok := a.GetActions().Get(key)
	require.Truef(t, ok, "no app binding for key %v", key)
	action.Action(tcell.NewEventKey(tcell.KeyRune, rune(key), tcell.ModNone))
}

// statusSectionOf names the section the status view lists path under, or "-" when the page does not hold it.
func statusSectionOf(t *testing.T, v *Status, path string) string {
	t.Helper()
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		if strings.TrimSpace(v.GetTable().GetCell(row, 2).Text) == path {
			return strings.TrimSpace(v.GetTable().GetCell(row, 0).Text)
		}
	}

	return "-"
}
