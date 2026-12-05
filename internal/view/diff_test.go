// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/render"
	"github.com/bmcszk/g1t/internal/ui"
	"github.com/bmcszk/g1t/internal/view/cmd"
)

const (
	bigPatchLines = 5200
	secondMessage = "second commit"
)

var updateDiffGoldens = flag.Bool("update", false, "rewrite the diff view render goldens")

// diffFixture is one throwaway worktree: a history with two hunks and a whitespace-only commit, plus a path that is
// both staged and modified again, so the two worktree sources can never pass for each other.
type diffFixture struct {
	dir    string
	second string
	ws     string
	mixed  string
}

func TestDiff_ShowsTheCommitMessage(t *testing.T) {
	// given
	f := buildDiffRepo(t)
	t.Chdir(f.dir)

	// when
	v := launchDiffCommit(t, f.second)

	// then
	assert.Equal(t, []string{"", "", secondMessage}, diffCells(v)[0])
	assert.Equal(t, []string{"", "", "swap two lines"}, diffCells(v)[2])
}

func TestDiff_ShowsTheDiffstatAndItsSummary(t *testing.T) {
	// given
	f := buildDiffRepo(t)
	t.Chdir(f.dir)

	// when
	v := launchDiffCommit(t, f.second)

	// then
	cells := diffCells(v)
	assert.Equal(t, []string{"", "", "a.txt | +2 -2"}, cells[3])
	assert.Equal(t, []string{"", "", "b.txt | +1 -1"}, cells[4])
	assert.Equal(t, []string{"", "", "2 files changed, 3 insertions(+), 3 deletions(-)"}, cells[5])
}

func TestDiff_PutsOneRowPerPatchLineNamedAfterItsFileAndLine(t *testing.T) {
	// given
	f := buildDiffRepo(t)
	t.Chdir(f.dir)

	// when
	v := launchDiffCommit(t, f.second)

	// then
	raw := strings.SplitAfter(strings.TrimRight(runGit(t, f.dir, "show", "--no-color", "--format=", f.second), "\n"), "\n")
	patch := diffPatchRows(v)
	require.Len(t, patch, len(raw))
	for i := range raw {
		assert.Equal(t, strings.TrimSuffix(raw[i], "\n"), patch[i].text, "patch row %d", i)
	}
	assert.Equal(t, "a.txt:1", patch[0].id)
	assert.Equal(t, "b.txt:1", diffRowID(t, patch, "diff --git a/b.txt b/b.txt"))
}

func TestDiff_RightSelectsTheNextHunkHeader(t *testing.T) {
	// given
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	v := launchDiffCommit(t, f.second)
	v.GetTable().Select(1, 0)

	// when
	pressDiffKey(t, v, tcell.KeyRight)

	// then
	assert.Equal(t, "@@ -1,5 +1,5 @@", diffSelectedText(t, v))
}

func TestDiff_LeftSelectsThePreviousHunkHeader(t *testing.T) {
	// given
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	v := launchDiffCommit(t, f.second)
	pressDiffKey(t, v, tcell.KeyRight)
	pressDiffKey(t, v, tcell.KeyRight)
	require.Equal(t, "@@ -12,7 +12,7 @@ line11", diffSelectedText(t, v))

	// when
	pressDiffKey(t, v, tcell.KeyLeft)

	// then
	assert.Equal(t, "@@ -1,5 +1,5 @@", diffSelectedText(t, v))
}

