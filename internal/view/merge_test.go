// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/ui"
)

func TestBranches_ShiftMMergesTheSelectedBranch(t *testing.T) {
	// given a branch one commit ahead of main
	dir := buildFeatureRepo(t, false)
	t.Chdir(dir)
	v := launchBranches(t)
	selectBranch(t, v, "feature")
	feature := commitSHA(t, dir, "feature")
	v.pick = func(string, []string) (int, bool) { return 0, true }

	// when
	pressKey(t, v.Actions(), ui.KeyShiftM)

	// then main fast-forwarded onto the branch and its file came along
	assert.Equal(t, feature, commitSHA(t, dir, "HEAD"))
	assert.Equal(t, "feature\n", readFile(t, dir, "f.txt"))
}

func TestBranches_ShiftMSquashLeavesTheChangesStaged(t *testing.T) {
	// given
	dir := buildFeatureRepo(t, false)
	t.Chdir(dir)
	base := commitSHA(t, dir, "HEAD")
	v := launchBranches(t)
	selectBranch(t, v, "feature")
	v.pick = func(string, []string) (int, bool) { return 1, true }

	// when
	pressKey(t, v.Actions(), ui.KeyShiftM)

	// then HEAD stayed and the branch's change sits in the index
	assert.Equal(t, base, commitSHA(t, dir, "HEAD"))
	assert.Equal(t, "A  f.txt", porcelain(t, dir))
}

func TestBranches_ShiftMFFOnlyRefusesADivergedBranch(t *testing.T) {
	// given a diverged branch and main
	dir := buildFeatureRepo(t, true)
	t.Chdir(dir)
	head := commitSHA(t, dir, "HEAD")
	v := launchBranches(t)
	selectBranch(t, v, "feature")
	v.pick = func(string, []string) (int, bool) { return 3, true }

	// when
	pressKey(t, v.Actions(), ui.KeyShiftM)

	// then git refused, the view says why, and nothing moved
	assert.Contains(t, flashText(t, v), "fast-forward")
	assert.Equal(t, head, commitSHA(t, dir, "HEAD"))
	assert.Empty(t, porcelain(t, dir))
}

func TestStatus_RResolvesThePlantedConflictWithThePickedSide(t *testing.T) {
	// given a merge stopped on a conflict, and the picker answering with the merged branch's side
	dir := buildStatusRepo(t)
	plantMergeConflict(t, dir)
	t.Chdir(dir)
	v := launchStatus(t)
	v.pick = func(string, []string) (int, bool) { return 1, true }
	selectChange(t, v, "unstaged", "README.md")

	// when
	press(t, v, ui.KeyR)

	// then the file holds that side and the index carries it
	assert.Equal(t, "side\n", readFile(t, dir, "README.md"))
	assert.Equal(t, "M  README.md", porcelain(t, dir))
}

func TestStatus_ShiftRUndoesTheResolution(t *testing.T) {
	// given a conflict resolved through the picker
	dir := buildStatusRepo(t)
	plantMergeConflict(t, dir)
	t.Chdir(dir)
	v := launchStatus(t)
	v.pick = func(string, []string) (int, bool) { return 1, true }
	selectChange(t, v, "unstaged", "README.md")
	press(t, v, ui.KeyR)
	require.Equal(t, "M  README.md", porcelain(t, dir))
	selectChange(t, v, "staged", "README.md")

	// when
	press(t, v, ui.KeyShiftR)

	// then git's marker blocks are back and the path is unmerged again
	assert.Equal(t, "UU README.md", porcelain(t, dir))
	assert.Contains(t, readFile(t, dir, "README.md"), "<<<<<<<")
}

func TestStatus_ROnAFileWithoutMarkersSaysSo(t *testing.T) {
	// given a clean repository
	dir := buildStatusRepo(t)
	writeFile(t, dir, "notes.txt", "plain\n")
	t.Chdir(dir)
	v := launchStatus(t)
	selectChange(t, v, "untracked", "notes.txt")

	// when
	press(t, v, ui.KeyR)

	// then
	assert.Contains(t, flashText(t, v), "no conflict markers")
}

// buildFeatureRepo lays out main with a base commit and a branch "feature" that adds f.txt; a diverged main gets a
// commit of its own, which is what makes a fast-forward impossible.
func buildFeatureRepo(t *testing.T, diverged bool) string {
	t.Helper()
	dir := buildStatusRepo(t)
	runGit(t, dir, "checkout", "-q", "-b", "feature")
	writeFile(t, dir, "f.txt", "feature\n")
	runGit(t, dir, "add", "f.txt")
	runGit(t, dir, "commit", "-q", "-m", "feature")
	runGit(t, dir, "checkout", "-q", "main")
	if diverged {
		writeFile(t, dir, "m.txt", "main\n")
		runGit(t, dir, "add", "m.txt")
		runGit(t, dir, "commit", "-q", "-m", "main edit")
	}

	return dir
}

// plantMergeConflict leaves a merge stopped on a conflict of side into main.
func plantMergeConflict(t *testing.T, dir string) {
	t.Helper()
	runGit(t, dir, "checkout", "-q", "-b", "side")
	writeFile(t, dir, "README.md", "side\n")
	runGit(t, dir, "commit", "-q", "-am", "side edit")
	runGit(t, dir, "checkout", "-q", "main")
	writeFile(t, dir, "README.md", "main\n")
	runGit(t, dir, "commit", "-q", "-am", "main edit")

	cmd := exec.CommandContext(t.Context(), "git", "merge", "side")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	require.Error(t, err, "git merge side: %s", out)
	require.Contains(t, string(out), "CONFLICT", "the fixture must plant a conflict")
	require.Contains(t, porcelain(t, dir), "UU README.md")
}

func TestStatus_ResolvedMergeFinishesThroughTheMenu(t *testing.T) {
	// given a planted merge conflict and its index and tree before the merge
	dir := buildStatusRepo(t)
	before := indexSnapshot(t, dir)
	plantMergeConflict(t, dir)
	t.Chdir(dir)
	v := launchStatus(t)
	v.pick = func(string, []string) (int, bool) { return 1, true }
	selectChange(t, v, "unstaged", "README.md")

	// when the picker resolves the block and the menu's continue commits the merge
	press(t, v, ui.KeyR)
	v.pick = func(string, []string) (int, bool) { return 0, true }
	press(t, v, ui.KeyM)

	// then the merge commit landed with both parents and the resolution inside
	assert.Empty(t, porcelain(t, dir))
	assert.Equal(t, "Merge branch 'side'", subject(t, dir))
	parents := strings.Fields(runGit(t, dir, "rev-list", "--parents", "-n", "1", "HEAD"))
	require.Len(t, parents, 3, "a merge commit joins two parents")
	assert.Equal(t, "side\n", readFile(t, dir, "README.md"))
	assert.NotEqual(t, before, indexSnapshot(t, dir))
}

// indexSnapshot is the HEAD, the index tree, and the worktree status of a repository, which an aborted operation must
// leave exactly as it found them.
func indexSnapshot(t *testing.T, dir string) string {
	t.Helper()

	return strings.Join([]string{
		commitSHA(t, dir, "HEAD"),
		writeTree(t, dir),
		porcelain(t, dir),
	}, "|")
}
