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
	"github.com/rivo/tview"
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

	// then the removed and the added word of the line each carry their own color, which is what marks them now that the
	// git word-diff brackets are gone from the table
	assert.Contains(t, diffRowTexts(v), "[red]line02[-][green]LINE02[-]")
}

func TestDiff_WordDiffPaintsTheChangedWordsRedAndGreen(t *testing.T) {
	// given a word diff of the commit that rewrites one word of line02, drawn on the screen
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	v := launchDiffCommit(t, f.second)
	pressDiffKey(t, v, ui.KeyW)
	v.GetTable().SetRect(0, 0, wrapScreenWidth, wrapScreenHeight)

	// when
	screen := drawDiffScreen(t, v, wrapScreenWidth)

	// then the removed word is painted red and the added word green on the same row, so the row itself claims neither
	assert.Equal(t, tcell.ColorRed, drawnColor(t, screen, "line02"))
	assert.Equal(t, tcell.ColorGreen, drawnColor(t, screen, "LINE02"))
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
	assert.Contains(t, v.GetTable().GetTitle(), "README.md · unstaged")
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

func TestDiff_PaintsALargePatchInGrowingChunks(t *testing.T) {
	// given a 5200-line patch loaded with the chunk floor set low, so the chunk schedule decides the paint count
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

	// then the patch lands after a number of paints the row count's log sets, not its quotient: the fill doubles what it
	// paints, so a bigger patch costs a stepped wait at the front and one long paint at the back, never 52 rebuilds.
	require.Eventually(t, func() bool {
		return onLoopValue(t, a, func() int { return v.GetTable().GetRowCount() }) > bigPatchLines
	}, 20*time.Second, 5*time.Millisecond)
	assert.LessOrEqual(t, int(draws.Load()), 20, "the fill must not repaint every row it already painted")
	assert.Equal(t, diffChunk, newDiff(t).chunk, "a fresh view opens with the floor chunk, so the first frame stays fast")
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
	sizeDiffTable(v)

	return v
}

func launchDiffFile(t *testing.T, path string, staged bool) *Diff {
	t.Helper()
	a := newViewApp(t)
	v := newDiff(t)
	v.showFile(path, staged)
	require.NoError(t, a.inject(v, false))
	sizeDiffTable(v)

	return v
}

// sizeDiffTable gives the view the terminal every diff fixture draws into: the layout is planned against the viewport, so
// a test states the width it stands for.
func sizeDiffTable(v *Diff) {
	v.GetTable().SetRect(0, 0, fixtureWidth, fixtureHeight)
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

// hunkAnchor names where the cursor stands in the patch in the words a layout flip must preserve: the file, the hunk
// inside it, and how far into that hunk the cursor sits.
type hunkAnchor struct {
	file   string
	hunk   int
	offset int
}

func TestDiff_SideBySideFlipPaintsBothHalvesOfARewrite(t *testing.T) {
	// given
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	v := launchDiffCommit(t, f.second)

	// when the view flips to side by side
	pressDiffKey(t, v, ui.KeyS)

	// then the header names both halves and the rewrite reads left to right on one row, while a hunk header keeps the
	// unified text column
	assert.Equal(t, []string{"OLD", "TEXT", "NEW", "TEXT"}, diffHeaderNames(v, 4))
	assert.Contains(t, diffSideCells(v), diffSideRow{"2", "line02", "2", "LINE02"})
	assert.Contains(t, diffSideCells(v), diffSideRow{"", "@@ -1,5 +1,5 @@", "", ""})
}

func TestDiff_SideBySideFlipPutsAnAdditionOnItsOwnHalf(t *testing.T) {
	// given a worktree patch whose only change is an added line
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	writeFile(t, f.dir, "b.txt", "one\ntwo\nthree\n")
	v := launchDiffFile(t, "b.txt", false)

	// when
	pressDiffKey(t, v, ui.KeyS)

	// then the new half carries the line alone
	assert.Contains(t, diffSideCells(v), diffSideRow{"", "", "3", "three"})
}

// buildShiftedRepo commits four lines, then the same four under one added line, so every context row of the patch
// carries an old number the addition above has shifted by one.
func buildShiftedRepo(t *testing.T) (dir, rev string) {
	t.Helper()
	dir = t.TempDir()
	for _, args := range [][]string{
		{"init", "-q"},
		{"symbolic-ref", "HEAD", "refs/heads/main"},
		{"config", "user.name", "G1t Test"},
		{"config", "user.email", "test@example.com"},
		{"config", "commit.gpgsign", "false"},
	} {
		runGit(t, dir, args...)
	}
	writeFile(t, dir, "s.txt", numberedFile(4))
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "base")
	writeFile(t, dir, "s.txt", "head\n"+numberedFile(4))
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "shift the numbers")

	return dir, commitSHA(t, dir, "HEAD")
}

// TestDiff_SideBySideKeepsEachHalfOnItsOwnFilesLineNumbers pins what the trimmed halves still say: the left gutter is
// the old file's number and the right one the new file's, which differ once an added line above shifts them.
func TestDiff_SideBySideKeepsEachHalfOnItsOwnFilesLineNumbers(t *testing.T) {
	// given a patch that adds a line above four unchanged ones
	dir, rev := buildShiftedRepo(t)
	t.Chdir(dir)
	v := launchDiffCommit(t, rev)

	// when
	pressDiffKey(t, v, ui.KeyS)

	// then a context row carries the old number on the left and the new one on the right
	assert.Contains(t, diffSideCells(v), diffSideRow{"1", "line01", "2", "line01"})
	// and the added line carries the new number alone, with nothing standing over the old file's gutter
	assert.Contains(t, diffSideCells(v), diffSideRow{"", "", "1", "head"})
}

// ----------------------------------------------------------------------------
// Side-by-side: the two groups share the row.

const (
	sideNarrowWidth  = 80
	sideWideWidth    = 120
	sideScreenHeight = 24
	// sideMinHalf is the ruled floor for one half of the layout at an 80 column row: its own file's number gutter, the
	// cell after it, and its text column.
	sideMinHalf = 36
	// sideMinText is the floor for that half's text column: half of the room the two number gutters and the cells
	// between the four columns leave in an 80 column row, which is where the trimmed gutters went.
	sideMinText = 32

	// sideRenumberedLines, sideRenumberedCut and sideRenumberedChange build a patch whose old half counts in four digits
	// and whose new half counts in two: the wider old gutter used to leave its extra cells as a gap in front of the right
	// half instead of splitting the row evenly.
	sideRenumberedLines  = 1050
	sideRenumberedCut    = 1000
	sideRenumberedChange = 20

	// sideBracketTail keeps the bracketed fixture's changed line wider than half of an 80 column row.
	sideBracketTail = 60
)

// sideLongOld and sideLongNew are one rewritten line wider than half of an 80 column row, so each half of a
// side-by-side layout asks for the whole row and only a split lets both read at once.
var (
	sideLongOld    = "old line " + strings.Repeat("x", 100)
	sideLongNew    = "new line " + strings.Repeat("y", 100)
	sideBracketOld = "func f() []render.SideRes { return nil } // " + strings.Repeat("x", sideBracketTail)
	sideBracketNew = "func f() []render.SideRes { return nil } // " + strings.Repeat("y", sideBracketTail)
)