func TestDiff_ContextKnobWinsOverTheHistoryWalk(t *testing.T) {
	// given
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	a := newViewApp(t)
	require.NoError(t, a.command.run(cmd.NewInterpreter(statusShortCmd), "", true, true))
	require.NoError(t, a.command.run(cmd.NewInterpreter(commitShortCmd), "", true, true))
	commits, ok := a.Content.Current().(*Commits)
	require.True(t, ok)
	selectCommit(t, commits, secondMessage)
	commits.GetTable().keyboard(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone))
	v, ok := a.Content.Current().(*Diff)
	require.True(t, ok)

	// when `[` is the diff knob here, not the app wide Go Back with a page to go back to
	forwarded := a.keyboard(tcell.NewEventKey(tcell.KeyRune, rune(ui.KeyLeftBracket), tcell.ModNone))
	require.NotNil(t, forwarded, "the app must hand the knob key back to the view")
	v.GetTable().keyboard(forwarded)

	// then
	assert.Equal(t, "git/diff", a.Content.Current().Name())
	assert.Equal(t, "@@ -1,3 +1,3 @@", diffHunkTexts(v)[0])
}

func TestDiff_RightOnTheLastHunkHolds(t *testing.T) {
	// given
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	v := launchDiffCommit(t, f.second)
	for range 4 {
		pressDiffKey(t, v, tcell.KeyRight)
	}

	// when
	pressDiffKey(t, v, tcell.KeyRight)

	// then
	assert.Equal(t, "@@ -1,2 +1,2 @@", diffSelectedText(t, v))
}

func TestDiff_WhitespaceToggleEmptiesAWhitespaceOnlyWorktreePatch(t *testing.T) {
	// given
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	v := launchDiffFile(t, "w.txt", false)
	require.Equal(t, 1, diffHunkCount(v))

	// when
	pressDiffKey(t, v, ui.KeyShiftW)

	// then
	assert.Equal(t, 0, v.GetTable().GetRowCount()-1)
	assert.Contains(t, flashText(t, v), "No diff for w.txt")
}

func TestDiff_ReportsNothingToShowWhenOpenedBare(t *testing.T) {
	// given
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	a := newViewApp(t)

	// when
	v := newDiff(t)
	require.NoError(t, a.inject(v, false))

	// then
	assert.Contains(t, flashText(t, v), "No diff to show")
	assert.LessOrEqual(t, v.GetTable().GetRowCount(), 1)
}

func TestDiff_ReportsAnEmptyWorktreePatch(t *testing.T) {
	// given
	f := buildDiffRepo(t)
	t.Chdir(f.dir)

	// when
	v := launchDiffFile(t, "notes.txt", false)

	// then
	assert.Equal(t, 0, v.GetTable().GetRowCount()-1)
	assert.Contains(t, flashText(t, v), "No diff for notes.txt")
}

func TestDiff_ContextKnobNarrowsThePatch(t *testing.T) {
	// given
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	v := launchDiffCommit(t, f.second)
	require.Equal(t, 3, diffHunkCount(v))

	// when
	pressDiffKey(t, v, ui.KeyLeftBracket)

	// then
	assert.Equal(t, 3, diffHunkCount(v))
	assert.Equal(t, "@@ -1,3 +1,3 @@", diffHunkTexts(v)[0])
	assert.Less(t, diffPatchRowCount(v), 34, "one context line each side of every change")
}

func TestDiff_WordDiffToggleMarksTheChangedWords(t *testing.T) {
	// given
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	v := launchDiffCommit(t, f.second)

	// when
	pressDiffKey(t, v, ui.KeyW)

	// then
	assert.Contains(t, diffRowTexts(v), "[-line02-]{+LINE02+}")
}

func TestDiff_WhitespaceToggleDropsTheWhitespaceOnlyHunk(t *testing.T) {
	// given
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	v := launchDiffCommit(t, f.ws)
	require.Equal(t, 1, diffHunkCount(v))

	// when
	pressDiffKey(t, v, ui.KeyShiftW)

	// then
	assert.Equal(t, 0, diffHunkCount(v))
	assert.Empty(t, diffPatchRows(v))
}

