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

	"github.com/bmcszk/g1t/internal/ui"
)

func TestWorktrees_ListsEveryWorktreeOfTheRepository(t *testing.T) {
	// given a repository with one linked worktree beside it
	main, linked := buildWorktreeRepo(t)
	t.Chdir(main)

	// when
	v := launchWorktrees(t)

	// then both worktrees are rows, columns PATH / HEAD / BRANCH / BARE
	mainRow := worktreeCells(t, v, main)
	assert.Equal(t, main, mainRow[0])
	assert.Equal(t, headOf(t, main)[:7], mainRow[1])
	assert.Equal(t, "main", mainRow[2])
	assert.Empty(t, mainRow[3])

	linkedRow := worktreeCells(t, v, linked)
	assert.Equal(t, linked, linkedRow[0])
	assert.Equal(t, headOf(t, main)[:7], linkedRow[1])
	assert.Equal(t, "topic", linkedRow[2])
	assert.Empty(t, linkedRow[3])
}

func TestWorktrees_NamesADetachedWorktree(t *testing.T) {
	// given a worktree git holds no branch for
	main, _ := buildWorktreeRepo(t)
	detached := filepath.Join(t.TempDir(), "detached")
	runGit(t, main, "worktree", "add", "-q", "--detach", detached)
	t.Chdir(main)

	// when
	v := launchWorktrees(t)

	// then
	assert.Equal(t, "detached", worktreeCells(t, v, detached)[2])
}

func TestWorktrees_MarksTheWorktreeTheSessionStandsIn(t *testing.T) {
	// given the session reads from the main worktree, one row off the selection
	main, _ := buildWorktreeRepo(t)
	t.Chdir(main)
	v := launchWorktrees(t)
	v.GetTable().Select(2, 0)

	// when
	screen := drawWorktrees(t, v)

	// then the current worktree is painted and the linked one is not
	assert.Equal(t, tcell.ColorYellow, commitRowColor(t, screen, "main"))
	assert.NotEqual(t, tcell.ColorYellow, commitRowColor(t, screen, "topic"), "only the current worktree is marked")
}

func TestWorktrees_EnterSwitchesTheSessionToTheSelectedWorktree(t *testing.T) {
	// given a linked worktree on a second branch
	main, linked := buildWorktreeRepo(t)
	t.Chdir(main)
	v := launchWorktrees(t)
	selectWorktree(t, v, linked)

	// when enter points the session at it
	pressKey(t, v.Actions(), tcell.KeyEnter)

	// then the session reads the linked worktree, the flash says which, and the home view is the new worktree's
	assert.Equal(t, linked, v.App().RepoPath())
	assert.Contains(t, flashText(t, v), "Switched to worktree "+linked)
	home, ok := v.App().Content.Current().(*Commits)
	require.True(t, ok, "the session lands on the home view of the new worktree")
	assert.Contains(t, home.GetTable().GetTitle(), "git/commits(")
	assert.Contains(t, home.GetTable().GetTitle(), filepath.Base(linked))
	assert.Equal(t, "topic", headBranch(v.App()))
}

func TestWorktrees_EnterOnTheCurrentWorktreeSaysAlreadyThere(t *testing.T) {
	// given the row of the worktree the session already reads
	main, _ := buildWorktreeRepo(t)
	t.Chdir(main)
	v := launchWorktrees(t)
	selectWorktree(t, v, main)

	// when
	pressKey(t, v.Actions(), tcell.KeyEnter)

	// then nothing is switched or reloaded
	assert.Equal(t, "Already in this worktree", flashText(t, v))
	assert.Equal(t, main, v.App().RepoPath())
	assert.Equal(t, string(worktreesCmd), v.App().Content.Current().Name())
}