// buildLongLineRepo commits a file whose changed line is wider than half of an 80 column row, which is what the owner's
// patch holds when the two halves disappear.
func buildLongLineRepo(t *testing.T) (dir, rev string) {
	t.Helper()
	dir = t.TempDir()
	for _, args := range [][]string{
		{"init", "-q"},
		{"symbolic-ref", "HEAD", "refs/heads/main"},
		{"config", "user.name", "G1t Test"},
		{"config", "user.email", "test@example.com"},
		{"config", "commit.gpgsign", "false"},
	} {
		runGit(t, dir, args...)
	}
	writeFile(t, dir, "long.txt", "head\n"+sideLongOld+"\ntail\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "a long line")
	writeFile(t, dir, "long.txt", "head\n"+sideLongNew+"\ntail\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "an equally long line")

	return dir, commitSHA(t, dir, "HEAD")
}

// buildBracketRepo commits a file whose changed line carries Go brackets — a slice, a type parameter — which the clip
// has to count as the cells the draw prints: a bracket run it reads as a color tag would overrun the column it was given
// and push the right half off its half of the row.
func buildBracketRepo(t *testing.T) (dir, rev string) {
	t.Helper()
	dir = t.TempDir()
	for _, args := range [][]string{
		{"init", "-q"},
		{"symbolic-ref", "HEAD", "refs/heads/main"},
		{"config", "user.name", "G1t Test"},
		{"config", "user.email", "test@example.com"},
		{"config", "commit.gpgsign", "false"},
	} {
		runGit(t, dir, args...)
	}
	writeFile(t, dir, "br.txt", "head\n"+sideBracketOld+"\ntail\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "a bracketed line")
	writeFile(t, dir, "br.txt", "head\n"+sideBracketNew+"\ntail\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "an equally bracketed line")

	return dir, commitSHA(t, dir, "HEAD")
}

// buildRenumberedRepo commits a file git counts in four digits and then cuts it down to two, so the patch's old half
// carries four digit line numbers and its new half two: the two halves no longer need the same number gutter, which is
// where the split has to stay even.
func buildRenumberedRepo(t *testing.T) (dir, rev string) {
	t.Helper()
	dir = t.TempDir()
	for _, args := range [][]string{
		{"init", "-q"},
		{"symbolic-ref", "HEAD", "refs/heads/main"},
		{"config", "user.name", "G1t Test"},
		{"config", "user.email", "test@example.com"},
		{"config", "commit.gpgsign", "false"},
	} {
		runGit(t, dir, args...)
	}
	lines := make([]string, sideRenumberedLines)
	for i := range lines {
		lines[i] = fmt.Sprintf("line%04d", i+1)
	}
	writeFile(t, dir, "big.txt", strings.Join(lines, "\n")+"\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "a file git counts in four digits")
	kept := append([]string{}, lines[sideRenumberedCut:]...)
	kept[sideRenumberedChange] = "line1021 changed"
	writeFile(t, dir, "big.txt", strings.Join(kept, "\n")+"\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "cut down to two digits")

	return dir, commitSHA(t, dir, "HEAD")
}

// sideColumnWidths reports the cells each of the four columns asks for, which is the width the draw gives that column.
func sideColumnWidths(v *Diff) []int {
	widths := make([]int, 4)
	for row := range v.GetTable().GetRowCount() {
		for col := range 4 {
			cell := v.GetTable().GetCell(row, col)
			if cell == nil {
				continue
			}
			widths[col] = max(widths[col], tview.TaggedStringWidth(cell.Text))
		}
	}

	return widths
}

// sideColumns sums the four columns and the cells the draw keeps between them, which is the room the layout asks for.
func sideColumns(widths []int) int {
	return sumOf(widths) + len(widths) - 1
}

func sumOf(values []int) int {
	total := 0
	for _, value := range values {
		total += value
	}

	return total
}

func TestDiff_SideBySideFitsBothHalvesIntoAn80ColumnRow(t *testing.T) {
	// given a patch whose lines are wider than half the row, on an 80 column viewport
	dir, rev := buildLongLineRepo(t)
	t.Chdir(dir)
	v := launchDiffCommit(t, rev)
	v.GetTable().SetRect(0, 0, sideNarrowWidth, sideScreenHeight)

	// when
	pressDiffKey(t, v, ui.KeyS)

	// then the four columns and the three cells between them consume the row: neither half is off screen and no cell is
	// held back for a gutter the trimmed layout no longer draws
	widths := sideColumnWidths(v)
	_, _, room, _ := v.GetTable().GetInnerRect()
	assert.Equal(t, room, sideColumns(widths))
	// and the two halves are the same number of cells, the right one taking the odd cell the row cannot split
	left, right := columnHalfWidths(widths)
	assert.Equal(t, right, left)
	// and each half keeps at least the ruled thirty-six cells, its text column at least thirty-two
	assert.GreaterOrEqual(t, widths[diffSideTextCol], sideMinText)
	assert.GreaterOrEqual(t, left, sideMinHalf)
}

func TestDiff_SideBySideDrawsEqualHalvesAt80Columns(t *testing.T) {
	// given a patch whose old file's line numbers take four digits and whose new file's take two, on an 80 column row
	dir, rev := buildRenumberedRepo(t)
	t.Chdir(dir)
	v := launchDiffCommit(t, rev)
	v.GetTable().SetRect(0, 0, sideNarrowWidth, sideScreenHeight)

	// when
	pressDiffKey(t, v, ui.KeyS)
	screen := drawDiffScreen(t, v, sideNarrowWidth)

	// then the right half starts as many cells into the drawn row as the left half is wide, so the wider old gutter no
	// longer stands as a placeholder in front of the right half
	left, right := drawnHalfWidths(t, screen, v.GetTable(), sideNarrowWidth)
	assert.Equal(t, right, left)
	// and the drawn columns consume the row to the cell, with nothing left over for the columns the trim removed
	assert.Equal(t, v.GetTable().InnerWidth(), sideColumns(sideColumnWidths(v)))
}

func TestDiff_SideBySideDrawsEqualHalvesAt120Columns(t *testing.T) {
	// given the same patch on a 120 column row
	dir, rev := buildRenumberedRepo(t)
	t.Chdir(dir)
	v := launchDiffCommit(t, rev)
	v.GetTable().SetRect(0, 0, sideWideWidth, sideScreenHeight)

	// when
	pressDiffKey(t, v, ui.KeyS)
	screen := drawDiffScreen(t, v, sideWideWidth)

	// then the two halves are equal here too, and the row is consumed whole
	left, right := drawnHalfWidths(t, screen, v.GetTable(), sideWideWidth)
	assert.Equal(t, right, left)
	assert.Equal(t, v.GetTable().InnerWidth(), sideColumns(sideColumnWidths(v)))
}

func TestDiff_SideBySideCountsTheLinesBracketsAsCells(t *testing.T) {
	// given a patch whose changed line carries Go brackets — a slice, not a color tag
	dir, rev := buildBracketRepo(t)
	t.Chdir(dir)
	for _, width := range []int{sideNarrowWidth, sideWideWidth} {
		v := launchDiffCommit(t, rev)
		v.GetTable().SetRect(0, 0, width, sideScreenHeight)

		// when
		pressDiffKey(t, v, ui.KeyS)
		screen := drawDiffScreen(t, v, width)

		// then the clip fills its column, so neither half grows past its half of the row
		left, right := drawnHalfWidths(t, screen, v.GetTable(), width)
		assert.Equal(t, right, left, "at %d columns", width)
		assert.Equal(t, v.GetTable().InnerWidth(), sideColumns(sideColumnWidths(v)), "at %d columns", width)
	}
}

// drawnHalfWidths reads the two halves of the drawn side-by-side header off the frame: the cells from the left half's
// first column up to the right half's, and from there to the last cell of the row.
func drawnHalfWidths(t *testing.T, screen tcell.SimulationScreen, table *Table, width int) (left, right int) {
	t.Helper()
	header := drawnRowLine(t, screen, table, 0, width)
	x0, _, room, _ := table.GetInnerRect()
	oldAt, newAt := drawnColumnOf(t, header, "OLD"), drawnColumnOf(t, header, "NEW")
	require.Less(t, oldAt, newAt, "the right half stands right of the left one: %q", header)

	return newAt - oldAt, x0 + room - newAt
}

// drawnColumnOf reports the cell a text starts on in a drawn row; the frame is drawn in wide runes and a byte offset would
// count three cells for its corners.
func drawnColumnOf(t *testing.T, line, text string) int {
	t.Helper()
	at := strings.Index(line, text)
	require.GreaterOrEqual(t, at, 0, "the drawn row names %q: %q", text, line)

	return tview.TaggedStringWidth(line[:at])
}

// columnHalfWidths reports the two halves of a side-by-side row from the cells its four columns take: the left half runs
// from its own gutter to the cell before the right half's, and the right half from there to the end of the row.
func columnHalfWidths(widths []int) (left, right int) {
	return widths[diffSideOldNoCol] + widths[diffSideTextCol] + 2,
		widths[diffSideNewNoCol] + widths[diffSideNewTextCol] + 1
}

func TestDiff_SideBySideDrawsBothGroupsAt80Columns(t *testing.T) {
	// given a side-by-side view of a patch whose lines are wider than half of an 80 column row
	dir, rev := buildLongLineRepo(t)
	t.Chdir(dir)
	v := launchDiffCommit(t, rev)
	v.GetTable().SetRect(0, 0, sideNarrowWidth, sideScreenHeight)
	pressDiffKey(t, v, ui.KeyS)

	// when the view is drawn on an 80 column terminal
	screen := drawDiffScreen(t, v, sideNarrowWidth)

	// then the header names both halves on the one drawn row, the left OLD over its TEXT and the right NEW over its
	// TEXT, in order, with no gutter standing in for the other half's file
	header := drawnRowLine(t, screen, v.GetTable(), 0, sideNarrowWidth)
	assert.Equal(t, 1, strings.Count(header, "OLD"))
	assert.Equal(t, 1, strings.Count(header, "NEW"))
	starts := headerGroupStarts(t, header)
	// and each half is at least the ruled thirty-six cells wide, so the second one is a column group and not an edge case
	assert.GreaterOrEqual(t, starts[2]-starts[0], sideMinHalf)
	// and the rewritten line shows its old half left of the second group and its new half inside it
	row := drawnLineShowing(t, screen, sideNarrowWidth, sideLongOld[:12])
	assert.LessOrEqual(t, strings.Index(row, sideLongOld[:12]), starts[2])
	assert.GreaterOrEqual(t, strings.Index(row, sideLongNew[:12]), starts[2])
	// and both halves say they were cut rather than stopping bare
	assert.Equal(t, 2, strings.Count(row, ellipsisMark))
}

func TestDiff_SideBySideDrawsBothGroupsAt120Columns(t *testing.T) {
	// given the same patch on a 120 column row, where each half has room to spare
	dir, rev := buildLongLineRepo(t)
	t.Chdir(dir)
	v := launchDiffCommit(t, rev)
	v.GetTable().SetRect(0, 0, sideWideWidth, sideScreenHeight)
	pressDiffKey(t, v, ui.KeyS)

	// when the view is drawn on a 120 column terminal
	screen := drawDiffScreen(t, v, sideWideWidth)

	// then both halves are on the row, in order, and each of them holds at least half the extra room
	header := drawnRowLine(t, screen, v.GetTable(), 0, sideWideWidth)
	starts := headerGroupStarts(t, header)
	assert.GreaterOrEqual(t, starts[2]-starts[0], sideMinHalf+20)
	// and the rewritten line reads left to right across the two halves
	row := drawnLineShowing(t, screen, sideWideWidth, sideLongOld[:12])
	assert.LessOrEqual(t, strings.Index(row, sideLongOld[:12]), starts[2])
	assert.GreaterOrEqual(t, strings.Index(row, sideLongNew[:12]), starts[2])
}

func TestDiff_SideBySideRefitsBothHalvesWhenTheViewportNarrows(t *testing.T) {
	// given a side-by-side view laid out for a 120 column row
	dir, rev := buildLongLineRepo(t)
	t.Chdir(dir)
	v := launchDiffCommit(t, rev)
	v.GetTable().SetRect(0, 0, sideWideWidth, sideScreenHeight)
	pressDiffKey(t, v, ui.KeyS)
	wide := sideColumnWidths(v)[diffSideTextCol]

	// when the terminal narrows to 80 columns and the view draws
	v.GetTable().SetRect(0, 0, sideNarrowWidth, sideScreenHeight)
	_ = drawDiffScreen(t, v, sideNarrowWidth)

	// then the halves are split again for the row they now have, and both of them still fit it
	widths := sideColumnWidths(v)
	_, _, room, _ := v.GetTable().GetInnerRect()
	assert.Less(t, widths[diffSideTextCol], wide)
	assert.LessOrEqual(t, sideColumns(widths), room)
}

// headerGroupStarts reports where each of the four side-by-side headers starts on a drawn header row, so a test can name
// the two half boundaries.
func headerGroupStarts(t *testing.T, header string) []int {
	t.Helper()
	names := []string{"OLD", "TEXT", "NEW", "TEXT"}
	starts := make([]int, 0, len(names))
	at := 0
	for _, name := range names {
		next := strings.Index(header[at:], name)
		require.GreaterOrEqual(t, next, 0, "the drawn header row names %v: %q", names, header)
		at += next
		starts = append(starts, at)
		at++
	}

	return starts
}

func TestDiff_SideBySideMarksOnlyTheRowTheViewportCuts(t *testing.T) {
	// given a side-by-side patch whose added half holds a 200-cell line beside short ones
	v := launchWideDiff(t)
	pressDiffKey(t, v, ui.KeyS)
	table := v.GetTable()
	table.SetRect(0, 0, wrapScreenWidth, wrapScreenHeight)

	// when the viewport is drawn
	screen := drawTable(t, table, wrapScreenWidth)

	// then the row the viewport cuts ends its new half with exactly one marker
	wide := table.GetCell(diffSideNewRow(t, v, wideLine[:16]), diffSideNewTextCol).Text
	assert.Equal(t, 1, strings.Count(wide, ellipsisMark), wide)
	// and the short line next to it keeps its whole text and carries none
	short := table.GetCell(diffSideNewRow(t, v, "line02"), diffSideNewTextCol).Text
	assert.Equal(t, "line02", strings.TrimRight(short, " "))
	assert.NotContains(t, drawnLineShowing(t, screen, wrapScreenWidth, "line02"), ellipsisMark)
	// and the old half of a hunk header, which holds nothing at this width, is left clean
	assert.NotContains(t, drawnLineShowing(t, screen, wrapScreenWidth, "@@ -1,4 +1,4 @@"), ellipsisMark)
}

// diffSideNewRow is the side-by-side row whose new half starts with text.
func diffSideNewRow(t *testing.T, v *Diff, text string) int {
	t.Helper()
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		cell := v.GetTable().GetCell(row, diffSideNewTextCol)
		if cell != nil && strings.HasPrefix(strings.TrimRight(cell.Text, " "), text) {
			return row
		}
	}
	require.FailNowf(t, "side-by-side row not found", "text %q", text)

	return 0
}

func TestDiff_SideBySideFlipKeepsTheCursorOnTheSameHunk(t *testing.T) {
	// given a three hunk patch with the cursor two rows into the second hunk
	dir, rev := buildThreeHunkRepo(t)
	t.Chdir(dir)
	v := launchDiffCommit(t, rev)
	hunks := v.hunkRows()
	require.Len(t, hunks, 3)
	v.GetTable().Select(hunks[1]+2, 0)
	before := diffCursorAnchor(t, v)

	// when
	pressDiffKey(t, v, ui.KeyS)

	// then the cursor is on the same file and hunk, within two rows of where it was
	after := diffCursorAnchor(t, v)
	assert.Equal(t, before.file, after.file)
	assert.Equal(t, before.hunk, after.hunk)
	assert.InDelta(t, before.offset, after.offset, 2)
}

func TestDiff_SideBySideFlipBackKeepsTheCursorOnTheSameHunk(t *testing.T) {
	// given a side by side view of a three hunk patch, cursor two rows into the last hunk
	dir, rev := buildThreeHunkRepo(t)
	t.Chdir(dir)
	v := launchDiffCommit(t, rev)
	pressDiffKey(t, v, ui.KeyS)
	hunks := v.hunkRows()
	require.Len(t, hunks, 3)
	v.GetTable().Select(hunks[2]+2, 0)
	before := diffCursorAnchor(t, v)

	// when the view flips back to unified
	pressDiffKey(t, v, ui.KeyS)

	// then the cursor held its place
	after := diffCursorAnchor(t, v)
	assert.Equal(t, before.file, after.file)
	assert.Equal(t, before.hunk, after.hunk)
	assert.InDelta(t, before.offset, after.offset, 2)
}

func TestDiff_WordDiffJoinsTheSideBySideFlip(t *testing.T) {
	// given a commit diff with word diff on
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	v := launchDiffCommit(t, f.second)
	pressDiffKey(t, v, ui.KeyW)
	unifiedTokens := diffRowTexts(v)

	// when s is pressed, which the owner's combine order allows in both directions
	pressDiffKey(t, v, ui.KeyS)

	// then the flip lands in the two column layout, the token row is split onto its own halves, and no refusal stands in
	// the way of the flip
	assert.Equal(t, 4, v.GetTable().GetColumnCount())
	assert.Contains(t, diffSideCells(v), diffSideRow{"2", "[red]line02[-]", "2", "[green]LINE02[-]"})
	assert.NotContains(t, flashText(t, v), "unified-only")
	// and the unified word row it left behind still reads merged, so the layout change is the only difference
	assert.Contains(t, unifiedTokens, "[red]line02[-][green]LINE02[-]")
}

func TestDiff_SideBySideStagesTheSameRefsAsUnified(t *testing.T) {
	// given a worktree patch with the cursor parked on its hunk
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	writeFile(t, f.dir, "a.txt", replaceFileLines(readFile(t, f.dir, "a.txt"), map[int]string{3: "LINE03"}))
	v := launchDiffFile(t, "a.txt", false)
	v.GetTable().Select(v.hunkRows()[0], 0)
	unified := v.SelectedLines()

	// when the view flips and the same hunk is picked again
	pressDiffKey(t, v, ui.KeyS)
	v.GetTable().Select(v.hunkRows()[0], 0)

	// then the layout does not change which patch lines the selection names
	require.NotEmpty(t, unified)
	assert.Equal(t, unified, v.SelectedLines())
}

// diffSideCells is the side by side layout as the table paints it: both halves of every row.
func diffSideCells(v *Diff) []diffSideRow {
	rows := make([]diffSideRow, 0, v.GetTable().GetRowCount())
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		cells := make(diffSideRow, 0, 4)
		for col := range 4 {
			cells = append(cells, strings.TrimSpace(v.GetTable().GetCell(row, col).Text))
		}
		rows = append(rows, cells)
	}

	return rows
}

type diffSideRow []string

// diffSideTexts lists one side-by-side text column of every row, which is where a half's patch line reads.
func diffSideTexts(v *Diff, col int) []string {
	texts := make([]string, 0, v.GetTable().GetRowCount())
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		texts = append(texts, strings.TrimSpace(v.GetTable().GetCell(row, col).Text))
	}

	return texts
}

// diffHeaderNames lists the column names the loaded layout drew in its header row; the row carries the header style as
// tags, so they come off before the names are compared.
func diffHeaderNames(v *Diff, cols int) []string {
	names := make([]string, 0, cols)
	for col := range cols {
		names = append(names, stripHeaderTags(v.GetTable().GetCell(0, col).Text))
	}

	return names
}

func stripHeaderTags(text string) string {
	var out strings.Builder
	for text != "" {
		open := strings.Index(text, "[")
		if open < 0 {
			out.WriteString(text)
			break
		}
		out.WriteString(text[:open])
		closing := strings.Index(text[open:], "]")
		if closing < 0 {
			out.WriteString(text[open:])
			break
		}
		text = text[open+closing+1:]
	}

	return strings.TrimSpace(out.String())
}

// diffCursorAnchor reads the cursor's file, hunk, and offset inside that hunk off the drawn table.
func diffCursorAnchor(t *testing.T, v *Diff) hunkAnchor {
	t.Helper()
	row := v.GetTable().GetSelectedRowIndex()
	id, ok := v.GetTable().GetRowID(row)
	require.True(t, ok, "the cursor sits on no row")
	file, _, ok := strings.Cut(id, ":")
	require.True(t, ok, "row id %q carries no file", id)
	hunk := -1
	for i, header := range v.hunkRows() {
		if header <= row {
			hunk = i
		}
	}
	require.GreaterOrEqual(t, hunk, 0, "the cursor sits above the first hunk")

	return hunkAnchor{file: file, hunk: hunk, offset: row - v.hunkRows()[hunk]}
}

// buildThreeHunkRepo commits a forty line file and rewrites one line in each third of it, which git prints as three
// separate hunks.
func buildThreeHunkRepo(t *testing.T) (dir, rev string) {
	t.Helper()
	dir = t.TempDir()
	for _, args := range [][]string{
		{"init", "-q"},
		{"symbolic-ref", "HEAD", "refs/heads/main"},
		{"config", "user.name", "G1t Test"},
		{"config", "user.email", "test@example.com"},
		{"config", "commit.gpgsign", "false"},
	} {
		runGit(t, dir, args...)
	}
	writeFile(t, dir, "c.txt", numberedFile(40))
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "base")
	writeFile(t, dir, "c.txt", replaceFileLines(numberedFile(40), map[int]string{3: "LINE03", 18: "LINE18", 33: "LINE33"}))
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "three hunks")

	return dir, commitSHA(t, dir, "HEAD")
}

func TestDiff_HintsTheSideBySideToggle(t *testing.T) {
	// given
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	v := launchDiffCommit(t, f.second)

	// when
	hints := v.Hints()

	// then s is offered, in words, and it is not a key that destroys work
	var found bool
	for _, h := range hints {
		if h.Mnemonic != tcell.KeyNames[ui.KeyS] {
			continue
		}
		found = true
		assert.Equal(t, "Side-by-side", h.Description)
		assert.True(t, h.Visible)
		assert.False(t, h.Dangerous)
	}
	assert.True(t, found, "s is bound but not hinted")
}

func TestDiff_SideBySideWordDiffRendersTheTokenRowInBothHalves(t *testing.T) {
	// given a side by side view
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	v := launchDiffCommit(t, f.second)
	pressDiffKey(t, v, ui.KeyS)

	// when word diff is turned on from there
	pressDiffKey(t, v, ui.KeyW)

	// then the token row keeps the four columns and splits onto both halves: the removed word in the left text column,
	// styled as the deletion it is, and the added word in the right one, styled as the addition
	assert.Equal(t, []string{"OLD", "TEXT", "NEW", "TEXT"}, diffHeaderNames(v, 4))
	assert.Contains(t, diffSideCells(v), diffSideRow{"2", "[red]line02[-]", "2", "[green]LINE02[-]"})
	assert.Contains(t, diffSideTexts(v, diffSideTextCol), "[red]line02[-]")
	assert.Contains(t, diffSideTexts(v, diffSideNewTextCol), "[green]LINE02[-]")
}

func TestDiff_SideBySideWordDiffPaintsTheOldTokensRedAndTheNewOnesGreen(t *testing.T) {
	// given the combined view of the commit that rewrites one word, drawn at 80 columns
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	v := launchDiffCommit(t, f.second)
	pressDiffKey(t, v, ui.KeyS)
	pressDiffKey(t, v, ui.KeyW)
	v.GetTable().SetRect(0, 0, wrapScreenWidth, wrapScreenHeight)

	// when
	screen := drawDiffScreen(t, v, wrapScreenWidth)

	// then the removed word is painted red in the left half and the added one green in the right half, which is the same
	// per-span styling the unified word row carries
	assert.Equal(t, tcell.ColorRed, drawnColor(t, screen, "line02"))
	assert.Equal(t, tcell.ColorGreen, drawnColor(t, screen, "LINE02"))
}

// diffCycleKeys is the cycle the owner reported: the two display toggles pressed in turn, so every layout meets every
// word mode and a round trip comes back to the layout it left.
func diffCycleKeys() []tcell.Key {
	return []tcell.Key{ui.KeyS, ui.KeyW, ui.KeyS, ui.KeyW, ui.KeyS}
}

// diffCycleWidth is the viewport the cycle is drawn in: wide enough for two halves of a patch whose numbers are two cells.
const diffCycleWidth = 120

// diffCycleDump writes the drawn table as the cycle's golden: the header names, then every cell of every row, so one step
// pins the layout (how many columns, which names) together with the text that landed in them.
func diffCycleDump(v *Diff) string {
	cols := v.GetTable().GetColumnCount()
	var out strings.Builder
	for row := range v.GetTable().GetRowCount() {
		fields := make([]string, 0, cols)
		for col := range cols {
			fields = append(fields, strings.TrimRight(v.GetTable().GetCell(row, col).Text, " "))
		}
		if row == 0 {
			fields = diffHeaderNames(v, cols)
		}
		out.WriteString(strings.Join(fields, " | "))
		out.WriteString("\n")
	}

	return out.String()
}

// diffCursorRow is every cell of the row under the cursor, which is how a test names the patch line it stands on in any
// layout: a patch line reads in whichever column the layout puts it.
func diffCursorRow(t *testing.T, v *Diff) []string {
	t.Helper()
	row := v.GetTable().GetSelectedRowIndex()
	require.Positive(t, row, "the cursor sits on no row")
	cells := make([]string, 0, v.GetTable().GetColumnCount())
	for col := range v.GetTable().GetColumnCount() {
		cells = append(cells, strings.TrimSpace(v.GetTable().GetCell(row, col).Text))
	}

	return cells
}

// launchCycleDiff opens the three hunk patch at the cycle's viewport, with the cursor parked on the given hunk's header,
// which is the patch position the whole cycle must hold.
func launchCycleDiff(t *testing.T, hunk int) (view *Diff, header string) {
	t.Helper()
	dir, rev := buildThreeHunkRepo(t)
	t.Chdir(dir)
	v := launchDiffCommit(t, rev)
	v.GetTable().SetRect(0, 0, diffCycleWidth, wrapScreenHeight)
	hunks := v.hunkRows()
	require.Len(t, hunks, 3)
	header = ""
	for col := range v.GetTable().GetColumnCount() {
		if text := strings.TrimSpace(v.GetTable().GetCell(hunks[hunk], col).Text); strings.HasPrefix(text, "@@") {
			header = text
		}
	}
	require.NotEmpty(t, header, "the hunk header reads in one of the layout's columns")
	v.GetTable().Select(hunks[hunk], 0)

	return v, header
}

func TestDiff_SideBySideWordDiffCycleRendersEveryStepAsGolden(t *testing.T) {
	// given the three hunk patch with the cursor on the second hunk header
	v, _ := launchCycleDiff(t, 1)
	steps := []struct {
		golden string
		cols   int
	}{
		{"cycle-sbs", 4},
		{"cycle-sbs-word", 4},
		{"cycle-unified-word", 3},
		{"cycle-unified", 3},
		{"cycle-sbs-again", 4},
	}
	keys := diffCycleKeys()
	require.Len(t, keys, len(steps))

	// when every toggle of the cycle is pressed
	for i, key := range keys {
		pressDiffKey(t, v, key)

		// then the step lands in the layout its own toggles name, drawn as its golden
		assert.Equalf(t, steps[i].cols, v.GetTable().GetColumnCount(), "step %d (%s) layout", i+1, steps[i].golden)
		assertDiffGolden(t, steps[i].golden, diffCycleDump(v))
	}
}

func TestDiff_SideBySideWordDiffCycleKeepsTheCursorOnTheSameHunk(t *testing.T) {
	// given the three hunk patch with the cursor on the last hunk header
	v, header := launchCycleDiff(t, 2)

	// when every toggle of the cycle is pressed
	for i, key := range diffCycleKeys() {
		pressDiffKey(t, v, key)

		// then the cursor still stands on the hunk header it was parked on
		assert.Containsf(t, diffCursorRow(t, v), header, "step %d moved the cursor off its hunk", i+1)
	}
}

func TestDiff_SideBySideWordDiffCycleIsOrderIndependent(t *testing.T) {
	// given two views of the same patch, parked on the same hunk, one cycling s first and one w first
	sFirst, _ := launchCycleDiff(t, 1)
	wFirst, _ := launchCycleDiff(t, 1)
	swRoundTrip, _ := launchCycleDiff(t, 1)
	wsRoundTrip, _ := launchCycleDiff(t, 1)

	// when each pair takes the same toggles in the other order
	pressDiffKey(t, sFirst, ui.KeyS)
	pressDiffKey(t, sFirst, ui.KeyW)
	pressDiffKey(t, wFirst, ui.KeyW)
	pressDiffKey(t, wFirst, ui.KeyS)
	for _, key := range diffRoundTripKeys() {
		pressDiffKey(t, swRoundTrip, key)
	}
	for _, key := range diffRoundTripKeys() {
		pressDiffKey(t, wsRoundTrip, key)
	}

	// then (s,w) lands where (w,s) lands - the combined two column view - and the four toggle round trip lands where its
	// mirror image does, back in the unified layout
	assert.Equal(t, diffCycleDump(wFirst), diffCycleDump(sFirst), "the state after (s,w) is the state after (w,s)")
	assert.Equal(t, 4, sFirst.GetTable().GetColumnCount())
	assert.Equal(t, diffCycleDump(wsRoundTrip), diffCycleDump(swRoundTrip), "the state after (s,w,s,w) is the state after (w,s,w,s)")
	assert.Equal(t, 3, swRoundTrip.GetTable().GetColumnCount())
}

// diffRoundTripKeys is the four toggle cycle both orders walk, so the round trip and its mirror image meet in one state.
func diffRoundTripKeys() []tcell.Key {
	return []tcell.Key{ui.KeyS, ui.KeyW, ui.KeyS, ui.KeyW}
}

// diffToggleOrder is one sequence of display toggles the owner's report walks, named so a failed step says which order it
// was in.
type diffToggleOrder struct {
	name string
	keys []tcell.Key
}

// diffToggleOrders names the toggle sequences, each from the same plain unified diff: the two orders that reach the
// combined two column view, and the four toggle round trips that leave it again.
func diffToggleOrders() []diffToggleOrder {
	return []diffToggleOrder{
		{"s-then-w", []tcell.Key{ui.KeyS, ui.KeyW}},
		{"w-then-s", []tcell.Key{ui.KeyW, ui.KeyS}},
		{"s-w-s-w", diffRoundTripKeys()},
		{"w-s-w-s", []tcell.Key{ui.KeyW, ui.KeyS, ui.KeyW, ui.KeyS}},
	}
}

func TestDiff_ToggleCycleRefillsTheFullWidthInEveryOrder(t *testing.T) {
	// given the 200-cell line, whose row reaches the clip edge of whichever layout draws it
	for _, order := range diffToggleOrders() {
		for _, width := range []int{sideNarrowWidth, sideWideWidth} {
			v := launchWideDiff(t)
			v.GetTable().SetRect(0, 0, width, wrapScreenHeight)
			for step, key := range order.keys {
				// when the next toggle of the order is pressed and the view draws
				pressDiffKey(t, v, key)
				screen := drawDiffScreen(t, v, width)

				// then the drawn row spans the full inner width: no toggle leaves half the window blank
				ink, edge := drawnInkEnd(t, screen, v.GetTable(), width, widePatchBody)
				assert.GreaterOrEqualf(t, ink, edge-1, "%s at %d columns, step %d (%s)",
					order.name, width, step+1, tcell.KeyNames[key])
				// and a two column layout consumes the row with its own four columns
				if v.GetTable().GetColumnCount() == 4 {
					assert.Equalf(t, v.GetTable().InnerWidth(), sideColumns(sideColumnWidths(v)),
						"%s at %d columns, step %d (%s)", order.name, width, step+1, tcell.KeyNames[key])
				}
			}
		}
	}
}

// drawnInkEnd is the last cell of the drawn row showing the given text that the frame paints a glyph on, together with
// that row's last inner cell, which is how a test reads whether a layout used the whole window or stopped at half of it.
func drawnInkEnd(t *testing.T, screen tcell.SimulationScreen, table *Table, width int, text string) (ink, edge int) {
	t.Helper()
	x0, _, room, _ := table.GetInnerRect()
	for y := range wrapScreenHeight {
		if !strings.Contains(drawnLine(screen, y, width), text) {
			continue
		}
		ink = x0 - 1
		for x := x0; x < x0+room; x++ {
			if r, _, _, _ := screen.GetContent(x, y); r != ' ' {
				ink = x
			}
		}

		return ink, x0 + room - 1
	}
	require.FailNowf(t, "row not drawn", "text %q", text)

	return 0, 0
}

func TestDiff_ToggleCycleKeepsTheCursorInEveryOrder(t *testing.T) {
	// given a view per toggle order, each parked on the second hunk header
	for _, order := range diffToggleOrders() {
		v, header := launchCycleDiff(t, 1)

		for step, key := range order.keys {
			// when the next toggle of the order is pressed
			pressDiffKey(t, v, key)

			// then the cursor still stands on the hunk header it was parked on, in the combined layout as in any other
			assert.Containsf(t, diffCursorRow(t, v), header, "%s step %d (%s)", order.name, step+1, tcell.KeyNames[key])
		}
	}
}

func TestDiff_WordDiffToggleKeepsTheCursorOnTheSameHunk(t *testing.T) {
	// given the three hunk patch, with the cursor on the last hunk header
	v, header := launchCycleDiff(t, 2)

	// when the word diff is turned on
	pressDiffKey(t, v, ui.KeyW)

	// then the cursor stays on the hunk header it was parked on, which the rows above it collapsing must not move
	assert.Contains(t, diffCursorRow(t, v), header)
}

func TestDiff_SideBySideKeepsAWordDiffRowsOwnLineNumbers(t *testing.T) {
	// given a side-by-side view of a rewrite
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	v := launchDiffCommit(t, f.second)
	pressDiffKey(t, v, ui.KeyS)

	// when the word diff is turned on from there
	pressDiffKey(t, v, ui.KeyW)

	// then the token row keeps its own file's line number in each half's gutter, and each half carries its own side of
	// the tokens, so the round trip blanks neither the numbers nor the new half
	assert.Contains(t, diffSideCells(v), diffSideRow{"2", "[red]line02[-]", "2", "[green]LINE02[-]"})
}

func TestDiff_StagedDiffInheritsTheSideBySideLayout(t *testing.T) {
	// given the staged side of a path that is also modified again in the worktree
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	v := launchDiffFile(t, "README.md", true)
	require.Contains(t, diffRowTexts(v), "+staged")

	// when
	pressDiffKey(t, v, ui.KeyS)

	// then the same pairing path lays the staged patch out, and the staged side still shows its own line
	assert.Equal(t, []string{"OLD", "TEXT", "NEW", "TEXT"}, diffHeaderNames(v, 4))
	assert.Contains(t, diffSideCells(v), diffSideRow{"1", "base", "1", "staged"})
}

func TestDiff_SideBySideLineModePicksTheSameChangedLine(t *testing.T) {
	// given a worktree patch and line mode on, with the cursor on the rewritten line's deletion row
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	writeFile(t, f.dir, "a.txt", replaceFileLines(readFile(t, f.dir, "a.txt"), map[int]string{3: "LINE03"}))
	v := launchDiffFile(t, "a.txt", false)
	pressDiffKey(t, v, ui.KeyA)
	selectDiffRowText(t, v, "-line03")
	unified := v.SelectedLines()
	require.Len(t, unified, 2)

	// when the view flips and the same change is picked again, on the paired row
	pressDiffKey(t, v, ui.KeyS)
	selectDiffPair(t, v, "line03", "LINE03")

	// then line mode names the deletion and the addition exactly as it did in the unified layout
	assert.Equal(t, unified, v.SelectedLines())
}

func TestDiff_LineModeStagingOnACombinedTokenRowNamesTheSameRefs(t *testing.T) {
	// given a worktree patch whose whole change is one added line, read with the word diff in line mode, with the cursor
	// on its token row
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	writeFile(t, f.dir, "a.txt", readFile(t, f.dir, "a.txt")+"LINE06\n")
	v := launchDiffFile(t, "a.txt", false)
	pressDiffKey(t, v, ui.KeyA)
	pressDiffKey(t, v, ui.KeyW)
	selectDiffRowText(t, v, "[green]LINE06[-]")
	unified := v.SelectedLines()
	require.NotEmpty(t, unified)

	// when the combined layout is drawn and the same token row is picked there
	pressDiffKey(t, v, ui.KeyS)
	selectDiffPair(t, v, "", "[green]LINE06[-]")

	// then line mode names the same patch lines the unified token row named, so the combined layout does not move what
	// the staging keys would write
	assert.Equal(t, unified, v.SelectedLines())
}

// selectDiffRowText parks the cursor on the first row whose text column is the given one.
func selectDiffRowText(t *testing.T, v *Diff, text string) {
	t.Helper()
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		if strings.TrimSpace(v.GetTable().GetCell(row, 2).Text) == text {
			v.GetTable().Select(row, 0)

			return
		}
	}
	require.FailNowf(t, "patch row not found", "text %q", text)
}

