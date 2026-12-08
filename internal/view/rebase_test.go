// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/ui"
)

func TestCommits_ShiftDStartsAnInteractiveRebase(t *testing.T) {
	// given a history of four commits over a clean tree
	dir := buildCommitRepo(t, 4)
	t.Chdir(dir)
	v := launchCommits(t)
	v.sequenceEditor = noopSequenceStub(t)

	// when the rebase key runs on the selected commit
	pressKey(t, v.Actions(), ui.KeyShiftD)

	// then git replayed the history above the selected commit's parent
	assert.Contains(t, lastReflog(t, dir), "rebase")
	assert.Equal(t, "commit three", subjectOf(t, dir))
}

func TestCommits_ShiftEIsAnUnboundKey(t *testing.T) {
	// given a history of four commits, where Shift-E used to start the same rebase as Shift-D
	dir := buildCommitRepo(t, 4)
	t.Chdir(dir)
	v := launchCommits(t)
	head := commitSHA(t, dir, "HEAD")

	// when the freed slot is looked up on the commits bindings
	_, bound := v.Actions().Get(ui.KeyShiftE)

	// then nothing answers it: one rebase key only, and the history is untouched
	assert.False(t, bound, "Shift-E is free: Shift-D is the only rebase key")
	assert.Equal(t, head, commitSHA(t, dir, "HEAD"))
}

func TestCommits_ShiftDOnADirtyTreeRefuses(t *testing.T) {
	// given
	dir := buildCommitRepo(t, 4)
	writeFile(t, dir, "README.md", "scribbled\n")
	t.Chdir(dir)
	v := launchCommits(t)
	v.sequenceEditor = noopSequenceStub(t)
	head := commitSHA(t, dir, "HEAD")

	// when
	pressKey(t, v.Actions(), ui.KeyShiftD)

	// then nothing ran
	assert.Contains(t, v.App().Flash().Last().Text, "commit or stash")
	assert.Equal(t, head, commitSHA(t, dir, "HEAD"))
}

func TestCommits_ShiftFStartsAnAutosquashRebase(t *testing.T) {
	// given a fixup! commit waiting for its target, and the cursor on that target
	dir := buildCommitRepo(t, 4)
	writeFile(t, dir, "notes.txt", "fixed up\n")
	runGit(t, dir, "add", "notes.txt")
	runGit(t, dir, "commit", "-q", "-m", "fixup! commit two")
	t.Chdir(dir)
	v := launchCommits(t)
	v.sequenceEditor = noopSequenceStub(t)
	v.GetTable().Select(3, 0)

	// when the autosquash key runs with that commit as the first todo step
	pressKey(t, v.Actions(), ui.KeyShiftF)

	// then the fixup folded into its target and kept its file
	assert.Equal(t, "commit three", subjectOf(t, dir))
	assert.Equal(t, "commit two", strings.TrimSpace(runGit(t, dir, "log", "-1", "--format=%s", "HEAD~1")))
	assert.Equal(t, "fixed up\n", readFile(t, dir, "notes.txt"))
}

func TestCommits_RebaseOnTheRootCommitRefuses(t *testing.T) {
	// given the cursor on the root commit, which has no parent to replay onto
	dir := buildCommitRepo(t, 1)
	t.Chdir(dir)
	v := launchCommits(t)
	v.sequenceEditor = noopSequenceStub(t)
	v.GetTable().Select(1, 0)

	// when
	pressKey(t, v.Actions(), ui.KeyShiftD)

	// then
	assert.Contains(t, v.App().Flash().Last().Text, "no parent")
}

func TestStatus_ShowsTheOperationBanner(t *testing.T) {
	// given a rebase stopped on a conflict
	dir := buildStatusRepo(t)
	plantRebaseConflict(t, dir)
	t.Chdir(dir)

	// when the status view loads
	v := launchStatus(t)

	// then the banner names the operation and the steps the menu offers
	assert.Contains(t, v.GetTable().GetTitle(), "REBASE")
	assert.Contains(t, v.GetTable().GetTitle(), "continue")
	assert.Contains(t, v.GetTable().GetTitle(), "abort")
}

