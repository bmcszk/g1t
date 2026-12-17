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

	"github.com/bmcszk/g1t/internal/icons"
	"github.com/bmcszk/g1t/internal/ui"
)

func TestBranches_ListsTheLocalAndRemoteSections(t *testing.T) {
	// given
	dir, _ := buildRefsRepo(t)
	t.Chdir(dir)
	v := launchBranches(t)

	// when
	dev := branchCells(t, v, "dev")
	main := branchCells(t, v, "main")
	remote := branchCells(t, v, "origin/topic")

	// then
	assert.Equal(t, "local", dev[0])
	assert.Equal(t, "dev", dev[1])
	assert.Equal(t, "remote", remote[0])
	assert.Equal(t, "origin/topic", remote[1])
	assert.Equal(t, "* main", main[1], "the checked-out branch carries the head marker")
}

func TestBranches_HeaderCarriesTheDirtyCount(t *testing.T) {
	// given
	dir, _ := buildRefsRepo(t)
	writeFile(t, dir, "README.md", "changed\n")
	t.Chdir(dir)

	// when
	v := launchBranches(t)

	// then
	assert.Contains(t, v.GetTable().GetTitle(), icons.Glyph(icons.Dirty, true)+"1")
}

func TestBranches_SpaceChecksOutTheSelectedBranch(t *testing.T) {
	// given
	dir, _ := buildRefsRepo(t)
	t.Chdir(dir)
	v := launchBranches(t)
	selectBranch(t, v, "dev")

	// when
	pressKey(t, v.Actions(), ui.KeySpace)

	// then
	assert.Equal(t, "dev", currentBranch(t, dir))
}

func TestBranches_SpaceOnARemoteRowChecksOutTheLocalTwin(t *testing.T) {
	// given a remote branch no local branch tracks
	dir, _ := buildRefsRepo(t)
	t.Chdir(dir)
	runGit(t, dir, "push", "-q", "origin", "main:feature")
	runGit(t, dir, "fetch", "-q", "origin")
	v := launchBranches(t)
	selectBranch(t, v, "origin/feature")

	// when
	pressKey(t, v.Actions(), ui.KeySpace)

	// then
	assert.Equal(t, "feature", currentBranch(t, dir))
	assert.Equal(t, "origin/feature", upstreamOf(t, dir, "feature"))
	assert.Contains(t, localBranchesOf(t, dir), "feature")
}

func TestBranches_SpaceOnTheCurrentBranchFlashesTheRefusal(t *testing.T) {
	// given
	dir, _ := buildRefsRepo(t)
	t.Chdir(dir)
	v := launchBranches(t)
	selectBranch(t, v, "main")

	// when
	pressKey(t, v.Actions(), ui.KeySpace)

	// then
	assert.Equal(t, "main", currentBranch(t, dir))
	assert.Contains(t, flashText(t, v), "already on that branch")
}

func TestBranches_NCreatesThePromptedBranch(t *testing.T) {
	// given
	dir, _ := buildRefsRepo(t)
	t.Chdir(dir)
	v := launchBranches(t)
	v.prompt = func(title, label string) (string, bool) {
		assert.Equal(t, "New branch", title)
		assert.Equal(t, "name", label)

		return "topic", true
	}

	// when
	pressKey(t, v.Actions(), ui.KeyN)

	// then
	assert.Contains(t, branchesOf(t, dir), "topic")
	assert.Equal(t, "topic", branchCells(t, v, "topic")[1])
}

func TestBranches_NWithoutANameKeepsTheBranches(t *testing.T) {
	// given
	dir, _ := buildRefsRepo(t)
	t.Chdir(dir)
	v := launchBranches(t)
	v.prompt = func(string, string) (string, bool) { return "", false }

	// when
	pressKey(t, v.Actions(), ui.KeyN)

	// then
	assert.Equal(t, []string{"dev", "main"}, localBranchesOf(t, dir))
}

func TestBranches_DeleteAsksAndRemovesTheBranch(t *testing.T) {
	// given
	dir, _ := buildRefsRepo(t)
	t.Chdir(dir)
	v := launchBranches(t)
	answers := &fakeAnswers{confirm: true}
	v.deps = answers.deps()
	selectBranch(t, v, "dev")

	// when
	pressKey(t, v.Actions(), ui.KeyShiftD)

	// then
	assert.NotContains(t, localBranchesOf(t, dir), "dev")
	assert.Equal(t, []string{"Delete branch"}, answers.titles)
}

func TestBranches_DeleteDeclinedKeepsTheBranch(t *testing.T) {
	// given
	dir, _ := buildRefsRepo(t)
	t.Chdir(dir)
	v := launchBranches(t)
	v.deps = (&fakeAnswers{confirm: false}).deps()
	selectBranch(t, v, "dev")

	// when
	pressKey(t, v.Actions(), ui.KeyShiftD)

	// then
	assert.Contains(t, localBranchesOf(t, dir), "dev")
}