// selectDiffPair parks the cursor on the side-by-side row that holds both halves.
func selectDiffPair(t *testing.T, v *Diff, oldText, newText string) {
	t.Helper()
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		left := strings.TrimSpace(v.GetTable().GetCell(row, 1).Text)
		right := strings.TrimSpace(v.GetTable().GetCell(row, 3).Text)
		if left == oldText && right == newText {
			v.GetTable().Select(row, 0)

			return
		}
	}
	require.FailNowf(t, "paired row not found", "%q / %q", oldText, newText)
}

// ----------------------------------------------------------------------------
// Wrap..

const (
	wrapScreenWidth  = 80
	wrapScreenHeight = 40
	wrapWideWidth    = 200
)

// wideLine is the 200-cell fixture line the wrap ACs measure: a repeating pattern, so a golden can name where each
// physical row starts, and no spaces, so every row is exactly the column width.
var wideLine = strings.Repeat("abcdefghij", wrapWideWidth/10)

// widePatchHead is the head of the wide line's added patch row: after a wrap the row is cut at the column width, so a row
// lookup matches on this and not on the whole line.
const widePatchHead = "+abcdefghij"

// widePatchBody is widePatchHead without the patch's own marker, which is how the wide line reads in a two column layout,
// where the tokens carry no +/- prefix of their own.
const widePatchBody = "abcdefghij"