func TestWorktrees_AddCreatesTheWorktreeAtThePathAndBranchAsked(t *testing.T) {
	// given the two answers the add asks for
	main, _ := buildWorktreeRepo(t)
	t.Chdir(main)
	v := launchWorktrees(t)
	added := filepath.Join(t.TempDir(), "added")
	var labels *[]string
	v.prompt, labels = promptSequence(t, promptAnswer{value: added, answered: true}, promptAnswer{value: "feature", answered: true})

	// when
	pressKey(t, v.Actions(), ui.KeyA)

	// then the worktree and its branch exist and the row is listed
	require.Len(t, *labels, 2)
	assert.Equal(t, "path", (*labels)[0])
	assert.DirExists(t, added)
	assert.Contains(t, runGit(t, main, "branch", "--list", "feature"), "feature")
	assert.Contains(t, runGit(t, added, "symbolic-ref", "--short", "HEAD"), "feature")
	assert.Equal(t, "feature", worktreeCells(t, v, added)[2])
}

func TestWorktrees_AddWithoutABranchLetsGitNameOne(t *testing.T) {
	// given an empty answer to the branch question
	main, _ := buildWorktreeRepo(t)
	t.Chdir(main)
	v := launchWorktrees(t)
	added := filepath.Join(t.TempDir(), "added")
	v.prompt, _ = promptSequence(t, promptAnswer{value: added, answered: true}, promptAnswer{answered: true})

	// when
	pressKey(t, v.Actions(), ui.KeyA)

	// then git named the branch after the path, which is what the row reports
	assert.DirExists(t, added)
	assert.Equal(t, "added", worktreeCells(t, v, added)[2])
}

func TestWorktrees_AddCancelledAtThePathWritesNothing(t *testing.T) {
	// given a canceled path question
	main, _ := buildWorktreeRepo(t)
	t.Chdir(main)
	v := launchWorktrees(t)
	v.prompt, _ = promptSequence(t)

	// when
	pressKey(t, v.Actions(), ui.KeyA)

	// then
	assert.Len(t, worktreePaths(t, v), 2)
	assert.NotContains(t, runGit(t, main, "branch", "--list"), "added")
}

func TestWorktrees_RemoveConfirmsThenDropsTheRow(t *testing.T) {
	// given a linked worktree and an accepted confirm
	main, linked := buildWorktreeRepo(t)
	t.Chdir(main)
	v := launchWorktrees(t)
	answers := &fakeAnswers{confirm: true}
	v.deps = answers.deps()
	selectWorktree(t, v, linked)

	// when
	pressKey(t, v.Actions(), ui.KeyShiftD)

	// then the directory is gone and so is its row
	assert.NoDirExists(t, linked)
	assert.Equal(t, []string{"Remove worktree"}, answers.titles)
	assert.NotContains(t, worktreePaths(t, v), linked)
	assert.Len(t, worktreePaths(t, v), 1)
}

func TestWorktrees_RemoveOfTheCurrentWorktreeIsRefused(t *testing.T) {
	// given the row of the worktree the session reads from, and a confirm that would accept
	main, _ := buildWorktreeRepo(t)
	t.Chdir(main)
	v := launchWorktrees(t)
	v.deps = (&fakeAnswers{confirm: true}).deps()
	selectWorktree(t, v, main)

	// when
	pressKey(t, v.Actions(), ui.KeyShiftD)

	// then the refusal is the ops layer's own and nothing was removed
	assert.Contains(t, flashText(t, v), "refusing to remove the worktree this session stands in")
	assert.DirExists(t, main)
	assert.Len(t, worktreePaths(t, v), 2)
}

func TestWorktrees_PruneDropsAStaleRowBehindThePhrase(t *testing.T) {
	// given a linked worktree whose directory was deleted behind git's back, and the phrase typed back
	main, linked := buildWorktreeRepo(t)
	t.Chdir(main)
	require.NoError(t, os.RemoveAll(linked))
	v := launchWorktrees(t)
	answers := &fakeAnswers{ack: true}
	v.deps = answers.deps()
	assert.Contains(t, worktreePaths(t, v), linked)

	// when
	pressKey(t, v.Actions(), ui.KeyShiftE)

	// then the stale record is gone
	assert.Equal(t, []string{"prune"}, answers.phrases)
	assert.NotContains(t, worktreePaths(t, v), linked)
	assert.Len(t, worktreePaths(t, v), 1)
}

