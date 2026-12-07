// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/gitops"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/ui"
)

const (
	programSeedSubject   = "seed"
	programMiddleSubject = "middle change"
	programEarlySubject  = "early change"
	programAmendSubject  = "early change, amended"
	programRemoteSubject = "remote work"
	programResumeSubject = "resume work"

	programFile       = "lines.txt"
	programRemoteFile = "remote.txt"
	programParkedFile = "readme.txt"

	programParkedBase   = "wip base\n"
	programParkedChange = "wip edited\n"

	programDate   = "2026-01-02T03:04:05Z"
	programGolden = "program-loop.golden"

	programLogHeader    = "## git log --format=%H,%s\n"
	programStatusHeader = "## git status --porcelain\n"
)

// TestRecordedScript_ProgramLoopOnOneClone is the goal epic's program E2E (AC 3): ONE recorded key-script, driven from
// inside the TUI on a disposable clone of a local bare remote, that runs the whole loop v1 promises. Every step names the
// feature that owns it, its post-state is read back with git plumbing, and the loop's final log and status are pinned
// against the golden committed beside this test. The second clone is the other side of the remote: it sees the push and
// publishes the commit the session pulls.
func TestRecordedScript_ProgramLoopOnOneClone(t *testing.T) {
	// given a disposable clone of a local bare remote, a second clone standing in for the other side of it, dates pinned
	// so the whole loop is reproducible, and the real application booted on the clone
	pinProgramGitEnv(t)
	work, other := buildProgramRepo(t)
	// the golden is read before the session chdirs into the clone, which is where the recorded keys have to run
	golden, err := os.ReadFile(filepath.Join("testdata", programGolden))
	require.NoError(t, err, "the committed golden is the oracle of this test")
	t.Chdir(work)
	e := newRecordedApp(t)

	// when the session runs the loop, one owning feature per step
	replayCommits(e, work)                  // history browsing: commits view
	stageOneHunkAndCommit(e, work)          // hunk staging + commit: diff and status views
	commitTheRestAndAmend(e, work)          // commit + amend: status view
	reorderTheTwoCommits(e, work)           // interactive rebase: commits view + sequence editor
	stashTheWorkInProgress(e, work)         // stash: status view
	publishAndPull(e, work, other)          // push + pull: remotes and branches views
	undoTheLastCommitFromTheReflog(e, work) // reflog undo: app-wide z over the reflog view

	// then the loop left the history and the worktree the committed golden pins
	assertProgramGolden(t, work, string(golden))
}

// replayCommits is the history-browsing step: browse the seeded history, drill into the commit's patch, and walk back.
func replayCommits(e *recordedApp, dir string) {
	e.t.Helper()
	// given the session booted on the repository history
	e.awaitView(string(commitCmd))
	e.awaitRows(2)
	e.expectScreen("SUBJECT", programSeedSubject)

	// when enter drills into the selected commit
	e.Run(keyEvent(tcell.KeyEnter))

	// then the diff view paints that commit's patch, resolved to its own object name
	e.awaitView(string(diffCmd))
	e.awaitScreen(programParkedFile)
	assert.Equal(e.t, revParse(e.t, dir, "HEAD"), topValue(e.t, e, func(c model.Component) string { return c.(*Diff).rev }))

	// when escape walks back
	e.Run(keyEvent(tcell.KeyEscape))

	// then the history view returns holding its page
	e.awaitView(string(commitCmd))
	e.awaitRows(2)
}

// stageOneHunkAndCommit is the hunk-staging step followed by the commit step: the diff view stages ONE of the file's two
// hunks, and the status view commits it through the editor seam.
func stageOneHunkAndCommit(e *recordedApp, dir string) {
	e.t.Helper()
	// given a worktree edit whose two changes are far enough apart to be two hunks
	writeFile(e.t, dir, programFile, replaceFileLines(numberedFile(20), map[int]string{3: "E03", 17: "M17"}))

	// when the status row opens the file diff and the cursor walks to the second hunk
	e.Command(statusShortCmd)
	e.awaitView(string(statusCmd))
	e.awaitRows(2)
	e.Run(keyEvent(tcell.KeyEnter))
	e.awaitView(string(diffCmd))
	e.await("the painted hunks", func() bool {
		return topValue(e.t, e, func(c model.Component) int { return len(hunkRows(c.(*Diff))) }) == 2
	})
	e.Run(keyEvent(tcell.KeyRight), keyEvent(tcell.KeyRight))
	e.await("the second hunk header", func() bool {
		return strings.HasPrefix(diffSelectedText(e.t, topDiff(e)), "@@ -14")
	})

	// when space stages that hunk
	e.Run(runeEvent(ui.KeySpace))

	// then the index holds the second hunk alone and the flash says what it staged
	e.awaitScreen("Staged 2 line(s) of " + programFile)
	assert.Contains(e.t, stagedBlob(e.t, dir, programFile), "M17")
	assert.NotContains(e.t, stagedBlob(e.t, dir, programFile), "E03")

	// when escape walks back to the status view, which now lists the path on both sides
	e.Run(keyEvent(tcell.KeyEscape))
	e.awaitView(string(statusCmd))
	e.awaitRows(3)

	// when c commits the staged hunk through the editor seam
	e.t.Setenv("GIT_EDITOR", fixedMessageEditor(e.t, programMiddleSubject))
	e.Run(runeEvent(ui.KeyC))

	// then the commit carries that hunk alone, on the seed as its parent, and the other change stayed in the worktree
	e.await("the commit", func() bool { return subject(e.t, dir) == programMiddleSubject })
	awaitRecorded(e, gitops.OpCommit)
	assert.Equal(e.t, programSeedSubject, programSubjectAt(e.t, dir, "HEAD^"))
	assert.Contains(e.t, readFile(e.t, dir, programFile), "E03")
	assert.Equal(e.t, " M "+programFile, porcelain(e.t, dir))
}