// wrapIndentText is the ruled continuation prefix: two spaces and the continuation mark.
func wrapIndentText() string {
	return render.WrapIndent
}

// launchWideDiff opens the worktree diff of a file whose first line was replaced by the 200-cell fixture line.
func launchWideDiff(t *testing.T) *Diff {
	t.Helper()
	t.Chdir(buildStageRepo(t, map[int]string{1: wideLine}))

	return launchDiffFile(t, stageFile, false)
}

// wrapPieces returns the texts the wide line is painted as: the row holding its own start, then every following row that
// carries the same row identity.
func wrapPieces(t *testing.T, v *Diff) []string {
	t.Helper()

	return wrapPiecesFrom(t, v, widePatchHead)
}

// wrapPiecesFrom is wrapPieces for a line whose first cell is painted with a color tag rather than the raw start.
func wrapPiecesFrom(t *testing.T, v *Diff, head string) []string {
	t.Helper()
	first := diffRowWith(t, v, head)
	id, ok := v.GetTable().GetRowID(first)
	require.True(t, ok)
	pieces := []string{wrapCellText(t, v, first)}
	for row := first + 1; row < v.GetTable().GetRowCount(); row++ {
		next, ok := v.GetTable().GetRowID(row)
		if !ok || next != id {
			break
		}
		pieces = append(pieces, wrapCellText(t, v, row))
	}

	return pieces
}