func TestWorktrees_PruneWithoutThePhraseKeepsTheStaleRow(t *testing.T) {
	// given the phrase not typed back
	main, linked := buildWorktreeRepo(t)
	t.Chdir(main)
	require.NoError(t, os.RemoveAll(linked))
	v := launchWorktrees(t)
	answers := &fakeAnswers{ack: false}
	v.deps = answers.deps()

	// when
	pressKey(t, v.Actions(), ui.KeyShiftE)

	// then
	assert.Contains(t, flashText(t, v), "declined")
	assert.Contains(t, worktreePaths(t, v), linked)
}

// buildWorktreeRepo lays out a repository and one linked worktree on its own branch.
func buildWorktreeRepo(t *testing.T) (main, linked string) {
	t.Helper()
	main = buildCommitRepo(t, 2)
	linked = filepath.Join(t.TempDir(), "linked")
	runGit(t, main, "worktree", "add", "-q", linked, "-b", "topic")

	return main, linked
}

func launchWorktrees(t *testing.T) *Worktrees {
	t.Helper()
	v, ok := NewWorktrees(worktreesCmd).(*Worktrees)
	require.True(t, ok)
	require.NoError(t, newViewApp(t).inject(v, true))

	return v
}

// worktreeCells reads the PATH / HEAD / BRANCH / BARE cells of the row whose path holds fragment.
func worktreeCells(t *testing.T, v *Worktrees, fragment string) []string {
	t.Helper()
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		cells := make([]string, 0, 4)
		for col := range 4 {
			cells = append(cells, strings.TrimSpace(v.GetTable().GetCell(row, col).Text))
		}
		if strings.Contains(cells[0], fragment) {
			return cells
		}
	}
	require.FailNowf(t, "no worktree row", "no row holding %q", fragment)

	return nil
}

// worktreePaths reports the paths the view lists, which is what a removal or a prune is read against.
func worktreePaths(t *testing.T, v *Worktrees) []string {
	t.Helper()
	paths := make([]string, 0, v.GetTable().GetRowCount())
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		paths = append(paths, strings.TrimSpace(v.GetTable().GetCell(row, 0).Text))
	}

	return paths
}

func selectWorktree(t *testing.T, v *Worktrees, fragment string) {
	t.Helper()
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		if strings.Contains(v.GetTable().GetCell(row, 0).Text, fragment) {
			v.GetTable().Select(row, 0)
			return
		}
	}
	require.FailNowf(t, "no worktree row", "no row holding %q", fragment)
}

func drawWorktrees(t *testing.T, v *Worktrees) tcell.SimulationScreen {
	t.Helper()
	screen := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, screen.Init())
	t.Cleanup(screen.Fini)
	screen.SetSize(fixtureWidth, fixtureHeight)
	table := v.GetTable()
	table.SetRect(0, 0, fixtureWidth, fixtureHeight)
	table.Draw(screen)

	return screen
}

// promptAnswer is one answer to a question the view asks through the prompt seam.
type promptAnswer struct {
	value    string
	answered bool
}

// promptSequence answers the questions in order and records the labels they asked for.
func promptSequence(t *testing.T, answers ...promptAnswer) (prompt promptFunc, labels *[]string) {
	t.Helper()
	asked := make([]string, 0, len(answers))
	next := 0

	return func(_, label string) (string, bool) {
		asked = append(asked, label)
		if next >= len(answers) {
			return "", false
		}
		answer := answers[next]
		next++

		return answer.value, answer.answered
	}, &asked
}