// commitTheRestAndAmend is the commit step again, for the change still in the worktree, followed by the amend step that
// rewrites the new commit's message in place.
func commitTheRestAndAmend(e *recordedApp, dir string) {
	e.t.Helper()
	// given the status view holding the remaining change
	e.Command(statusShortCmd)
	e.awaitView(string(statusCmd))
	e.awaitRows(2)
	seed := revParse(e.t, dir, "HEAD")

	// when space stages the path and c commits it
	e.Run(runeEvent(ui.KeySpace))
	awaitRecorded(e, gitops.OpStage)
	assert.Equal(e.t, programFile, stagedPaths(e.t, dir))
	e.t.Setenv("GIT_EDITOR", fixedMessageEditor(e.t, programEarlySubject))
	e.Run(runeEvent(ui.KeyC))
	e.await("the commit", func() bool { return subject(e.t, dir) == programEarlySubject })
	awaitRecorded(e, gitops.OpCommit)
	committed, tree := revParse(e.t, dir, "HEAD"), revParse(e.t, dir, "HEAD^{tree}")
	assert.NotEqual(e.t, seed, committed)

	// when A rewrites that commit's message through the editor seam
	e.t.Setenv("GIT_EDITOR", fixedMessageEditor(e.t, programAmendSubject))
	e.Run(runeEvent(ui.KeyShiftE))

	// then the commit took a new object name and kept its tree and its parent
	e.await("the amend", func() bool { return subject(e.t, dir) == programAmendSubject })
	awaitRecorded(e, gitops.OpAmend)
	assert.NotEqual(e.t, committed, revParse(e.t, dir, "HEAD"))
	assert.Equal(e.t, tree, revParse(e.t, dir, "HEAD^{tree}"))
	assert.Equal(e.t, seed, revParse(e.t, dir, "HEAD^"))
	assert.Empty(e.t, porcelain(e.t, dir))
}

// reorderTheTwoCommits is the interactive-rebase step: the commits view replays the commits above the seed and the
// sequence editor rewrites git's todo to swap them, which is exactly what the editor's up/down keys write.
func reorderTheTwoCommits(e *recordedApp, dir string) {
	e.t.Helper()
	// given the history view holding the two commits above the seed, with the older one under the cursor
	e.Command(commitShortCmd)
	e.awaitView(string(commitCmd))
	e.awaitRows(4)
	setSequenceEditor(e, recordedSequenceEditor(e.t, swapTheFirstTwoPicks))
	e.selectTableRow(2)

	// when e rebases from there
	e.Run(runeEvent(ui.KeyShiftD))

	// then git replays the two commits in the swapped order, on a clean worktree
	e.await("the rebase to finish", func() bool {
		return lastReflogOf(e.t, dir) == "rebase (finish): returning to refs/heads/main"
	})
	assert.Equal(e.t, strings.Join([]string{programMiddleSubject, programAmendSubject, programSeedSubject}, "\n"),
		strings.TrimSpace(runGit(e.t, dir, "log", "--format=%s")))
	assert.Contains(e.t, readFile(e.t, dir, programFile), "E03")
	assert.Contains(e.t, readFile(e.t, dir, programFile), "M17")
	assert.Empty(e.t, porcelain(e.t, dir))
	assert.Empty(e.t, stagedPaths(e.t, dir))
}