func TestDiff_StagedToggleSwitchesToTheOtherWorktreeSide(t *testing.T) {
	// given
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	v := launchDiffFile(t, "README.md", true)
	require.Contains(t, diffRowTexts(v), "+staged")

	// when
	pressDiffKey(t, v, ui.KeyT)

	// then
	texts := diffRowTexts(v)
	assert.Contains(t, texts, "+unstaged")
	assert.NotContains(t, texts, "+staged")
	assert.Contains(t, v.GetTable().GetTitle(), "README.md (unstaged)")
}

func TestDiff_EnterOnACommitOpensTheDiffView(t *testing.T) {
	// given
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	a := newViewApp(t)
	require.NoError(t, a.command.run(cmd.NewInterpreter(commitShortCmd), "", true, true))
	commits, ok := a.Content.Current().(*Commits)
	require.True(t, ok)
	selectCommit(t, commits, secondMessage)
	sha := commits.GetTable().GetSelectedItem()

	// when
	commits.GetTable().keyboard(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone))

	// then
	diff, ok := a.Content.Current().(*Diff)
	require.True(t, ok, "enter on a commit must open the diff view")
	assert.Equal(t, sha, diff.rev)
	assert.Contains(t, diffRowTexts(diff), secondMessage)
	assert.Contains(t, diffRowTexts(diff), "+LINE02", "the selected commit's patch is drawn")
}

func TestDiff_EnterOnAStatusRowOpensTheFileDiff(t *testing.T) {
	// given
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	a := newViewApp(t)
	require.NoError(t, a.command.run(cmd.NewInterpreter(statusShortCmd), "", true, true))
	status, ok := a.Content.Current().(*Status)
	require.True(t, ok)
	selectChange(t, status, "unstaged", "README.md")

	// when
	press(t, status, tcell.KeyEnter)

	// then
	diff, ok := a.Content.Current().(*Diff)
	require.True(t, ok, "enter on a status row must open the file diff")
	assert.Equal(t, "README.md", diff.file)
	assert.False(t, diff.toggle[diffStagedOpt])
	assert.Contains(t, diffRowTexts(diff), "+unstaged")
}

func TestDiff_LeavesTheLineEditKeyUnbound(t *testing.T) {
	// given
	f := buildDiffRepo(t)
	t.Chdir(f.dir)

	// when
	v := launchDiffCommit(t, f.second)

	// then space, v, and a belong to staging (t4_1), while enter stays free for the line-edit slice
	for _, key := range []tcell.Key{tcell.KeyEnter} {
		_, bound := v.GetTable().Actions().Get(key)
		assert.Falsef(t, bound, "key %v belongs to the line editing slice", key)
	}
	for _, key := range []tcell.Key{ui.KeySpace, ui.KeyV, ui.KeyA} {
		_, bound := v.GetTable().Actions().Get(key)
		assert.Truef(t, bound, "key %v stages the selection", key)
	}
}

func TestDiff_ReportsAFailedLoad(t *testing.T) {
	// given
	f := buildDiffRepo(t)
	t.Chdir(f.dir)

	// when
	v := launchDiffCommit(t, strings.Repeat("0", 40))

	// then
	assert.Contains(t, flashText(t, v), "show")
}

func TestDiff_RendersEachKnobSettingAsGolden(t *testing.T) {
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	cases := []struct {
		name   string
		commit string
		keys   []tcell.Key
	}{
		{name: "context3", commit: f.second},
		{name: "context1", commit: f.second, keys: []tcell.Key{ui.KeyLeftBracket}},
		{name: "worddiff", commit: f.second, keys: []tcell.Key{ui.KeyW}},
		{name: "ignorewhitespaceplain", commit: f.mixed},
		{name: "ignorewhitespace", commit: f.mixed, keys: []tcell.Key{ui.KeyShiftW}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			// given
			v := launchDiffCommit(t, c.commit)

			// when
			for _, key := range c.keys {
				pressDiffKey(t, v, key)
			}

			// then
			assertDiffGolden(t, c.name, diffTableText(t, v))
		})
	}
}

