// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bmcszk/g1t/internal/gitops"
	"github.com/bmcszk/g1t/internal/ui"
)

// TestRecordedScript_UndoAndRedoACommit replays the z/Z pair through the real application: the status view commits a
// staged change, z takes the commit back, and Z replays it.
func TestRecordedScript_UndoAndRedoACommit(t *testing.T) {
	// given a booted session on a repository with one unstaged change
	dir := buildRecordedRepo(t)
	t.Chdir(dir)
	t.Setenv("GIT_EDITOR", fixedMessageEditor(t, recordedCommitMessage))
	e := newRecordedApp(t)
	e.awaitView(string(commitCmd))
	before, beforeTree := revParse(e.t, dir, "HEAD"), revParse(e.t, dir, "HEAD^{tree}")

	// when the status view stages the change and commits it through the editor seam
	e.Command(statusShortCmd)
	e.awaitView(string(statusCmd))
	e.awaitRows(2)
	e.Run(runeEvent(ui.KeySpace))
	e.await("the stage", func() bool { return stagedPaths(e.t, dir) == "a.txt" })
	awaitRecorded(e, gitops.OpStage)
	e.Run(runeEvent(ui.KeyC))
	e.await("the commit", func() bool { return subject(e.t, dir) == recordedCommitMessage })
	awaitRecorded(e, gitops.OpCommit)
	committedTree := revParse(e.t, dir, "HEAD^{tree}")
	assert.NotEqual(e.t, beforeTree, committedTree)

	// when z takes the commit back
	e.Run(runeEvent(ui.KeyZ))

	// then HEAD is where it was, the index still carries the change, and the flash names the operation it undid
	e.await("the undo", func() bool { return revParse(e.t, dir, "HEAD") == before })
	assert.Equal(e.t, beforeTree, revParse(e.t, dir, "HEAD^{tree}"))
	assert.Equal(e.t, committedTree, writeTree(e.t, dir))
	assert.Equal(e.t, "M  a.txt", porcelain(e.t, dir))
	e.awaitScreen("undid commit")

	// when Z replays the undone commit
	e.Run(runeEvent(ui.KeyShiftZ))

	// then the commit is back with the tree it took back, on a clean worktree, and the flash says so
	e.await("the redo", func() bool { return subject(e.t, dir) == recordedCommitMessage })
	assert.Equal(e.t, committedTree, revParse(e.t, dir, "HEAD^{tree}"))
	assert.Equal(e.t, committedTree, writeTree(e.t, dir))
	assert.Empty(e.t, porcelain(e.t, dir))
	e.awaitScreen("redid commit")
}

// awaitRecorded waits until the session's journal holds kind as its newest operation. A keystroke that undoes needs
// this fence: a write records only after git returns, so the repository already moved while the record is still to come.
func awaitRecorded(e *recordedApp, kind gitops.OpKind) {
	e.t.Helper()
	e.await("the "+string(kind)+" to be recorded", func() bool {
		return onLoopValue(e.t, e.app, func() bool {
			history, err := e.app.UndoHistory()
			if err != nil {
				return false
			}
			records := history.Records()

			return len(records) > 0 && records[0].Kind == kind
		})
	})
}