// stashTheWorkInProgress is the stash step: the parked change goes into the stash so the pull has a clean tree.
func stashTheWorkInProgress(e *recordedApp, dir string) {
	e.t.Helper()
	// given a worktree change and the status view listing it
	writeFile(e.t, dir, programParkedFile, programParkedChange)
	e.Command(statusShortCmd)
	e.awaitView(string(statusCmd))
	e.awaitRows(2)

	// when s parks it
	e.Run(runeEvent(ui.KeyS))

	// then the entry exists and the file went back to its committed content
	e.await("the stash push", func() bool {
		return len(stashEntries(e.t, dir)) == 1 && readFile(e.t, dir, programParkedFile) == programParkedBase
	})
	assert.Empty(e.t, porcelain(e.t, dir))
}

// publishAndPull is the push step and then the pull step: the remotes view publishes the rewritten history and fetches
// the commit the other clone published, and the branches view merges that commit into the checked-out branch.
func publishAndPull(e *recordedApp, work, other string) {
	e.t.Helper()
	// given the remotes view and the tip the session is about to publish
	e.Command(remotesShortCmd)
	e.awaitView(string(remotesCmd))
	e.awaitRows(2)
	published := revParse(e.t, work, "HEAD")

	// when p pushes the current branch and the confirm is accepted
	e.Run(runeEvent(ui.KeyP))
	e.awaitDialog()
	e.Run(keyEvent(tcell.KeyTab), keyEvent(tcell.KeyEnter))

	// then the other clone sees exactly that tip on the remote
	e.await("the push", func() bool { return remoteTip(e.t, other) == published })
	assert.Equal(e.t, published, remoteTip(e.t, other))

	// when the other clone takes the published history in and publishes a commit of its own
	runGit(e.t, other, "pull", "-q", "--ff-only", "origin", "main")
	assert.Equal(e.t, published, revParse(e.t, other, "HEAD"))
	writeFile(e.t, other, programRemoteFile, "remote\n")
	runGit(e.t, other, "add", programRemoteFile)
	runGit(e.t, other, "commit", "-q", "-m", programRemoteSubject)
	runGit(e.t, other, "push", "-q", "origin", "main")
	remote := revParse(e.t, other, "HEAD")

	// when f fetches it and the confirm is accepted
	e.Run(runeEvent(ui.KeyF))
	e.awaitDialog()
	e.Run(keyEvent(tcell.KeyTab), keyEvent(tcell.KeyEnter))

	// then the tracking ref holds the other clone's commit
	e.await("the fetch", func() bool { return tryRevParse(e.t, work, "refs/remotes/origin/main") == remote })

	// when the branches view merges origin/main into the checked-out branch
	e.Command(branchesShortCmd)
	e.awaitView(string(branchesCmd))
	awaitRowNamed(e, "origin/main")
	e.Run(runeEvent(ui.KeyShiftM))
	e.awaitDialog()
	e.Run(keyEvent(tcell.KeyEnter))

	// then main fast-forwarded onto it and its file is in the worktree
	e.await("the merge", func() bool { return revParse(e.t, work, "HEAD") == remote })
	assert.Equal(e.t, remote, tryRevParse(e.t, work, "refs/remotes/origin/main"))
	assert.Equal(e.t, "remote\n", readFile(e.t, work, programRemoteFile))
	assert.Empty(e.t, porcelain(e.t, work))
}

// undoTheLastCommitFromTheReflog is the reflog-undo step: the parked change comes back from the stash, is committed, and
// the app-wide z — taken from the reflog view, where lazygit keeps it — takes that commit back.
func undoTheLastCommitFromTheReflog(e *recordedApp, dir string) {
	e.t.Helper()
	// given the parked change applied back from the stashes view
	pulled := revParse(e.t, dir, "HEAD")
	e.Command(stashesShortCmd)
	e.awaitView(string(stashesCmd))
	e.awaitRows(2)
	e.Run(runeEvent(ui.KeySpace))
	e.awaitDialog()
	e.Run(keyEvent(tcell.KeyTab), keyEvent(tcell.KeyEnter))
	e.await("the stash apply", func() bool { return readFile(e.t, dir, programParkedFile) == programParkedChange })
	e.awaitNoDialog()

	// when the status view stages and commits it
	e.Command(statusShortCmd)
	e.awaitView(string(statusCmd))
	e.awaitRows(2)
	e.Run(runeEvent(ui.KeySpace))
	awaitRecorded(e, gitops.OpStage)
	assert.Equal(e.t, programParkedFile, stagedPaths(e.t, dir))
	e.t.Setenv("GIT_EDITOR", fixedMessageEditor(e.t, programResumeSubject))
	e.Run(runeEvent(ui.KeyC))
	e.await("the commit", func() bool { return subject(e.t, dir) == programResumeSubject })
	awaitRecorded(e, gitops.OpCommit)
	committedTree := revParse(e.t, dir, "HEAD^{tree}")

	// when z undoes it from the reflog view
	e.Command(reflogShortCmd)
	e.awaitView(string(reflogCmd))
	e.await("the reflog rows", func() bool { return e.rows() > 1 })
	e.Run(runeEvent(ui.KeyZ))

	// then HEAD is back on the commit the pull landed on, the index keeps the change, and the flash names what it undid
	e.await("the undo", func() bool { return revParse(e.t, dir, "HEAD") == pulled })
	assert.Equal(e.t, committedTree, writeTree(e.t, dir))
	assert.Equal(e.t, "M  "+programParkedFile, porcelain(e.t, dir))
	e.awaitScreen("undid commit")
	assert.Equal(e.t, "reset: moving to "+pulled, lastReflogOf(e.t, dir))
}