func TestDiff_PaintsALargePatchInChunksWithoutBlockingTheLoop(t *testing.T) {
	// given
	f := buildDiffRepo(t)
	big := commitBigFile(t, f.dir)
	t.Chdir(f.dir)
	a := newViewApp(t)
	draws, screen := newCountingScreen(t)
	a.SetScreen(screen)
	a.SetRunning(true)
	v := newDiff(t)
	v.chunk = 100
	v.showCommit(big)
	require.NoError(t, a.inject(v, false))

	// when
	runErr := make(chan error, 1)
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		runErr <- a.Application.Run()
	}()
	t.Cleanup(a.Stop)

	// then the loop keeps answering while the patch streams in, and the patch costs one draw per chunk
	require.Eventually(t, func() bool {
		return onLoopValue(t, a, func() int { return v.GetTable().GetRowCount() }) > bigPatchLines
	}, 20*time.Second, 5*time.Millisecond)
	rows := onLoopValue(t, a, func() int { return v.GetTable().GetRowCount() })
	assert.Greater(t, rows, bigPatchLines, "the whole patch landed")
	// k=3: the first paint, at least one chunk append on the loop, and the arrival draw. A single blocking paint draws
	// twice, so this floor fails for an unchunked load without depending on the chunk size.
	assert.GreaterOrEqual(t, int(draws.Load()), 3, "the patch must be painted in chunks")
	t.Logf("draws=%d rows=%d chunk=%d", draws.Load(), rows, v.chunk)
	a.Stop()
	<-stopped
	require.NoError(t, <-runErr)
}

func TestDiff_AChunkOfAnOlderLoadNeverLands(t *testing.T) {
	// given a view that replaced one load with a newer one, with the older chunk still queued
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	v := launchDiffCommit(t, f.second)
	stale, rows := v.gen-1, diffRowTexts(v)
	require.NotEmpty(t, rows)
	v.pending = []render.DiffRes{{ID: "a.txt:1", Kind: "add", Text: "+dropped"}}

	// when the older load's chunk arrives late
	v.appendChunk(stale)

	// then it paints nothing, so a knob press cannot be overwritten by the patch it replaced
	assert.Equal(t, rows, diffRowTexts(v))
}

// ----------------------------------------------------------------------------
// Helpers...

func newDiff(t *testing.T) *Diff {
	t.Helper()
	v, ok := NewDiff(diffCmd).(*Diff)
	require.True(t, ok)

	return v
}

func launchDiffCommit(t *testing.T, sha string) *Diff {
	t.Helper()
	a := newViewApp(t)
	v := newDiff(t)
	v.showCommit(sha)
	require.NoError(t, a.inject(v, false))

	return v
}

func launchDiffFile(t *testing.T, path string, staged bool) *Diff {
	t.Helper()
	a := newViewApp(t)
	v := newDiff(t)
	v.showFile(path, staged)
	require.NoError(t, a.inject(v, false))

	return v
}

func pressDiffKey(t *testing.T, v *Diff, key tcell.Key) {
	t.Helper()
	action, ok := v.GetTable().Actions().Get(key)
	require.Truef(t, ok, "no binding for key %v", key)
	action.Action(tcell.NewEventKey(key, rune(0), tcell.ModNone))
}

func diffCells(v *Diff) [][]string {
	rows := make([][]string, 0, v.GetTable().GetRowCount())
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		rows = append(rows, []string{
			strings.TrimSpace(v.GetTable().GetCell(row, 0).Text),
			strings.TrimSpace(v.GetTable().GetCell(row, 1).Text),
			strings.TrimRight(v.GetTable().GetCell(row, 2).Text, " "),
		})
	}

	return rows
}

func diffRowTexts(v *Diff) []string {
	texts := make([]string, 0, v.GetTable().GetRowCount())
	for _, cells := range diffCells(v) {
		texts = append(texts, cells[2])
	}

	return texts
}

