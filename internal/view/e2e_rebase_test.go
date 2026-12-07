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

	"github.com/bmcszk/g1t/internal/ui"
)

func TestRecordedScript_RebaseFromTheCommitsView(t *testing.T) {
	// given a clean repository and the sequence editor standing in as a script, so the terminal stays in the test
	dir := buildRecordedRepo(t)
	runGit(t, dir, "checkout", "-q", "--", "a.txt")
	t.Chdir(dir)
	editor := recordedSequenceEditor(t, "")
	e := newRecordedApp(t)

	// when the session starts a rebase from the commits view with e
	e.awaitView(string(commitCmd))
	e.awaitRows(4)
	setSequenceEditor(e, editor)
	e.Run(keyEvent(tcell.KeyDown))
	e.Run(runeEvent(ui.KeyShiftD))

	// then git replays the history above that commit and the app says so
	e.await("the rebase to finish", func() bool { return lastReflogOf(e.t, dir) == "rebase (finish): returning to refs/heads/main" })
	assert.Equal(t, "third commit", subjectOf(e.t, dir))
	assert.Equal(t, "base commit", strings.TrimSpace(runGit(e.t, dir, "log", "-1", "--format=%s", "HEAD~2")))
}

func TestRecordedScript_RebaseDirtyTreeIsRefused(t *testing.T) {
	// given the fixture's unstaged change
	dir := buildRecordedRepo(t)
	t.Chdir(dir)
	e := newRecordedApp(t)
	e.awaitView(string(commitCmd))
	e.awaitRows(4)
	setSequenceEditor(e, recordedSequenceEditor(t, ""))
	before := lastReflogOf(e.t, dir)

	// when e runs over the dirty tree
	e.Run(runeEvent(ui.KeyShiftD))

	// then the view refuses and the history did not move
	e.awaitScreen("commit or stash")
	assert.Equal(t, before, lastReflogOf(e.t, dir))
}

func TestRecordedScript_ConflictLandsOnStatusAndCompletesThroughTheMenu(t *testing.T) {
	// given a repository whose two replayed commits both rewrite the same file
	dir := buildRebaseRecordedRepo(t)
	t.Chdir(dir)
	t.Setenv("GIT_EDITOR", fixedMessageEditor(t, "resolved"))
	e := newRecordedApp(t)
	e.awaitView(string(commitCmd))
	e.awaitRows(5)

	// when the editor drops the commit the next one was written on, so that next commit no longer applies
	setSequenceEditor(e, recordedSequenceEditor(t, dropFirst))
	e.Run(keyEvent(tcell.KeyDown), keyEvent(tcell.KeyDown))
	e.Run(runeEvent(ui.KeyShiftD))

	// then the conflict lands the user on the status view with the operation banner
	e.awaitView(string(statusCmd))
	title := onLoopValue(e.t, e.app, func() string {
		status, ok := e.app.Content.Top().(*Status)
		if !ok {
			return ""
		}

		return status.GetTable().GetTitle()
	})
	e.t.Logf("title: %q", title)
	assert.Contains(e.t, title, "REBASE")
	assert.Equal(t, "UU a.txt", porcelainOf(e.t, dir))

	// when the conflict is resolved in the worktree and the menu's continue runs
	writeFile(t, dir, "a.txt", "resolved\n")
	runGit(t, dir, "add", "a.txt")
	e.Run(runeEvent(ui.KeyM))
	e.awaitDialog()
	e.Run(keyEvent(tcell.KeyEnter))

	// then the rebase is over and the resolution is in the history
	e.await("the rebase to finish", func() bool {
		return lastReflogOf(e.t, dir) == "rebase (finish): returning to refs/heads/main"
	})
	assert.Empty(e.t, porcelainOf(e.t, dir))
	assert.Equal(t, "resolved\n", readFile(e.t, dir, "a.txt"))
	assert.Equal(t, "other commit\nresolved\nbase commit", strings.TrimSpace(runGit(e.t, dir, "log", "--format=%s")),
		"the dropped commit is gone, the resolved one kept its message, and the rest replayed")
}

// buildRebaseRecordedRepo lays out the recording's repository: a base, two commits that rewrite the same line of one
// file, and an unrelated commit on top.
func buildRebaseRecordedRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q"},
		{"symbolic-ref", "HEAD", "refs/heads/main"},
		{"config", "user.name", "G1t Test"},
		{"config", "user.email", "test@example.com"},
		{"config", "commit.gpgsign", "false"},
	} {
		runGit(t, dir, args...)
	}
	for _, commit := range []struct{ name, content, subject string }{
		{"a.txt", "base\n", "base commit"},
		{"a.txt", "one\n", "one commit"},
		{"a.txt", "two\n", "two commit"},
		{"b.txt", "other\n", "other commit"},
	} {
		writeFile(t, dir, commit.name, commit.content)
		runGit(t, dir, "add", commit.name)
		runGit(t, dir, "commit", "-q", "-m", commit.subject)
	}

	return dir
}

// setSequenceEditor pins the sequence editor program the commits view hands to git, which keeps git's child out of the
// terminal the recorded app owns.
func setSequenceEditor(e *recordedApp, editor string) {
	onLoopValue(e.t, e.app, func() bool {
		if commits, ok := e.app.Content.Top().(*Commits); ok {
			commits.sequenceEditor = editor
		}

		return true
	})
}

// dropFirst marks the first step dropped, which is what the editor's d key writes.
const dropFirst = `sed -i '1s/^pick/drop/' "$1"`

// recordedSequenceEditor is a GIT_SEQUENCE_EDITOR stand-in: it leaves git's todo as written, or runs body over it.
func recordedSequenceEditor(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "sequence-editor.sh")
	require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\nset -e\n"+body+"\n"), 0o600))
	require.NoError(t, os.Chmod(path, 0o700))

	return path
}

// lastReflogOf reads the newest HEAD reflog entry, which names the git command that moved the branch.
func lastReflogOf(t *testing.T, dir string) string {
	t.Helper()

	return strings.TrimSpace(runGit(t, dir, "reflog", "-1", "--format=%gs"))
}

// porcelainOf reads the short status of the worktree.
func porcelainOf(t *testing.T, dir string) string {
	t.Helper()

	return strings.TrimSpace(runGit(t, dir, "status", "--porcelain"))
}