func TestBranches_DeleteTheHeadBranchIsRefusedByTheOpsLayer(t *testing.T) {
	// given
	dir, _ := buildRefsRepo(t)
	t.Chdir(dir)
	v := launchBranches(t)
	answers := &fakeAnswers{confirm: true}
	v.deps = answers.deps()
	selectBranch(t, v, "main")

	// when
	pressKey(t, v.Actions(), ui.KeyShiftD)

	// then
	assert.Contains(t, localBranchesOf(t, dir), "main")
	assert.Empty(t, answers.titles, "the ops layer refuses before it asks")
	assert.Contains(t, flashText(t, v), "refusing to delete the checked-out branch")
}

func TestBranches_DeleteRemoteBranchNeedsThePhrase(t *testing.T) {
	// given
	dir, _ := buildRefsRepo(t)
	t.Chdir(dir)
	v := launchBranches(t)
	answers := &fakeAnswers{ack: false}
	v.deps = answers.deps()
	selectBranch(t, v, "origin/topic")

	// when
	pressKey(t, v.Actions(), ui.KeyShiftD)

	// then
	assert.Contains(t, remoteBranchesOf(t, dir), "origin/topic")
	assert.Equal(t, []string{"origin/topic"}, answers.phrases)
}

func TestBranches_DeleteRemoteBranchRemovesItWhenAcked(t *testing.T) {
	// given
	dir, bare := buildRefsRepo(t)
	t.Chdir(dir)
	v := launchBranches(t)
	v.deps = (&fakeAnswers{ack: true}).deps()
	selectBranch(t, v, "origin/topic")

	// when
	pressKey(t, v.Actions(), ui.KeyShiftD)

	// then
	assert.NotContains(t, runGit(t, bare, "branch", "--format=%(refname:short)"), "topic")
	assert.NotContains(t, remoteBranchesOf(t, dir), "origin/topic")
}

func TestBranches_RRenamesTheSelectedBranchToThePromptedName(t *testing.T) {
	// given
	dir, _ := buildRefsRepo(t)
	t.Chdir(dir)
	v := launchBranches(t)
	v.prompt = func(title, label string) (string, bool) {
		assert.Equal(t, "Rename branch", title)
		assert.Equal(t, "new name", label)

		return "renamed", true
	}
	selectBranch(t, v, "dev")

	// when
	pressKey(t, v.Actions(), ui.KeyShiftR)

	// then
	assert.Equal(t, []string{"main", "renamed"}, localBranchesOf(t, dir))
	assert.Equal(t, "renamed", branchCells(t, v, "renamed")[1])
}

func TestBranches_USetsTheUpstreamPickedFromTheRemoteBranches(t *testing.T) {
	// given
	dir, _ := buildRefsRepo(t)
	t.Chdir(dir)
	v := launchBranches(t)
	var offered []string
	v.pick = func(title string, options []string) (int, bool) {
		assert.Equal(t, "Set upstream", title)
		offered = options

		return 1, true
	}
	selectBranch(t, v, "dev")

	// when
	pressKey(t, v.Actions(), ui.KeyU)

	// then
	assert.Equal(t, []string{"origin/main", "origin/topic"}, offered)
	assert.Equal(t, "origin/topic", upstreamOf(t, dir, "dev"))
}

func TestBranches_UOnARemoteRowIsRefused(t *testing.T) {
	// given
	dir, _ := buildRefsRepo(t)
	t.Chdir(dir)
	v := launchBranches(t)
	v.pick = func(string, []string) (int, bool) {
		require.FailNow(t, "a remote row must not open the picker")

		return 0, false
	}
	selectBranch(t, v, "origin/main")

	// when
	pressKey(t, v.Actions(), ui.KeyU)

	// then
	assert.Contains(t, flashText(t, v), "not a local branch")
}

// ----------------------------------------------------------------------------
// Helpers...

func launchBranches(t *testing.T) *Branches {
	t.Helper()
	v, ok := NewBranches(branchesCmd).(*Branches)
	require.True(t, ok)
	require.NoError(t, newViewApp(t).inject(v, true))

	return v
}

// buildRefsRepo lays out a worktree with a local-only branch and a bare origin carrying main and topic.
func buildRefsRepo(t *testing.T) (dir, bare string) {
	t.Helper()
	root := t.TempDir()
	bare = filepath.Join(root, "origin.git")
	dir = filepath.Join(root, "work")
	runGit(t, root, "init", "-q", "--bare", bare)
	runGit(t, bare, "symbolic-ref", "HEAD", "refs/heads/main")
	require.NoError(t, os.MkdirAll(dir, 0o750))
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "symbolic-ref", "HEAD", "refs/heads/main")
	runGit(t, dir, "config", "user.name", "G1t Test")
	runGit(t, dir, "config", "user.email", "test@example.com")
	runGit(t, dir, "config", "commit.gpgsign", "false")
	writeFile(t, dir, "README.md", "base\n")
	runGit(t, dir, "add", "README.md")
	runGit(t, dir, "commit", "-q", "-m", "base")
	runGit(t, dir, "branch", "dev")
	runGit(t, dir, "remote", "add", "origin", bare)
	runGit(t, dir, "push", "-q", "-u", "origin", "main")
	runGit(t, dir, "push", "-q", "origin", "main:topic")
	runGit(t, dir, "fetch", "-q", "origin")

	return dir, bare
}