// diffPatchRows are the rows that hold a patch line: everything after the message and the diffstat.
func diffPatchRows(v *Diff) []diffLineRow {
	rows := make([]diffLineRow, 0, v.GetTable().GetRowCount())
	for row := firstPatchRow(v); row < v.GetTable().GetRowCount(); row++ {
		rows = append(rows, diffLineRow{
			id:   v.GetTable().GetCell(row, 0).GetReference().(string),
			text: strings.TrimRight(v.GetTable().GetCell(row, 2).Text, " "),
		})
	}

	return rows
}

func diffRowID(t *testing.T, rows []diffLineRow, text string) string {
	t.Helper()
	for _, row := range rows {
		if row.text == text {
			return row.id
		}
	}
	require.FailNowf(t, "patch row not found", "text %q", text)

	return ""
}

type diffLineRow struct {
	id   string
	text string
}

// firstPatchRow returns the table row of the first file header, or the row count when the patch is empty.
func firstPatchRow(v *Diff) int {
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		if strings.HasPrefix(v.GetTable().GetCell(row, 2).Text, "diff --git ") {
			return row
		}
	}

	return v.GetTable().GetRowCount()
}

func diffPatchRowCount(v *Diff) int {
	count := 0
	for _, cells := range diffCells(v) {
		if strings.HasPrefix(cells[2], "diff --git ") || strings.HasPrefix(cells[2], "@@") ||
			strings.HasPrefix(cells[2], " ") || strings.HasPrefix(cells[2], "+") || strings.HasPrefix(cells[2], "-") {
			count++
		}
	}

	return count
}

func diffHunkTexts(v *Diff) []string {
	var texts []string
	for _, cells := range diffCells(v) {
		if strings.HasPrefix(cells[2], "@@ ") {
			texts = append(texts, cells[2])
		}
	}

	return texts
}

func diffHunkCount(v *Diff) int {
	return len(diffHunkTexts(v))
}

func diffSelectedText(t *testing.T, v *Diff) string {
	t.Helper()
	row := v.GetTable().GetSelectedRowIndex()
	require.Positivef(t, row, "nothing selected")

	return strings.TrimRight(v.GetTable().GetCell(row, 2).Text, " ")
}

func selectCommit(t *testing.T, v *Commits, subject string) {
	t.Helper()
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		if strings.Contains(v.GetTable().GetCell(row, 2).Text, subject) {
			v.GetTable().Select(row, 0)

			return
		}
	}
	require.FailNowf(t, "commit row not found", "subject %q", subject)
}

// diffTableText dumps the data rows the way the table paints them; the styled header row is the renderer's own test.
func diffTableText(t *testing.T, v *Diff) string {
	t.Helper()
	var out strings.Builder
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		fields := make([]string, 0, 3)
		for col := range 3 {
			fields = append(fields, strings.TrimRight(v.GetTable().GetCell(row, col).Text, " "))
		}
		out.WriteString(strings.Join(fields, " | "))
		out.WriteString("\n")
	}

	return out.String()
}

// diffGoldenPath resolves the golden next to this test file: a test that chdirs into its fixture would lose a
// relative path.
func diffGoldenPath(t *testing.T, name string) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	require.True(t, ok)

	return filepath.Join(filepath.Dir(file), "testdata", "diff", name+".golden")
}

func assertDiffGolden(t *testing.T, name, got string) {
	t.Helper()
	path := diffGoldenPath(t, name)
	if *updateDiffGoldens {
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
		require.NoError(t, os.WriteFile(path, []byte(got), 0o600))
		return
	}
	want, err := os.ReadFile(path)
	require.NoError(t, err, "golden %s is missing; rerun with -update", path)
	assert.Equal(t, string(want), got)
}

// countingScreen counts the screen syncs tview's Application.Draw ends with, which is the view's draw count.
type countingScreen struct {
	tcell.SimulationScreen

	draws atomic.Int64
}

func (s *countingScreen) Show() {
	s.draws.Add(1)
	s.SimulationScreen.Show()
}