func wrapCellText(t *testing.T, v *Diff, row int) string {
	t.Helper()

	return strings.TrimRight(v.GetTable().GetCell(row, 2).Text, " ")
}

// drawDiffScreen draws the view the way the app does, through its own Draw, so a reflow is exercised and not simulated.
func drawDiffScreen(t *testing.T, v *Diff, width int) tcell.SimulationScreen {
	t.Helper()
	screen := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, screen.Init())
	t.Cleanup(screen.Fini)
	screen.SetSize(width, wrapScreenHeight)
	v.Draw(screen)

	return screen
}

func TestDiff_WrapPaintsALongLineAsPhysicalRowsAt80Columns(t *testing.T) {
	// given a worktree diff whose changed line is 200 cells wide, on an 80-column viewport
	v := launchWideDiff(t)
	v.GetTable().SetRect(0, 0, wrapScreenWidth, wrapScreenHeight)

	// when
	pressDiffKey(t, v, ui.KeyL)

	// then the line is painted as four physical rows, none of them wider than the column, the change marker on the first
	// and the indent on every continuation, and no cell of the line is lost
	pieces := wrapPieces(t, v)
	require.Len(t, pieces, 4)
	assert.Equal(t, "+", pieces[0][:1])
	column := v.GetTable().TextWidth(diffOldCol, diffNewCol)
	for i, piece := range pieces {
		assert.LessOrEqual(t, tview.TaggedStringWidth(piece), column, "physical row %d overflows the column", i)
	}
	for i, piece := range pieces[1:] {
		require.True(t, strings.HasPrefix(piece, wrapIndentText()), "continuation %d carries the indent", i)
		assert.NotEmpty(t, strings.TrimPrefix(piece, wrapIndentText()), "continuation %d carries content", i)
	}
	joined := pieces[0]
	for _, piece := range pieces[1:] {
		joined += strings.TrimPrefix(piece, wrapIndentText())
	}
	assert.Equal(t, "+"+wideLine, joined)
}