func TestStatus_MContinueEndsTheRebase(t *testing.T) {
	// given a conflicting rebase, resolved in the worktree
	dir := buildStatusRepo(t)
	plantRebaseConflict(t, dir)
	writeFile(t, dir, "README.md", "resolved\n")
	runGit(t, dir, "add", "README.md")
	t.Chdir(dir)
	t.Setenv("GIT_EDITOR", noopSequenceStub(t))
	v := launchStatus(t)
	v.pick = func(string, []string) (int, bool) { return 0, true }

	// when the menu's continue step runs
	pressKey(t, v.Actions(), ui.KeyM)

	// then the rebase is over and the resolution landed in the history
	assert.Empty(t, porcelain(t, dir))
	assert.Equal(t, "resolved", strings.TrimSpace(runGit(t, dir, "show", "HEAD:README.md")))
	assert.Equal(t, "resolved", strings.TrimSpace(readFile(t, dir, "README.md")))
	assert.NotContains(t, v.GetTable().GetTitle(), "REBASE")
}

func TestStatus_MAbortRestoresThePreRebaseState(t *testing.T) {
	// given a conflicting rebase
	dir := buildStatusRepo(t)
	plantRebaseConflict(t, dir)
	before := commitSHA(t, dir, "refs/heads/main")
	t.Chdir(dir)
	v := launchStatus(t)
	v.pick = func(string, []string) (int, bool) { return 2, true }

	// when the menu's abort step runs
	pressKey(t, v.Actions(), ui.KeyM)

	// then HEAD is back and nothing is left unmerged
	assert.Equal(t, before, commitSHA(t, dir, "HEAD"))
	assert.Empty(t, porcelain(t, dir))
}

func TestStatus_MWithoutAnOperationSaysSo(t *testing.T) {
	// given a clean repository
	dir := buildStatusRepo(t)
	t.Chdir(dir)
	v := launchStatus(t)

	// when
	pressKey(t, v.Actions(), ui.KeyM)

	// then
	assert.Contains(t, v.App().Flash().Last().Text, "in progress")
}

// plantRebaseConflict leaves the worktree in a rebase that stopped on a conflicting commit.
func plantRebaseConflict(t *testing.T, dir string) {
	t.Helper()
	runGit(t, dir, "checkout", "-q", "-b", "side")
	writeFile(t, dir, "README.md", "side\n")
	runGit(t, dir, "commit", "-q", "-am", "side edit")
	runGit(t, dir, "checkout", "-q", "main")
	writeFile(t, dir, "README.md", "main\n")
	runGit(t, dir, "commit", "-q", "-am", "main edit")
	require.Error(t, execGit(t, dir, "rebase", "side"))
}

// noopSequenceStub is a GIT_SEQUENCE_EDITOR that leaves git's todo exactly as it wrote it.
func noopSequenceStub(t *testing.T) string {
	t.Helper()
	path := t.TempDir() + "/sequence-editor.sh"
	require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0o600))
	require.NoError(t, os.Chmod(path, 0o700))

	return path
}

// lastReflog reads the newest reflog entry of HEAD, which is how a test sees that git itself did the work.
func lastReflog(t *testing.T, dir string) string {
	t.Helper()

	return strings.TrimSpace(runGit(t, dir, "reflog", "-1", "--format=%gs"))
}

// subjectOf reads the subject of HEAD.
func subjectOf(t *testing.T, dir string) string {
	t.Helper()

	return strings.TrimSpace(runGit(t, dir, "log", "-1", "--format=%s"))
}

// execGit runs one git command that is expected to fail, and returns its error.
func execGit(t *testing.T, dir string, args ...string) error {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = dir

	return cmd.Run()
}
