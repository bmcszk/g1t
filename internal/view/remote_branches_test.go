// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/ui"
	"github.com/bmcszk/g1t/internal/view/cmd"
)

func TestRemoteBranches_ListsTheBranchesOfOneRemote(t *testing.T) {
	// given
	dir, _ := buildTwinRepo(t)
	t.Chdir(dir)

	// when
	v := launchRemoteBranches(t)

	// then
	title := v.GetTable().GetTitle()
	assert.Contains(t, title, "git/remote-branches(")
	assert.Contains(t, title, "origin")
	assert.Equal(t, []string{"feature", "main", "topic"}, drillBranchNames(t, v))
	assert.Equal(t, "remote", remoteBranchCells(t, v, "topic")[0])
}

func TestRemoteBranches_IsReachableByItsAddress(t *testing.T) {
	// given
	dir, _ := buildTwinRepo(t)
	t.Chdir(dir)
	a := newViewApp(t)

	// when
	require.NoError(t, a.command.run(cmd.NewInterpreter(remoteBranchesShortCmd+" origin"), "", true, true))

	// then
	v, ok := a.Content.Current().(*RemoteBranches)
	require.True(t, ok)
	assert.Equal(t, "origin", v.remote)
	assert.Equal(t, []string{"feature", "main", "topic"}, drillBranchNames(t, v))
}

func TestRemoteBranches_ShowsTheDivergenceOfTheLocalTwin(t *testing.T) {
	// given
	dir, _ := buildTwinRepo(t)
	t.Chdir(dir)

	// when
	v := launchRemoteBranches(t)

	// then the fixture's topic branch is one commit ahead of origin/topic
	topic := remoteBranchCells(t, v, "topic")
	assert.Equal(t, "topic", topic[2], "the tracking local branch reads as the row's upstream")
	assert.Equal(t, "1", topic[3])
	assert.Equal(t, "0", topic[4])
	assert.Equal(t, "* main", remoteBranchCells(t, v, "main")[1], "the checked-out twin carries the head marker")
}

func TestRemoteBranches_SpaceChecksTheRemoteBranchOut(t *testing.T) {
	// given a remote branch no local branch tracks
	dir, _ := buildTwinRepo(t)
	t.Chdir(dir)
	v := launchRemoteBranches(t)
	selectRemoteBranch(t, v, "feature")

	// when
	pressKey(t, v.Actions(), ui.KeySpace)

	// then
	assert.Equal(t, "feature", currentBranch(t, dir))
	assert.Equal(t, "origin/feature", upstreamOf(t, dir, "feature"))
	assert.Contains(t, drillBranchNames(t, v), "feature")
}

func TestRemoteBranches_SpaceOnATrackedBranchFlashesGitsRefusal(t *testing.T) {
	// given a remote branch whose local twin exists
	dir, _ := buildTwinRepo(t)
	t.Chdir(dir)
	v := launchRemoteBranches(t)
	selectRemoteBranch(t, v, "topic")

	// when
	pressKey(t, v.Actions(), ui.KeySpace)

	// then
	assert.Equal(t, "main", currentBranch(t, dir))
	assert.Contains(t, flashText(t, v), "already exists", "git's own refusal surfaces verbatim")
}

func TestRemoteBranches_FetchesTheRemote(t *testing.T) {
	// given a branch the remote gained after the clone
	dir, bare := buildTwinRepo(t)
	t.Chdir(dir)
	runGit(t, bare, "branch", "second", headOf(t, dir))
	v := launchRemoteBranches(t)
	v.deps = (&fakeAnswers{confirm: true}).deps()

	// when
	pressKey(t, v.Actions(), ui.KeyF)

	// then
	assert.Contains(t, remoteBranchesOf(t, dir), "origin/second")
	assert.Contains(t, drillBranchNames(t, v), "second")
}