// swapTheFirstTwoPicks is the todo rewrite the sequence editor's up/down keys write: the first two steps trade places.
const swapTheFirstTwoPicks = `sed -i -e '1{h;d}' -e '2{G}' "$1"`

// pinProgramGitEnv gives every git run of the session one timestamp and one identity, so the loop, the object names, and
// the golden are reproducible. The user's own git config is out of the picture for the same reason, and GIT_OPTIONAL_LOCKS
// keeps a test's own `git status` read from taking the index lock the session's write op is about to want.
func pinProgramGitEnv(t *testing.T) {
	t.Helper()
	t.Setenv("GIT_AUTHOR_DATE", programDate)
	t.Setenv("GIT_COMMITTER_DATE", programDate)
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_OPTIONAL_LOCKS", "0")
}

// buildProgramRepo lays out the disposable clone the session drives (with the one change the hunk step needs staged off
// the seed), the local bare remote it publishes to, and the second clone that stands in for the other side of it.
func buildProgramRepo(t *testing.T) (work, other string) {
	t.Helper()
	root := t.TempDir()
	bare := filepath.Join(root, "origin.git")
	work, other = filepath.Join(root, "work"), filepath.Join(root, "other")

	runGit(t, root, "init", "-q", "--bare", bare)
	runGit(t, bare, "symbolic-ref", "HEAD", "refs/heads/main")
	require.NoError(t, os.MkdirAll(work, 0o750))
	runGit(t, work, "init", "-q")
	runGit(t, work, "symbolic-ref", "HEAD", "refs/heads/main")
	programIdentity(t, work)
	writeFile(t, work, programFile, numberedFile(20))
	writeFile(t, work, programParkedFile, programParkedBase)
	runGit(t, work, "add", "-A")
	runGit(t, work, "commit", "-q", "-m", programSeedSubject)
	runGit(t, work, "remote", "add", "origin", bare)
	runGit(t, work, "push", "-q", "-u", "origin", "main")

	runGit(t, root, "clone", "-q", bare, other)
	programIdentity(t, other)

	return work, other
}

// programIdentity pins the committer the fixtures and the other clone's commit record, which the golden depends on.
func programIdentity(t *testing.T, dir string) {
	t.Helper()
	for _, args := range [][]string{
		{"config", "user.name", "G1t Program"},
		{"config", "user.email", "program@example.com"},
		{"config", "commit.gpgsign", "false"},
		{"config", "tag.gpgSign", "false"},
	} {
		runGit(t, dir, args...)
	}
}

// remoteTip is the tip the other clone sees on the remote: a real fetch over a local path, then the tracking ref.
func remoteTip(t *testing.T, clone string) string {
	t.Helper()
	if _, ok := tryGit(t, clone, "fetch", "-q", "origin"); !ok {
		return ""
	}

	return tryRevParse(t, clone, "refs/remotes/origin/main")
}

// programSubjectAt reads one revision's subject, which is what a step's plumbing assertions compare against.
func programSubjectAt(t *testing.T, dir, rev string) string {
	t.Helper()

	return strings.TrimSpace(runGit(t, dir, "log", "-1", "--format=%s", rev))
}

// tryRevParse reads a revision without failing, which is how a wait probes a ref that may not be there yet.
func tryRevParse(t *testing.T, dir, rev string) string {
	t.Helper()
	sha, _ := tryGit(t, dir, "rev-parse", "--verify", rev)

	return sha
}

// assertProgramGolden compares the loop's final history and worktree state against the golden committed beside this test.
func assertProgramGolden(t *testing.T, dir, golden string) {
	t.Helper()
	require.Equal(t, golden, programState(t, dir))
}

// programState lays the two commands the golden pins out under their headers; a clean worktree leaves status blank.
func programState(t *testing.T, dir string) string {
	t.Helper()
	log := strings.TrimRight(runGit(t, dir, "log", "--format=%H,%s"), "\n")
	status := strings.TrimRight(runGit(t, dir, "status", "--porcelain"), "\n")
	state := programLogHeader + log + "\n" + programStatusHeader
	if status == "" {
		return state
	}

	return state + status + "\n"
}