func TestDiff_WrapKeepsTheLineNumberOnTheFirstPhysicalRowOnly(t *testing.T) {
	// given the wrapped worktree diff on an 80-column viewport
	v := launchWideDiff(t)
	v.GetTable().SetRect(0, 0, wrapScreenWidth, wrapScreenHeight)
	pressDiffKey(t, v, ui.KeyL)
	first := diffRowWith(t, v, widePatchHead)
	require.Len(t, wrapPieces(t, v), 4)

	// when the gutters of the physical rows are read
	gutters := make([][]string, 0, 4)
	for row := first; row < first+4; row++ {
		gutters = append(gutters, []string{
			strings.TrimSpace(v.GetTable().GetCell(row, 0).Text),
			strings.TrimSpace(v.GetTable().GetCell(row, 1).Text),
		})
	}

	// then only the first physical row carries a line number
	assert.Equal(t, []string{"", "1"}, gutters[0])
	for i, gutter := range gutters[1:] {
		assert.Equal(t, []string{"", ""}, gutter, "continuation %d carries a gutter cell", i)
	}
}

func TestDiff_WrapOffRestoresOneRowPerPatchLine(t *testing.T) {
	// given a wrapped diff and the row count it paints
	v := launchWideDiff(t)
	v.GetTable().SetRect(0, 0, wrapScreenWidth, wrapScreenHeight)
	pressDiffKey(t, v, ui.KeyL)
	wrapped := v.GetTable().GetRowCount()

	// when the wrap is turned off again
	pressDiffKey(t, v, ui.KeyL)

	// then every patch line is back to one row and the long line is clipped as it was before
	assert.Len(t, wrapPieces(t, v), 1)
	assert.Equal(t, wrapped-3, v.GetTable().GetRowCount())
}