func TestRemoteBranches_PruneNeedsThePhrase(t *testing.T) {
	// given a stale tracking branch and a declined ack
	dir, bare := buildTwinRepo(t)
	t.Chdir(dir)
	runGit(t, bare, "branch", "-D", "topic")
	v := launchRemoteBranches(t)
	answers := &fakeAnswers{ack: false}
	v.deps = answers.deps()

	// when
	pressKey(t, v.Actions(), ui.KeyShiftD)

	// then
	assert.Contains(t, remoteBranchesOf(t, dir), "origin/topic")
	assert.Equal(t, []string{"prune"}, answers.phrases)
}

func TestRemoteBranches_PruneFlashesThatItCannotBeUndone(t *testing.T) {
	// given
	dir, bare := buildTwinRepo(t)
	t.Chdir(dir)
	runGit(t, bare, "branch", "-D", "topic")
	v := launchRemoteBranches(t)
	v.deps = (&fakeAnswers{ack: true}).deps()

	// when
	pressKey(t, v.Actions(), ui.KeyShiftD)

	// then
	assert.NotContains(t, remoteBranchesOf(t, dir), "origin/topic")
	assert.NotContains(t, drillBranchNames(t, v), "topic")
	assert.Equal(t, "Pruned origin; not undoable", flashText(t, v))
}

func TestRemoteBranches_USetsTheCurrentBranchesUpstream(t *testing.T) {
	// given main checked out and the cursor on origin/topic
	dir, _ := buildTwinRepo(t)
	t.Chdir(dir)
	v := launchRemoteBranches(t)
	selectRemoteBranch(t, v, "topic")

	// when
	pressKey(t, v.Actions(), ui.KeyU)

	// then
	assert.Equal(t, "origin/topic", upstreamOf(t, dir, "main"))
}

func TestRemoteBranches_XOpensTheSameFullRowAsEnter(t *testing.T) {
	// given
	dir, _ := buildTwinRepo(t)
	t.Chdir(dir)
	a := newViewApp(t)
	v, ok := NewRemoteBranches(remoteBranchesCmd).(*RemoteBranches)
	require.True(t, ok)
	v.SetInstance("origin")
	require.NoError(t, a.inject(v, true))
	selectRemoteBranch(t, v, "topic")

	// when
	pressKey(t, v.Actions(), ui.KeyX)

	// then
	d, ok := a.Content.Current().(*Details)
	require.True(t, ok, "x is the clipping views' expand key, and the drill honors it too")
	assert.Contains(t, expandText(d).GetText(true), "branch      origin/topic")
}

func TestRemoteBranches_EnterOpensTheFullRow(t *testing.T) {
	// given
	dir, _ := buildTwinRepo(t)
	t.Chdir(dir)
	a := newViewApp(t)
	v, ok := NewRemoteBranches(remoteBranchesCmd).(*RemoteBranches)
	require.True(t, ok)
	v.SetInstance("origin")
	require.NoError(t, a.inject(v, true))
	selectRemoteBranch(t, v, "topic")

	// when
	pressKey(t, v.Actions(), tcell.KeyEnter)

	// then
	d, ok := a.Content.Current().(*Details)
	require.True(t, ok, "a drill row opens in full")
	body := expandText(d).GetText(true)
	assert.Contains(t, body, "branch      origin/topic")
	assert.Contains(t, body, "local twin  topic (ahead 1, behind 0)")
}

// buildTwinRepo lays out a worktree whose topic branch tracks origin/topic and is one commit ahead of it, plus a
// remote-only feature branch no local branch tracks.
func buildTwinRepo(t *testing.T) (dir, bare string) {
	t.Helper()
	dir, bare = buildRefsRepo(t)
	runGit(t, dir, "push", "-q", "origin", "main:feature")
	runGit(t, dir, "fetch", "-q", "origin")
	runGit(t, dir, "checkout", "-q", "-b", "topic", "--track", "origin/topic")
	writeFile(t, dir, "topic.txt", "topic\n")
	runGit(t, dir, "add", "topic.txt")
	runGit(t, dir, "commit", "-q", "-m", "topic work")
	runGit(t, dir, "checkout", "-q", "main")

	return dir, bare
}

