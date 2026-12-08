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

func TestStashes_ListsTheEntries(t *testing.T) {
	// given
	dir := buildStashRepo(t)
	t.Chdir(dir)
	v := launchStashes(t)

	// when
	row := stashCells(t, v, 1)

	// then
	assert.Equal(t, "stash@{0}", row[0])
	assert.Equal(t, "On main: wip", row[2])
}

func TestStashes_SpaceApplyDeclinedLeavesTheWorktree(t *testing.T) {
	// given
	dir := buildStashRepo(t)
	t.Chdir(dir)
	v := launchStashes(t)
	answers := &fakeAnswers{confirm: false}
	v.deps = answers.deps()
	v.GetTable().Select(1, 0)

	// when
	pressKey(t, v.Actions(), ui.KeySpace)

	// then
	assert.Equal(t, "base\n", readFile(t, dir, "README.md"), "the stash must stay unapplied")
	assert.Equal(t, 1, stashCount(t, dir))
	assert.Equal(t, 1, answers.asked)
	assert.Equal(t, "Apply stash entry", answers.titles[0])
}

func TestStashes_SpaceAppliesTheEntryAndKeepsIt(t *testing.T) {
	// given
	dir := buildStashRepo(t)
	t.Chdir(dir)
	v := launchStashes(t)
	v.deps = (&fakeAnswers{confirm: true}).deps()
	v.GetTable().Select(1, 0)

	// when
	pressKey(t, v.Actions(), ui.KeySpace)

	// then
	assert.Equal(t, "scribbled\n", readFile(t, dir, "README.md"))
	assert.Equal(t, 1, stashCount(t, dir))
}

func TestStashes_GPopAppliesAndTakesTheEntry(t *testing.T) {
	// given
	dir := buildStashRepo(t)
	t.Chdir(dir)
	v := launchStashes(t)
	v.deps = (&fakeAnswers{confirm: true}).deps()
	v.GetTable().Select(1, 0)

	// when
	pressKey(t, v.Actions(), ui.KeyG)

	// then
	assert.Equal(t, "scribbled\n", readFile(t, dir, "README.md"))
	assert.Zero(t, stashCount(t, dir))
}

func TestStashes_DropDeclinedKeepsTheEntry(t *testing.T) {
	// given
	dir := buildStashRepo(t)
	t.Chdir(dir)
	v := launchStashes(t)
	answers := &fakeAnswers{confirm: false}
	v.deps = answers.deps()
	v.GetTable().Select(1, 0)

	// when
	pressKey(t, v.Actions(), ui.KeyShiftD)

	// then
	assert.Equal(t, 1, stashCount(t, dir))
	assert.Equal(t, []string{"Drop stash entry"}, answers.titles)
}

func TestStashes_DropRemovesTheEntry(t *testing.T) {
	// given
	dir := buildStashRepo(t)
	t.Chdir(dir)
	v := launchStashes(t)
	v.deps = (&fakeAnswers{confirm: true}).deps()
	v.GetTable().Select(1, 0)

	// when
	pressKey(t, v.Actions(), ui.KeyShiftD)

	// then
	assert.Zero(t, stashCount(t, dir))
}

func TestStashes_NBranchesFromTheEntry(t *testing.T) {
	// given
	dir := buildStashRepo(t)
	t.Chdir(dir)
	v := launchStashes(t)
	v.prompt = func(title, label string) (string, bool) {
		assert.Equal(t, "Branch from stash", title)
		assert.Equal(t, "name", label)

		return "wip-branch", true
	}
	v.GetTable().Select(1, 0)

	// when
	pressKey(t, v.Actions(), ui.KeyN)

	// then
	assert.Equal(t, "wip-branch", currentBranch(t, dir))
	assert.Equal(t, "scribbled\n", readFile(t, dir, "README.md"))
	assert.Zero(t, stashCount(t, dir))
}

func TestStashes_NWithADeclinedPromptKeepsTheEntry(t *testing.T) {
	// given
	dir := buildStashRepo(t)
	t.Chdir(dir)
	v := launchStashes(t)
	v.prompt = func(string, string) (string, bool) { return "", false }
	v.GetTable().Select(1, 0)

	// when
	pressKey(t, v.Actions(), ui.KeyN)

	// then
	assert.Equal(t, "main", currentBranch(t, dir))
	assert.Equal(t, 1, stashCount(t, dir))
}

// ----------------------------------------------------------------------------
// Helpers...

func launchStashes(t *testing.T) *Stashes {
	t.Helper()
	v, ok := NewStashes(stashesCmd).(*Stashes)
	require.True(t, ok)
	require.NoError(t, newViewApp(t).inject(v, true))

	return v
}

// buildStashRepo lays out a clean worktree with one stash entry holding a README change.
func buildStashRepo(t *testing.T) string {
	t.Helper()
	dir := buildStatusRepo(t)
	writeFile(t, dir, "README.md", "scribbled\n")
	runGit(t, dir, "stash", "push", "-q", "-m", "wip")

	return dir
}

func stashCells(t *testing.T, v *Stashes, row int) []string {
	t.Helper()
	cells := make([]string, 0, 3)
	for col := range 3 {
		cells = append(cells, strings.TrimSpace(v.GetTable().GetCell(row, col).Text))
	}

	return cells
}

// selectGitRow puts the cursor on the first row whose cell col holds want.
func selectGitRow(t *testing.T, v ResourceViewer, col int, want string) {
	t.Helper()
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		if strings.TrimSpace(v.GetTable().GetCell(row, col).Text) != want {
			continue
		}
		v.GetTable().Select(row, 0)

		return
	}
	require.FailNowf(t, "row not found", "col %d want %q", col, want)
}