func selectBranch(t *testing.T, v *Branches, name string) {
	t.Helper()
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		cell := strings.TrimSpace(v.GetTable().GetCell(row, 1).Text)
		if cell != name && cell != "* "+name {
			continue
		}
		v.GetTable().Select(row, 0)

		return
	}
	require.FailNowf(t, "branch row not found", "name %q", name)
}

func branchCells(t *testing.T, v *Branches, name string) []string {
	t.Helper()
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		fields := make([]string, 0, 6)
		for col := range 6 {
			fields = append(fields, strings.TrimSpace(v.GetTable().GetCell(row, col).Text))
		}
		if fields[1] == name || fields[1] == "* "+name {
			return fields
		}
	}
	require.FailNowf(t, "branch row not found", "name %q", name)

	return nil
}

func pressKey(t *testing.T, aa *ui.KeyActions, key tcell.Key) {
	t.Helper()
	action, ok := aa.Get(key)
	require.Truef(t, ok, "no binding for key %v", key)
	action.Action(tcell.NewEventKey(tcell.KeyRune, rune(key), tcell.ModNone))
}

func flashText(t *testing.T, v ResourceViewer) string {
	t.Helper()

	return v.App().Flash().Last().Text
}

func branchesOf(t *testing.T, dir string) string {
	t.Helper()

	return runGit(t, dir, "branch", "--format=%(refname:short)")
}

func localBranchesOf(t *testing.T, dir string) []string {
	t.Helper()

	return strings.Fields(branchesOf(t, dir))
}

func remoteBranchesOf(t *testing.T, dir string) []string {
	t.Helper()

	return strings.Fields(runGit(t, dir, "branch", "-r", "--format=%(refname:short)"))
}

func currentBranch(t *testing.T, dir string) string {
	t.Helper()

	return strings.TrimSpace(runGit(t, dir, "symbolic-ref", "--short", "HEAD"))
}

func upstreamOf(t *testing.T, dir, branch string) string {
	t.Helper()

	return strings.TrimSpace(runGit(t, dir, "rev-parse", "--abbrev-ref", branch+"@{upstream}"))
}

func headOf(t *testing.T, dir string) string {
	t.Helper()

	return strings.TrimSpace(runGit(t, dir, "rev-parse", "HEAD"))
}

func TestBranches_PPushesTheCurrentBranch(t *testing.T) {
	// given a main branch one commit ahead of origin/main
	dir, _ := buildRefsRepo(t)
	writeFile(t, dir, "second.txt", "second\n")
	runGit(t, dir, "add", "second.txt")
	runGit(t, dir, "commit", "-q", "-m", "second")
	t.Chdir(dir)
	v := launchBranches(t)

	// when P pushes
	pressKey(t, v.Actions(), ui.KeyShiftP)

	// then origin/main moved to the local tip and the flash reports it
	assert.Equal(t, headOf(t, dir), remoteHeadOf(t, dir, "main"))
	assert.Contains(t, flashText(t, v), "Pushed")
}

func TestBranches_pPullBringsTheRemoteCommit(t *testing.T) {
	// given origin/main moved ahead by the other clone
	dir, bare := buildRefsRepo(t)
	pushed := pushRemoteCommit(t, bare, "main", "remote.txt", "remote\n", "remote work")
	t.Chdir(dir)
	v := launchBranches(t)
	require.NotEqual(t, pushed, headOf(t, dir))

	// when p pulls
	pressKey(t, v.Actions(), ui.KeyP)

	// then the current branch holds the remote tip and the flash reports it
	assert.Equal(t, pushed, headOf(t, dir))
	assert.Contains(t, flashText(t, v), "Pulled")
}

func TestBranches_pWithoutUpstreamPromptsAndSetsIt(t *testing.T) {
	// given a local branch with no upstream and a remote branch ahead of it
	dir, bare := buildRefsRepo(t)
	runGit(t, dir, "checkout", "-q", "dev")
	branchTip := pushRemoteCommitOn(t, bare, "main", "topic", "remote.txt", "remote\n", "remote work")
	t.Chdir(dir)
	v := launchBranches(t)
	v.pick = func(title string, options []string) (int, bool) {
		assert.Equal(t, "Set upstream", title)

		return indexOf(t, options, "origin/topic"), true
	}

	// when p runs without an upstream
	pressKey(t, v.Actions(), ui.KeyP)

	// then the picked upstream was set on the branch and the pull proceeded
	assert.Equal(t, "origin/topic", upstreamOf(t, dir, "dev"))
	assert.Equal(t, branchTip, headOf(t, dir))
	assert.Contains(t, flashText(t, v), "Pulled")
}