func launchRemoteBranches(t *testing.T) *RemoteBranches {
	t.Helper()
	v, ok := NewRemoteBranches(remoteBranchesCmd).(*RemoteBranches)
	require.True(t, ok)
	v.SetInstance("origin")
	require.NoError(t, newViewApp(t).inject(v, true))

	return v
}

func drillBranchNames(t *testing.T, v *RemoteBranches) []string {
	t.Helper()
	names := make([]string, 0, v.GetTable().GetRowCount())
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		names = append(names, strings.TrimPrefix(strings.TrimSpace(v.GetTable().GetCell(row, 1).Text), "* "))
	}

	return names
}

func selectRemoteBranch(t *testing.T, v *RemoteBranches, name string) {
	t.Helper()
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		cell := strings.TrimSpace(v.GetTable().GetCell(row, 1).Text)
		if cell != name && cell != "* "+name {
			continue
		}
		v.GetTable().Select(row, 0)

		return
	}
	require.FailNowf(t, "remote branch row not found", "name %q", name)
}

func remoteBranchCells(t *testing.T, v *RemoteBranches, name string) []string {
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
	require.FailNowf(t, "remote branch row not found", "name %q", name)

	return nil
}

func TestRemoteBranches_PPushesTheCurrentBranch(t *testing.T) {
	// given main one commit ahead of origin/main
	dir, _ := buildTwinRepo(t)
	writeFile(t, dir, "second.txt", "second\n")
	runGit(t, dir, "add", "second.txt")
	runGit(t, dir, "commit", "-q", "-m", "second")
	t.Chdir(dir)
	v := launchRemoteBranches(t)

	// when P pushes
	pressKey(t, v.Actions(), ui.KeyShiftP)

	// then origin/main carries the tip and the flash reports it
	assert.Equal(t, headOf(t, dir), remoteHeadOf(t, dir, "main"))
	assert.Contains(t, flashText(t, v), "Pushed")
}

func TestRemoteBranches_pPullBringsTheRemoteCommit(t *testing.T) {
	// given origin/main moved ahead by the other clone
	dir, bare := buildTwinRepo(t)
	pushed := pushRemoteCommit(t, bare, "main", "remote.txt", "remote\n", "remote work")
	t.Chdir(dir)
	v := launchRemoteBranches(t)
	require.NotEqual(t, pushed, headOf(t, dir))

	// when p pulls
	pressKey(t, v.Actions(), ui.KeyP)

	// then the current branch holds the remote tip and the flash reports it
	assert.Equal(t, pushed, headOf(t, dir))
	assert.Contains(t, flashText(t, v), "Pulled")
}

func TestRemoteBranches_PWithoutUpstreamPromptsAndSetsIt(t *testing.T) {
	// given a local branch with no upstream and a commit of its own
	dir, _ := buildTwinRepo(t)
	runGit(t, dir, "checkout", "-q", "dev")
	writeFile(t, dir, "dev.txt", "dev\n")
	runGit(t, dir, "add", "dev.txt")
	runGit(t, dir, "commit", "-q", "-m", "dev work")
	t.Chdir(dir)
	v := launchRemoteBranches(t)
	v.pick = func(title string, options []string) (int, bool) {
		assert.Equal(t, "Set upstream", title)

		return indexOf(t, options, "origin/topic"), true
	}

	// when P runs without an upstream
	pressKey(t, v.Actions(), ui.KeyShiftP)

	// then the picked upstream was set and the push proceeded
	assert.Equal(t, "origin/topic", upstreamOf(t, dir, "dev"))
	assert.Contains(t, runGit(t, dir, "ls-remote", "origin", "topic"), headOf(t, dir))
	assert.Contains(t, flashText(t, v), "Pushed")
}