func newCountingScreen(t *testing.T) (*atomic.Int64, *countingScreen) {
	t.Helper()
	sim := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, sim.Init())
	sim.SetSize(fixtureWidth, fixtureHeight)
	t.Cleanup(sim.Fini)
	screen := &countingScreen{SimulationScreen: sim}

	return &screen.draws, screen
}

// onLoopValue reads view state on the event loop, so the load goroutine and the test goroutine never touch it together.
func onLoopValue[T any](t *testing.T, a *App, f func() T) T {
	t.Helper()
	answer := make(chan T, 1)
	a.Application.QueueUpdate(func() { answer <- f() })
	select {
	case value := <-answer:
		return value
	case <-time.After(20 * time.Second):
		require.FailNow(t, "the event loop did not answer")

		return *new(T)
	}
}

func bigFile() string {
	var content strings.Builder
	for i := range bigPatchLines {
		fmt.Fprintf(&content, "big line %05d\n", i)
	}

	return content.String()
}

func commitBigFile(t *testing.T, dir string) string {
	t.Helper()
	writeFile(t, dir, "big.txt", bigFile())
	runGit(t, dir, "add", "big.txt")
	runGit(t, dir, "commit", "-q", "-m", "big file")
	path := filepath.Join(dir, "big.txt")
	require.NoError(t, os.Remove(path))
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "drop the big file")

	return commitSHA(t, dir, "HEAD~1")
}

func buildDiffRepo(t *testing.T) diffFixture {
	t.Helper()
	dir := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q"},
		{"symbolic-ref", "HEAD", "refs/heads/main"},
		{"config", "user.name", "G1t Test"},
		{"config", "user.email", "test@example.com"},
		{"config", "commit.gpgsign", "false"},
		{"config", "diff.noprefix", "false"},
	} {
		runGit(t, dir, args...)
	}
	writeFile(t, dir, "a.txt", numberedFile(20))
	writeFile(t, dir, "b.txt", "one\ntwo\n")
	writeFile(t, dir, "w.txt", "w-one\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "base commit")

	writeFile(t, dir, "a.txt", replaceFileLines(numberedFile(20), map[int]string{2: "LINE02", 15: "LINE15"}))
	writeFile(t, dir, "b.txt", "one\nTWO\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", secondMessage, "-m", "swap two lines")
	second := commitSHA(t, dir, "HEAD")

	writeFile(t, dir, "a.txt", replaceFileLines(readFile(t, dir, "a.txt"), map[int]string{4: "line04  "}))
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "whitespace only")
	ws := commitSHA(t, dir, "HEAD")

	writeFile(t, dir, "a.txt", replaceFileLines(readFile(t, dir, "a.txt"), map[int]string{4: "line04", 10: "LINE10"}))
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "mixed changes")
	mixed := commitSHA(t, dir, "HEAD")

	writeFile(t, dir, "README.md", "base\n")
	runGit(t, dir, "add", "README.md")
	runGit(t, dir, "commit", "-q", "-m", "readme base")
	writeFile(t, dir, "README.md", "staged\n")
	runGit(t, dir, "add", "README.md")
	writeFile(t, dir, "README.md", "unstaged\n")
	writeFile(t, dir, "notes.txt", "scratch\n")
	writeFile(t, dir, "w.txt", "w-one  \n")

	return diffFixture{dir: dir, second: second, ws: ws, mixed: mixed}
}

func numberedFile(count int) string {
	var out strings.Builder
	for i := 1; i <= count; i++ {
		fmt.Fprintf(&out, "line%02d\n", i)
	}

	return out.String()
}

func replaceFileLines(content string, changes map[int]string) string {
	lines := strings.Split(strings.TrimRight(content, "\n"), "\n")
	for number, text := range changes {
		lines[number-1] = text
	}

	return strings.Join(lines, "\n") + "\n"
}