func TestDiff_WrapOffLeavesTheClipMarkerOnALongLine(t *testing.T) {
	// given a wide viewport where the 200-cell line clips at the column edge
	v := launchWideDiff(t)
	v.GetTable().SetRect(0, 0, wrapScreenWidth, wrapScreenHeight)
	pressDiffKey(t, v, ui.KeyL)
	pressDiffKey(t, v, ui.KeyL)

	// when the view draws
	screen := drawDiffScreen(t, v, wrapScreenWidth)

	// then the line ends at the column edge with g1t's own marker, which is the clipping path the wrap leaves alone
	assert.Contains(t, wrapScreenRow(t, screen, "abcdefghij"), string(tview.SemigraphicsHorizontalEllipsis))
	assert.NotContains(t, wrapScreenRow(t, screen, "abcdefghij"), wrapIndentText())
}

func TestDiff_MarkingAContinuationStagesTheLogicalLine(t *testing.T) {
	// given a wrapped diff in line mode, with the cursor on the first physical row of the wide line
	v := launchWideDiff(t)
	v.GetTable().SetRect(0, 0, wrapScreenWidth, wrapScreenHeight)
	pressDiffKey(t, v, ui.KeyL)
	pressDiffKey(t, v, ui.KeyA)
	first := diffRowWith(t, v, widePatchHead)
	v.GetTable().Select(first, 0)
	wanted := v.SelectedLines()
	require.NotEmpty(t, wanted)

	// when the mark lands on the last continuation row of the same line
	v.GetTable().ToggleMarkAt(first + 3)

	// then the mark resolves to the logical line the continuation belongs to
	assert.Equal(t, wanted, v.SelectedLines())
}

func TestDiff_WrapFlipsSideBySideBackToUnified(t *testing.T) {
	// given a side-by-side layout
	v := launchWideDiff(t)
	v.GetTable().SetRect(0, 0, wrapScreenWidth, wrapScreenHeight)
	pressDiffKey(t, v, ui.KeyS)
	require.Equal(t, 4, v.GetTable().GetColumnCount())

	// when the wrap is turned on
	pressDiffKey(t, v, ui.KeyL)

	// then wrap wins: the layout is unified again, the rows are wrapped, and the flash says why
	assert.Equal(t, 3, v.GetTable().GetColumnCount())
	assert.Contains(t, flashText(t, v), "Wrap is unified-only")
	assert.Len(t, wrapPieces(t, v), 4)
}

func TestDiff_WrapClosesTheCombinedLayoutBackToUnified(t *testing.T) {
	// given the combined two column view of a line wider than the row
	v := launchWideDiff(t)
	v.GetTable().SetRect(0, 0, wrapScreenWidth, wrapScreenHeight)
	pressDiffKey(t, v, ui.KeyS)
	pressDiffKey(t, v, ui.KeyW)
	require.Equal(t, 4, v.GetTable().GetColumnCount())

	// when the wrap is turned on
	pressDiffKey(t, v, ui.KeyL)

	// then wrap wins over the combined layout: one unified column set with the word diff still on, wrapped rows, and the
	// flash says why
	assert.Equal(t, 3, v.GetTable().GetColumnCount())
	assert.Contains(t, flashText(t, v), "Wrap is unified-only")
	assert.Len(t, wrapPiecesFrom(t, v, "[red]line01[-]"), 4)
}

