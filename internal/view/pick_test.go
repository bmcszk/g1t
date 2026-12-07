// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/git"
	"github.com/bmcszk/g1t/internal/gitops"
	"github.com/bmcszk/g1t/internal/ui"
)

func TestCommits_CherryPickConflictLandsOnTheStatusView(t *testing.T) {
	// given a side commit that rewrites the very line main already rewrote, and the clipboard holding it
	dir := buildDivergedRecordedRepo(t)
	t.Chdir(dir)
	v := launchCommits(t)
	v.App().SetCherryClip([]string{commitSHA(t, dir, "side")})

	// when the paste runs
	pressKey(t, v.Actions(), ui.KeyShiftV)

	// then the stop is reported and the operation is open for the menu
	assert.Equal(t, "CHERRY-PICK", strings.ToUpper(operationOf(t, dir)))
	assert.Equal(t, "UU README.md", porcelain(t, dir))
}

func TestStatus_RContinueFinishesTheCherryPick(t *testing.T) {
	// given a cherry-pick stopped on a conflict, with the block resolved by the picker
	dir := buildDivergedRecordedRepo(t)
	plantCherryPickConflict(t, dir)
	t.Chdir(dir)
	v := launchStatus(t)
	v.pick = func(string, []string) (int, bool) { return 1, true }
	selectChange(t, v, "unstaged", "README.md")
	press(t, v, ui.KeyR)
	require.Equal(t, "M  README.md", porcelain(t, dir), "the resolution is staged")

	// when the menu's continue runs
	v.pick = func(string, []string) (int, bool) { return 0, true }
	press(t, v, ui.KeyM)

	// then the pick landed and no operation is open
	assert.Equal(t, "side edit", subject(t, dir), "a pick keeps the picked commit's message")
	assert.Equal(t, "side\n", readFile(t, dir, "README.md"))
	assert.Empty(t, porcelain(t, dir))
}

// buildDivergedRecordedRepo lays main and side on the same line, so one pick conflicts.
func buildDivergedRecordedRepo(t *testing.T) string {
	t.Helper()
	dir := buildStatusRepo(t)
	runGit(t, dir, "checkout", "-q", "-b", "side")
	writeFile(t, dir, "README.md", "side\n")
	runGit(t, dir, "commit", "-q", "-am", "side edit")
	runGit(t, dir, "checkout", "-q", "main")
	writeFile(t, dir, "README.md", "main\n")
	runGit(t, dir, "commit", "-q", "-am", "main edit")

	return dir
}

// plantCherryPickConflict starts a cherry-pick that stops on the conflicting side commit.
func plantCherryPickConflict(t *testing.T, dir string) {
	t.Helper()
	require.Error(t, execGit(t, dir, "cherry-pick", commitSHA(t, dir, "side")))
}

// operationOf reports the operation in progress, or an empty kind when the worktree stands idle.
func operationOf(t *testing.T, dir string) string {
	t.Helper()
	state, ok, err := gitops.New(git.Repo{Path: dir}, gitops.Deps{}).InProgress(t.Context())
	require.NoError(t, err)
	if !ok {
		return ""
	}

	return string(state.Kind)
}
