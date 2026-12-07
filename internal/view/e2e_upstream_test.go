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
	"github.com/bmcszk/g1t/internal/ui"
)

func TestRecorded_UpstreamDrillChecksTheRemoteBranchOut(t *testing.T) {
	// given a session in a clone whose bare origin carries topic and no local branch tracks it
	work, _ := buildDrillRepo(t)
	t.Chdir(work)
	pinProgramGitEnv(t)
	e := newRecordedApp(t)

	// when the remotes view drills into origin and space checks its topic branch out
	e.Command(remotesShortCmd)
	e.awaitView(string(remotesCmd))
	e.awaitRows(2)
	e.Run(keyEvent(tcell.KeyEnter))
	e.awaitView(string(remoteBranchesCmd))
	awaitRowNamed(e, "topic")
	e.Run(runeEvent(ui.KeySpace))
	awaitRecorded(e, gitops.OpCheckoutTracking)

	// then the worktree stands on the new local branch and it tracks the remote one
	e.await("the local twin", func() bool { return tryRevParse(e.t, work, "refs/heads/topic") != "" })
	assert.Equal(e.t, "topic", strings.TrimSpace(runGit(e.t, work, "symbolic-ref", "--short", "HEAD")))
	assert.Equal(e.t, "origin/topic", strings.TrimSpace(runGit(e.t, work, "rev-parse", "--abbrev-ref", "topic@{upstream}")))

	// and the branches view the reader lands on lists it, HEAD marker included
	e.Command(branchesShortCmd)
	e.awaitView(string(branchesCmd))
	awaitRowNamed(e, "topic")
	assert.Equal(e.t, "topic", e.selection().Item)
	e.expectScreen("* topic")
}

// buildDrillRepo lays out a worktree pushed to a bare origin that carries a second branch, which the worktree only
// knows as a tracking ref.
func buildDrillRepo(t *testing.T) (work, bare string) {
	t.Helper()
	root := t.TempDir()
	work, bare = filepath.Join(root, "work"), filepath.Join(root, "origin.git")

	runGit(t, root, "init", "-q", "--bare", bare)
	runGit(t, bare, "symbolic-ref", "HEAD", "refs/heads/main")
	require.NoError(t, os.MkdirAll(work, 0o750))
	runGit(t, work, "init", "-q")
	runGit(t, work, "symbolic-ref", "HEAD", "refs/heads/main")
	programIdentity(t, work)
	writeFile(t, work, "README.md", "base\n")
	runGit(t, work, "add", "README.md")
	runGit(t, work, "commit", "-q", "-m", "base")
	runGit(t, work, "remote", "add", "origin", bare)
	runGit(t, work, "push", "-q", "-u", "origin", "main")
	runGit(t, work, "push", "-q", "origin", "main:topic")
	runGit(t, work, "fetch", "-q", "origin")

	return work, bare
}
