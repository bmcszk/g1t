// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/ui"
)

func TestCommits_ShiftVPastesTheMarkedCommitsOnAnotherBranch(t *testing.T) {
	// given a side branch of two commits, both marked, and the commits view now on main
	dir := buildSideRepo(t)
	t.Chdir(dir)
	runGit(t, dir, "checkout", "-q", "side")
	v := launchCommits(t)
	v.GetTable().ToggleMarkAt(1)
	v.GetTable().ToggleMarkAt(2)

	// when the selection is copied, the branch switches, and the clipboard is pasted
	pressKey(t, v.Actions(), ui.KeyShiftC)
	copied := flashText(t, v)
	runGit(t, dir, "checkout", "-q", "main")
	v.load()
	pressKey(t, v.Actions(), ui.KeyShiftV)

	// then both commits replayed oldest first onto main
	assert.Contains(t, copied, "2 commits copied")
	assert.Equal(t, "side two\nside one\nmain commit\nbase", strings.TrimSpace(runGit(t, dir, "log", "--format=%s")))
	assert.Equal(t, "two\n", readFile(t, dir, "a.txt"))
}

func TestCommits_ShiftVPastesTheCursorCommitWhenNothingIsMarked(t *testing.T) {
	// given the cursor on one side commit
	dir := buildSideRepo(t)
	t.Chdir(dir)
	runGit(t, dir, "checkout", "-q", "side")
	v := launchCommits(t)
	v.GetTable().Select(2, 0)
	pressKey(t, v.Actions(), ui.KeyShiftC)
	runGit(t, dir, "checkout", "-q", "main")
	v.load()

	// when
	pressKey(t, v.Actions(), ui.KeyShiftV)

	// then only that commit was picked
	assert.Equal(t, "side one\nmain commit\nbase", strings.TrimSpace(runGit(t, dir, "log", "--format=%s")))
	assert.Equal(t, "one\n", readFile(t, dir, "a.txt"))
}

func TestCommits_ShiftVWithoutAClipboardWarns(t *testing.T) {
	// given a freshly opened commits view
	dir := buildCommitRepo(t, 3)
	t.Chdir(dir)
	v := launchCommits(t)

	// when
	pressKey(t, v.Actions(), ui.KeyShiftV)

	// then nothing ran and the view says why
	assert.Contains(t, flashText(t, v), "No commits copied")
}

func TestCommits_ShiftGRevertsTheSelectedCommit(t *testing.T) {
	// given the cursor on the newest side commit, which rewrote a file
	dir := buildSideRepo(t)
	t.Chdir(dir)
	runGit(t, dir, "checkout", "-q", "side")
	v := launchCommits(t)
	v.GetTable().Select(1, 0)

	// when
	pressKey(t, v.Actions(), ui.KeyShiftG)

	// then git recorded the revert commit on top and the file came back
	assert.Equal(t, `Revert "side two"`, subjectOf(t, dir))
	assert.Equal(t, "one\n", readFile(t, dir, "a.txt"))
}

func TestCommits_ShiftHRunsTheSoftResetOnTheSelectedCommit(t *testing.T) {
	// given the cursor on the commit below the newest one
	dir := buildResetRepo(t)
	t.Chdir(dir)
	v := launchCommits(t)
	v.deps = (&fakeAnswers{confirm: true}).deps()
	v.GetTable().Select(2, 0)
	v.pick = func(string, []string) (int, bool) { return 0, true }

	// when
	pressKey(t, v.Actions(), ui.KeyShiftH)

	// then HEAD moved down and the dropped commit's change is still staged
	assert.Equal(t, "one", subjectOf(t, dir))
	assert.Equal(t, "M  a.txt", porcelain(t, dir), "a soft reset keeps the dropped change in the index")
}

func TestCommits_ShiftHHardDeclineKeepsTheHead(t *testing.T) {
	// given a refused phrase
	dir := buildCommitRepo(t, 4)
	t.Chdir(dir)
	v := launchCommits(t)
	answers := &fakeAnswers{ack: false}
	v.deps = answers.deps()
	head := commitSHA(t, dir, "HEAD")
	v.GetTable().Select(2, 0)
	v.pick = func(string, []string) (int, bool) { return 2, true }

	// when
	pressKey(t, v.Actions(), ui.KeyShiftH)

	// then nothing moved and the phrase git would need was asked for
	assert.Equal(t, head, commitSHA(t, dir, "HEAD"))
	require.Len(t, answers.phrases, 1)
	assert.Equal(t, commitSHA(t, dir, "HEAD~1")[:7], answers.phrases[0])
}

func TestCommits_ShiftHHardToUpstreamAsksForThatRef(t *testing.T) {
	// given
	dir := buildCommitRepo(t, 4)
	t.Chdir(dir)
	v := launchCommits(t)
	answers := &fakeAnswers{ack: false}
	v.deps = answers.deps()
	v.pick = func(string, []string) (int, bool) { return 3, true }

	// when the upstream entry runs
	pressKey(t, v.Actions(), ui.KeyShiftH)

	// then the ack phrase was the upstream ref itself
	require.Len(t, answers.phrases, 1)
	assert.Equal(t, "@{u}", answers.phrases[0])
}

// buildResetRepo lays out three commits that each rewrite one file, so a reset has content to move around.
func buildResetRepo(t *testing.T) string {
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
	writeFile(t, dir, "a.txt", "one\n")
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "commit", "-q", "-m", "one")
	writeFile(t, dir, "a.txt", "two\n")
	runGit(t, dir, "commit", "-q", "-am", "two")

	return dir
}

// buildSideRepo lays out main with a base and one commit, plus a side branch of two commits that rewrite one file.
func buildSideRepo(t *testing.T) string {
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

	return dir
}
