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
)

func TestRemotes_ListsTheRemotesWithTheirBranches(t *testing.T) {
	// given
	dir, bare := buildRefsRepo(t)
	t.Chdir(dir)

	// when
	v := launchRemotes(t)

	// then
	row := remoteCells(t, v, "origin")
	assert.Equal(t, "origin", row[0])
	assert.Equal(t, bare, row[1])
	assert.Equal(t, bare, row[2])
	assert.Equal(t, "main, topic", row[3])
}

func TestRemotes_EnterBrowsesTheBranchesOfTheRemote(t *testing.T) {
	// given
	dir, _ := buildRefsRepo(t)
	t.Chdir(dir)
	v := launchRemotes(t)
	selectRemote(t, v)

	// when
	pressKey(t, v.Actions(), tcell.KeyEnter)

	// then
	drill, ok := v.App().Content.Current().(*RemoteBranches)
	require.True(t, ok, "enter on a remote pushes its branches")
	assert.Contains(t, drill.GetTable().GetTitle(), "git/remote-branches(")
	assert.Equal(t, "origin", drill.remote)
	assert.Equal(t, []string{"main", "topic"}, drillBranchNames(t, drill))
}

func TestRemotes_FetchDeclinedLeavesTheTrackingRefs(t *testing.T) {
	// given
	dir, bare := buildRefsRepo(t)
	t.Chdir(dir)
	runGit(t, bare, "branch", "second", headOf(t, dir))
	v := launchRemotes(t)
	answers := &fakeAnswers{confirm: false}
	v.deps = answers.deps()
	selectRemote(t, v)

	// when
	pressKey(t, v.Actions(), ui.KeyF)

	// then
	assert.NotContains(t, remoteBranchesOf(t, dir), "origin/second")
	assert.Equal(t, []string{"Fetch remote"}, answers.titles)
}

func TestRemotes_FetchPicksUpTheNewRemoteBranch(t *testing.T) {
	// given
	dir, bare := buildRefsRepo(t)
	t.Chdir(dir)
	runGit(t, bare, "branch", "second", headOf(t, dir))
	v := launchRemotes(t)
	v.deps = (&fakeAnswers{confirm: true}).deps()
	selectRemote(t, v)

	// when
	pressKey(t, v.Actions(), ui.KeyF)

	// then
	assert.Contains(t, remoteBranchesOf(t, dir), "origin/second")
	assert.Contains(t, remoteCells(t, v, "origin")[3], "second")
}

func TestRemotes_PushSendsTheCurrentBranch(t *testing.T) {
	// given
	dir, _ := buildRefsRepo(t)
	t.Chdir(dir)
	writeFile(t, dir, "README.md", "second\n")
	runGit(t, dir, "commit", "-q", "-am", "second")
	v := launchRemotes(t)
	v.deps = (&fakeAnswers{confirm: true}).deps()
	selectRemote(t, v)

	// when
	pressKey(t, v.Actions(), ui.KeyP)

	// then
	assert.Equal(t, headOf(t, dir), remoteHeadOfMain(t, dir))
}

func TestRemotes_PushDeclinedLeavesTheRemote(t *testing.T) {
	// given
	dir, _ := buildRefsRepo(t)
	t.Chdir(dir)
	published := remoteHeadOfMain(t, dir)
	writeFile(t, dir, "README.md", "second\n")
	runGit(t, dir, "commit", "-q", "-am", "second")
	v := launchRemotes(t)
	answers := &fakeAnswers{confirm: false}
	v.deps = answers.deps()
	selectRemote(t, v)

	// when
	pressKey(t, v.Actions(), ui.KeyP)

	// then
	assert.Equal(t, published, remoteHeadOfMain(t, dir))
	assert.Equal(t, []string{"Push branch"}, answers.titles)
}

func TestRemotes_PruneDropsStaleTrackingBranches(t *testing.T) {
	// given
	dir, bare := buildRefsRepo(t)
	t.Chdir(dir)
	runGit(t, bare, "branch", "-D", "topic")
	v := launchRemotes(t)
	v.deps = (&fakeAnswers{ack: true}).deps()
	selectRemote(t, v)

	// when
	pressKey(t, v.Actions(), ui.KeyShiftF)

	// then
	assert.NotContains(t, remoteBranchesOf(t, dir), "origin/topic")
	assert.NotContains(t, remoteCells(t, v, "origin")[3], "topic")
}

func TestRemotes_PruneDeclinedKeepsTheTrackingBranches(t *testing.T) {
	// given
	dir, bare := buildRefsRepo(t)
	t.Chdir(dir)
	runGit(t, bare, "branch", "-D", "topic")
	v := launchRemotes(t)
	answers := &fakeAnswers{ack: false}
	v.deps = answers.deps()
	selectRemote(t, v)

	// when
	pressKey(t, v.Actions(), ui.KeyShiftF)

	// then
	assert.Contains(t, remoteBranchesOf(t, dir), "origin/topic")
	assert.Equal(t, []string{"prune"}, answers.phrases, "prune needs the phrase typed back")
}

// ----------------------------------------------------------------------------
// Helpers...

func launchRemotes(t *testing.T) *Remotes {
	t.Helper()
	v, ok := NewRemotes(remotesCmd).(*Remotes)
	require.True(t, ok)
	require.NoError(t, newViewApp(t).inject(v, true))

	return v
}

// selectRemote puts the cursor on the fixture's only remote, origin.
func selectRemote(t *testing.T, v *Remotes) {
	t.Helper()
	v.GetTable().Select(1, 0)
	require.Equal(t, "origin", strings.TrimSpace(v.GetTable().GetCell(1, 0).Text))
}

func remoteCells(t *testing.T, v *Remotes, name string) []string {
	t.Helper()
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		fields := make([]string, 0, 4)
		for col := range 4 {
			fields = append(fields, strings.TrimSpace(v.GetTable().GetCell(row, col).Text))
		}
		if fields[0] == name {
			return fields
		}
	}
	require.FailNowf(t, "remote row not found", "name %q", name)

	return nil
}

// remoteHeadOfMain reads the bare origin's main, the only branch the fixture publishes.
func remoteHeadOfMain(t *testing.T, dir string) string {
	t.Helper()
	fields := strings.Fields(runGit(t, dir, "ls-remote", "origin", "main"))
	if len(fields) == 0 {
		return ""
	}

	return fields[0]
}
