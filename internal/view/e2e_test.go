// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/render"
	"github.com/bmcszk/g1t/internal/resource"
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
	// the simulation screen inits at 80x24 and drops the harness's size, so restate it now that the loop is drawing:
	// the help's columns only all fit at the intended width
	e.screen.SetSize(recordedWidth, recordedHeight)

	// when ? opens the help view
	e.Run(runeEvent(ui.KeyHelp))

	// then the help view names the first column after this view, splits the every-table keys out of it, and still lists
	// this view's own keys and the global ones
	e.awaitView("help")
	e.expectScreen("GIT/COMMITS", "EVERY TABLE", "GENERAL", "Cherry-pick Paste", "Stop Loading")

	// when escape walks back
	e.Run(keyEvent(tcell.KeyEscape))

	// then the history view is on top again, still holding its page
	e.awaitView(string(commitCmd))
	e.awaitRows(4)
}

// TestRecordedScript_StageOneHunk reuses the recorded harness for the staging slice: it walks from the status view into
// a file diff, stages ONE hunk with the keyboard, commits, and asserts what landed.
func TestRecordedScript_StageOneHunk(t *testing.T) {
	// given a repository whose worktree holds two changes far enough apart to be two hunks
	dir := buildRecordedRepo(t)
	t.Chdir(dir)
	t.Setenv("GIT_EDITOR", fixedMessageEditor(t, recordedCommitMessage))
	writeFile(t, dir, "a.txt", numberedFile(20))
	writeFile(t, dir, "b.txt", "second\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "numbered base")
	writeFile(t, dir, "a.txt", replaceFileLines(numberedFile(20), map[int]string{3: "L03", 17: "L17"}))
	e := newRecordedApp(t)

	// when the session opens the file diff from the status row and stages the second hunk
	e.awaitView(string(commitCmd))
	stageSecondHunk(e)

	// then the index holds that hunk alone
	e.await("the partial stage", func() bool { return strings.Contains(stagedBlob(e.t, dir, "a.txt"), "L17") })
	assert.NotContains(e.t, stagedBlob(e.t, dir, "a.txt"), "L03")
	assert.Contains(e.t, readFile(e.t, dir, "a.txt"), "L03")

	// when c commits through the editor seam
	e.Command(statusShortCmd)
	e.awaitView(string(statusCmd))
	e.Run(runeEvent(ui.KeyC))

	// then the commit carries exactly the staged hunk
	e.await("the commit", func() bool { return subject(e.t, dir) == recordedCommitMessage })
	assert.Equal(e.t, `@@ -17 +17 @@ line16
-line17
+L17
`, patchBody(showAt(e.t, dir, "HEAD")))
	assert.Contains(e.t, readFile(e.t, dir, "a.txt"), "L03")
	assert.NotContains(e.t, readFile(e.t, dir, "a.txt"), "line17")
}

// stageSecondHunk walks the real key path from the status view into the a.txt diff and presses space on the second hunk.
func stageSecondHunk(e *recordedApp) {
	e.t.Helper()
	// given the status view listing the change
	e.Command(statusShortCmd)
	e.awaitView(string(statusCmd))
	e.awaitRows(2)
	e.expectScreen("unstaged", "a.txt")

	// when enter opens the file diff
	e.Run(keyEvent(tcell.KeyEnter))

	// then the diff paints both hunks, hunk mode being the default
	e.awaitView(string(diffCmd))
	e.await("the painted hunks", func() bool {
		return topValue(e.t, e, func(c model.Component) int { return len(hunkRows(c.(*Diff))) }) == 2
	})
	assert.Equal(e.t, "@@ -1,6 +1,6 @@\n@@ -14,7 +14,7 @@ line13", strings.Join(hunkRows(topDiff(e)), "\n"))

	// when the cursor walks to the second hunk with the right arrow, twice: the first press lands on the header the
	// cursor already sits in, the second moves past it
	e.Run(keyEvent(tcell.KeyRight), keyEvent(tcell.KeyRight))

	// then the screen shows the cursor on that hunk header
	e.await("the second hunk header", func() bool {
		return strings.HasPrefix(diffSelectedText(e.t, topDiff(e)), "@@ -14")
	})

	// when space stages it
	e.Run(runeEvent(ui.KeySpace))

	// then the flash names what was staged, which is the view's own account of the write
	e.awaitScreen("Staged 2 line(s) of a.txt")
}

// patchBody drops the file header rows of a patch, so a golden names only the change.
func patchBody(patch string) string {
	kept := make([]string, 0, len(patch))
	for line := range strings.SplitSeq(strings.TrimRight(patch, "\n"), "\n") {
		if strings.HasPrefix(line, "diff --git ") || strings.HasPrefix(line, "index ") ||
			strings.HasPrefix(line, "--- ") || strings.HasPrefix(line, "+++ ") {
			continue
		}
		kept = append(kept, line)
	}

	return strings.Join(kept, "\n") + "\n"
}

// hunkRows lists the hunk headers the diff view holds, which is how a step counts the painted hunks.
func hunkRows(d *Diff) []string {
	rows := make([]string, 0, len(d.hunks))
	for row := 1; row < d.GetTable().GetRowCount(); row++ {
		text := strings.TrimSpace(d.GetTable().GetCell(row, 2).Text)
		if strings.HasPrefix(text, "@@ ") {
			rows = append(rows, text)
		}
	}

	return rows
}

// topDiff is the diff view on top of the page stack.
func topDiff(e *recordedApp) *Diff {
	return topValue(e.t, e, func(c model.Component) *Diff {
		diff, ok := c.(*Diff)
		require.True(e.t, ok, "the top view is a diff")

		return diff
	})
}

// TestRecordedScript_SideBySideDiff replays the toggle through the real application: open a commit's patch, press s, and
// read the two halves off the drawn screen.
func TestRecordedScript_SideBySideDiff(t *testing.T) {
	// given a booted session on the repository history
	dir := buildRecordedRepo(t)
	t.Chdir(dir)
	e := newRecordedApp(t)
	e.awaitView(string(commitCmd))
	e.awaitRows(4)

	// when enter opens the selected commit's patch
	e.Run(keyEvent(tcell.KeyEnter))

	// then the unified layout paints one gutter of both line numbers
	e.awaitView(string(diffCmd))
	e.awaitScreen("OLD", "NEW", "TEXT")
	require.Equal(t, 1, e.oldNewGroups(diffCmd))
	before := e.selection().Row
	require.Contains(t, e.screenText(), "diff --git a/a.txt b/a.txt")

	// when s flips the layout
	e.Run(runeEvent(ui.KeyS))

	// then the header shows the OLD/NEW pair twice on one line: one group per side
	e.await("the side by side header", func() bool { return e.oldNewGroups(diffCmd) == 2 })
	assert.InDelta(t, before, e.selection().Row, 2)

	// when s flips back
	e.Run(runeEvent(ui.KeyS))

	// then the second half is gone again
	e.await("the unified header", func() bool { return e.oldNewGroups(diffCmd) == 1 })
}

// TestRecordedScript_WordWrap replays the wrap through the real application on an 80-column screen: a 200-cell patch line
// is one clipped row until l, then physical rows with the indent, and one row per line again after l.
func TestRecordedScript_WordWrap(t *testing.T) {
	// given a booted session on the recorded history, whose newest commit adds one 200-cell line
	dir := buildWideRecordedRepo(t)
	t.Chdir(dir)
	e := newRecordedApp(t)
	e.awaitView(string(commitCmd))
	e.awaitRows(5)

	// when the commit's patch is opened and the screen narrowed to 80 columns, where the line is cut
	e.Run(keyEvent(tcell.KeyEnter))
	e.awaitView(string(diffCmd))
	e.screen.SetSize(wrapScreenWidth, wrapScreenHeight)
	e.awaitScreen("diff --git a/wide.txt b/wide.txt")

	// then the line is one row, clipped, with no continuation on the screen
	e.expectScreen(string(tview.SemigraphicsHorizontalEllipsis))
	require.NotContains(t, e.screenText(), render.WrapIndent)

	// when l turns the wrap on
	e.Run(runeEvent(ui.KeyL))

	// then the row reflows into physical rows, the indented continuations carrying the rest of the same line
	e.awaitScreen(render.WrapIndent)
	rows := strings.Split(e.screenText(), "\n")
	wrapped := 0
	for _, row := range rows {
		if strings.Contains(row, render.WrapIndent) {
			wrapped++
		}
	}
	assert.GreaterOrEqual(t, wrapped, 2, "a 200-cell line on an 80-column screen wraps into continuations")

	// when l turns it off again
	e.Run(runeEvent(ui.KeyL))

	// then the continuations are gone and the line is one clipped row again
	e.await("the clipped line", func() bool { return !strings.Contains(e.screenText(), render.WrapIndent) })
	e.expectScreen(string(tview.SemigraphicsHorizontalEllipsis))
}

// buildWideRecordedRepo lays out the two-commit repository the wrap script drives: a base commit, then one commit that
// adds a single 200-cell line, so the patch on screen is one row the wrap has to split.
func buildWideRecordedRepo(t *testing.T) string {
	t.Helper()
	dir := buildRecordedRepo(t)
	writeFile(t, dir, "wide.txt", wideLine+"\n")
	runGit(t, dir, "add", "wide.txt")
	runGit(t, dir, "commit", "-q", "-m", "a wide line")
	writeFile(t, dir, "a.txt", "dirty\n")

	return dir
}

// oldNewGroups counts the halves the header line of the named view names: every half opens with its own file's number
// gutter and closes with its text column, so a unified patch counts one and a side-by-side patch two.
func (e *recordedApp) oldNewGroups(gvr resource.GVR) int {
	e.t.Helper()

	return onLoopValue(e.t, e.app, func() int {
		top, ok := e.app.Content.Top().(TableViewer)
		if !ok || top.Name() != string(gvr) {
			return -1
		}
		table := top.GetTable()
		if table.GetCell(0, 0).Text == "" {
			return -1
		}
		groups := 0
		for col := range table.GetColumnCount() {
			if cell := table.GetCell(0, col); cell != nil && stripHeaderTags(cell.Text) == "TEXT" {
				groups++
			}
		}

		return groups
	})
}