func TestDiff_SideBySideWordDiffClipsEachHalfAtItsOwnEdge(t *testing.T) {
	// given a rewrite whose old and new lines are both wider than half an 80 column row
	dir, rev := buildLongLineRepo(t)
	t.Chdir(dir)
	v := launchDiffCommit(t, rev)
	v.GetTable().SetRect(0, 0, sideNarrowWidth, sideScreenHeight)
	pressDiffKey(t, v, ui.KeyS)
	pressDiffKey(t, v, ui.KeyW)

	// when the view draws
	screen := drawDiffScreen(t, v, sideNarrowWidth)

	// then each half carries its own side's tokens and each is cut at the edge of its own half, both saying so with the
	// clip marker
	row := drawnLineShowing(t, screen, sideNarrowWidth, sideLongOld[:12])
	oldAt := strings.Index(row, sideLongOld[:12])
	newAt := strings.Index(row, sideLongNew[:12])
	require.GreaterOrEqual(t, oldAt, 0, "the old tokens read in the drawn row")
	require.Greater(t, newAt, oldAt, "the new tokens stand right of the old ones")
	assert.Equal(t, 2, strings.Count(row, ellipsisMark))
}

func TestDiff_SideBySideIsRefusedUnderAWrap(t *testing.T) {
	// given a wrapped diff
	v := launchWideDiff(t)
	v.GetTable().SetRect(0, 0, wrapScreenWidth, wrapScreenHeight)
	pressDiffKey(t, v, ui.KeyL)

	// when the side-by-side flip is asked for
	pressDiffKey(t, v, ui.KeyS)

	// then the layout stays unified and the flash names the reason
	assert.Equal(t, 3, v.GetTable().GetColumnCount())
	assert.Contains(t, flashText(t, v), "Wrap is unified-only")
	assert.Len(t, wrapPieces(t, v), 4)
}

func TestDiff_WrapReflowsWhenTheViewportNarrows(t *testing.T) {
	// given a wrap painted for a 200-column viewport, where the line needs two physical rows
	v := launchWideDiff(t)
	v.GetTable().SetRect(0, 0, 200, wrapScreenHeight)
	pressDiffKey(t, v, ui.KeyL)
	require.Len(t, wrapPieces(t, v), 2)

	// when the viewport narrows to 80 columns and the view draws
	v.GetTable().SetRect(0, 0, wrapScreenWidth, wrapScreenHeight)
	_ = drawDiffScreen(t, v, wrapScreenWidth)

	// then the line is wrapped again at the width the draw has
	assert.Len(t, wrapPieces(t, v), 4)
}

func TestDiff_MarksEveryPhysicalRowOfAMarkedLine(t *testing.T) {
	// given a wrapped diff in line mode
	v := launchWideDiff(t)
	v.GetTable().SetRect(0, 0, wrapScreenWidth, wrapScreenHeight)
	pressDiffKey(t, v, ui.KeyL)
	pressDiffKey(t, v, ui.KeyA)
	first := diffRowWith(t, v, widePatchHead)
	require.Len(t, wrapPieces(t, v), 4)

	// when the mark lands on one continuation row
	v.GetTable().ToggleMarkAt(first + 2)

	// then every physical row of the logical line reads as marked, so the mark is not a fragment of the line
	id, ok := v.GetTable().GetRowID(first)
	require.True(t, ok)
	for row := first; row < first+4; row++ {
		next, ok := v.GetTable().GetRowID(row)
		require.True(t, ok)
		require.Equal(t, id, next)
		assert.True(t, v.GetTable().IsMarked(next), "physical row %d of the marked line", row)
	}
}

func TestDiff_ExpandOnAWrappedRowOpensTheWholeLine(t *testing.T) {
	// given a wrapped diff, with the cursor on a continuation row of the wide line
	v := launchWideDiff(t)
	v.GetTable().SetRect(0, 0, wrapScreenWidth, wrapScreenHeight)
	pressDiffKey(t, v, ui.KeyL)
	v.GetTable().Select(diffRowWith(t, v, widePatchHead)+1, 0)

	// when x opens the focused line
	pressDiffKey(t, v, ui.KeyX)

	// then the popup holds the logical line the continuation belongs to, not the piece the row paints
	d, ok := v.App().Content.Current().(*Details)
	require.True(t, ok)
	assert.Contains(t, expandText(d).GetText(true), wideLine)
}

func TestDiff_HintsTheWrapToggle(t *testing.T) {
	// given a worktree diff
	v := launchWideDiff(t)

	// when
	got := diffHintKeys(v)

	// then the wrap toggle is offered
	assert.Contains(t, got, tcell.KeyNames[ui.KeyL])
}

func TestDiff_WrapKeepsEveryCellOfAWordDiffLine(t *testing.T) {
	// given a word diff of the 200-cell line, wrapped at 80 columns, where the whole line is one added token
	v := launchWideDiff(t)
	v.GetTable().SetRect(0, 0, wrapScreenWidth, wrapScreenHeight)
	pressDiffKey(t, v, ui.KeyW)
	pressDiffKey(t, v, ui.KeyL)

	// then the line is still four physical rows inside the column, and the color tags cost it no cell
	pieces := wrapPiecesFrom(t, v, "[red]line01[-]")
	require.Len(t, pieces, 4)
	column := v.GetTable().TextWidth(diffOldCol, diffNewCol)
	width := 0
	for i, piece := range pieces {
		assert.LessOrEqual(t, tview.TaggedStringWidth(piece), column, "physical row %d overflows the column", i)
		width += tview.TaggedStringWidth(strings.TrimPrefix(piece, wrapIndentText()))
	}
	assert.Equal(t, len("line01"+wideLine), width, "the merged row keeps both of its halves and loses no cell to a tag")
}

func TestDiff_ExpandOnAWordDiffRowShowsTheLineGitPrinted(t *testing.T) {
	// given a word diff, with the cursor on the rewritten line
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	v := launchDiffCommit(t, f.second)
	pressDiffKey(t, v, ui.KeyW)
	v.GetTable().Select(diffRowWith(t, v, "[red]line02[-]"), 0)

	// when x opens the focused line
	pressDiffKey(t, v, ui.KeyX)

	// then the popup holds the line as git printed it, markers and all, which is the form the table colors over
	d, ok := v.App().Content.Current().(*Details)
	require.True(t, ok)
	assert.Contains(t, expandText(d).GetText(true), "[-line02-]{+LINE02+}")
}

// drawnColor is the foreground color the draw gave the first cell of the given text, so a test can read what the screen
// really paints instead of what a cell claims.
func drawnColor(t *testing.T, screen tcell.SimulationScreen, text string) tcell.Color {
	t.Helper()
	width, height := screen.Size()
	for y := range height {
		var line strings.Builder
		for x := range width {
			r, _, _, _ := screen.GetContent(x, y)
			line.WriteRune(r)
		}
		at := strings.Index(line.String(), text)
		if at < 0 {
			continue
		}
		_, _, style, _ := screen.GetContent(at, y)
		fg, _, _ := style.Decompose()

		return fg
	}
	require.FailNowf(t, "text not drawn", "text %q", text)

	return tcell.ColorDefault
}

// wrapScreenRow is the drawn screen row holding the given text, de-tagged and without the column borders.
func wrapScreenRow(t *testing.T, screen tcell.SimulationScreen, text string) string {
	t.Helper()
	width, height := screen.Size()
	for y := range height {
		var line strings.Builder
		for x := range width {
			r, _, _, _ := screen.GetContent(x, y)
			line.WriteRune(r)
		}
		if strings.Contains(line.String(), text) {
			return line.String()
		}
	}
	require.FailNowf(t, "row not drawn", "text %q", text)

	return ""
}
