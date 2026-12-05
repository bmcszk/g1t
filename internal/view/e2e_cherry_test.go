// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/ui"
)

func TestRecordedScript_CherryPickCopiesOnOneBranchAndPastesOnAnother(t *testing.T) {
	// given a side branch of two commits, the session on it, and a main branch of its own
	dir := buildCherryRecordedRepo(t)
	t.Chdir(dir)
	e := newRecordedApp(t)

	// when both side commits are marked and copied
	e.awaitView(string(commitCmd))
	e.awaitRows(4)
	markRow(e, 1)
	markRow(e, 2)
	e.Run(runeEvent(ui.KeyShiftC))
	e.awaitScreen("2 commits copied")

	// when the branches view checks main out
	e.Command(branchesShortCmd)
	e.awaitView(string(branchesCmd))
	awaitRowNamed(e, "main")
	e.Run(runeEvent(ui.KeySpace))
	e.await("main to be checked out", func() bool { return branchOf(e.t, dir) == "main" })

	// when the commits view pastes the clipboard on main
	e.Command(commitShortCmd)
	e.awaitView(string(commitCmd))
	e.awaitRows(3)
	e.Run(runeEvent(ui.KeyShiftV))

	// then git replayed both commits onto main oldest first
	e.await("the picks to land", func() bool {
		count, ok := tryGit(e.t, dir, "rev-list", "--count", "HEAD")

		return ok && count == "4"
	})
	assert.Equal(t, "side two\nside one\nmain commit\nbase", strings.TrimSpace(runGit(e.t, dir, "log", "--format=%s")))
	assert.Equal(t, "two\n", readFile(e.t, dir, "a.txt"))
	assert.Empty(e.t, porcelainOf(e.t, dir))
}

// markRow puts the cursor on one row of the view on top and marks it.
func markRow(e *recordedApp, row int) {
	e.t.Helper()
	e.selectTableRow(row)
	e.Run(runeEvent(ui.KeySpace))
}

// awaitRowNamed moves the cursor down until the row under it names want.
func awaitRowNamed(e *recordedApp, want string) {
	e.t.Helper()
	e.await("the "+want+" row", func() bool {
		if strings.Contains(e.selection().Item, want) {
			return true
		}
		e.Run(keyEvent(tcell.KeyDown))

		return strings.Contains(e.selection().Item, want)
	})
}

// selectTableRow moves the cursor of the view on top onto one row.
func (e *recordedApp) selectTableRow(row int) {
	e.t.Helper()
	e.await(fmt.Sprintf("the cursor on row %d", row), func() bool {
		switch current := e.selection().Row; {
		case current < row:
			e.Run(keyEvent(tcell.KeyDown))
		case current > row:
			e.Run(keyEvent(tcell.KeyUp))
		default:
			return true
		}

		return false
	})
}

// buildCherryRecordedRepo lays out the recording's repository: a base on main, two side commits that rewrite one file,
// one commit on main, and the session left on the side branch.
func buildCherryRecordedRepo(t *testing.T) string {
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
	writeFile(t, dir, "base.txt", "base\n")
	runGit(t, dir, "add", "base.txt")
	runGit(t, dir, "commit", "-q", "-m", "base")
	runGit(t, dir, "checkout", "-q", "-b", "side")
	writeFile(t, dir, "a.txt", "one\n")
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-q", "-m", "side one")
	writeFile(t, dir, "a.txt", "two\n")
	runGit(t, dir, "commit", "-q", "-am", "side two")
	runGit(t, dir, "checkout", "-q", "main")
	writeFile(t, dir, "m.txt", "main\n")
	runGit(t, dir, "add", "m.txt")
	runGit(t, dir, "commit", "-q", "-m", "main commit")
	runGit(t, dir, "checkout", "-q", "side")
	require.Equal(t, "side", branchOf(t, dir))

	return dir
}
