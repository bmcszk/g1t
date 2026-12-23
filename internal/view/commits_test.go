// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/git"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/ui"
)

// subjectWords give small fixtures distinct single-word subjects, so a `/` regex can select one row.
var subjectWords = []string{"zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine"}

const (
	fixtureEpoch  = 1767312000
	fixtureWidth  = 200
	fixtureHeight = 30
	bigRepoSize   = 12000
)

func TestCommits_ShowsTheLogColumns(t *testing.T) {
	// given
	dir := buildCommitRepo(t, 3)
	t.Chdir(dir)
	v := launchCommits(t)

	// when
	row := commitsRow(t, v, "commit two")

	// then
	assert.Equal(t, "[#0072b2]●", strings.TrimSpace(row[0]))
	assert.Len(t, strings.TrimSpace(row[1]), 7)
	assert.Contains(t, row[2], "commit two")
	assert.Contains(t, row[2], "main")
	assert.Equal(t, "G1t Test", strings.TrimSpace(row[3]))
	assert.True(t, strings.HasSuffix(strings.TrimSpace(row[4]), " ago"), row[4])
}

func TestCommits_KeepsTheFullSHAAsTheRowIdentity(t *testing.T) {
	// given
	dir := buildCommitRepo(t, 2)
	t.Chdir(dir)
	v := launchCommits(t)

	// when
	sha := v.GetTable().GetSelectedItem()

	// then
	assert.Equal(t, commitSHA(t, dir, "HEAD"), sha)
	assert.Len(t, sha, 40)
}

func TestCommits_CapsTheLoadedPage(t *testing.T) {
	// given
	dir := buildCommitRepo(t, bigRepoSize)
	t.Chdir(dir)
	v := launchCommits(t)

	// when
	rows := v.GetTable().GetRowCount() - 1

	// then
	assert.Equal(t, commitCap, rows)
}

func TestCommits_StopLoadingFreezesThePage(t *testing.T) {
	// given
	dir := buildCommitRepo(t, 3)
	t.Chdir(dir)
	v := launchCommits(t)
	require.Equal(t, 4, v.GetTable().GetRowCount())

	// when
	v.stopLoadCmd(nil)
	importCommits(t, dir, 4)

	// then
	v.Start()
	assert.Equal(t, 4, v.GetTable().GetRowCount())
}

func TestCommits_ResumingLoadsTheNewCommits(t *testing.T) {
	// given
	dir := buildCommitRepo(t, 3)
	t.Chdir(dir)
	v := launchCommits(t)
	v.stopLoadCmd(nil)
	importCommits(t, dir, 4)

	// when
	v.stopLoadCmd(nil)

	// then
	assert.Equal(t, 5, v.GetTable().GetRowCount())
}

func TestCommits_EnterHandsTheSelectedSHAToTheDiffSeam(t *testing.T) {
	// given
	dir := buildCommitRepo(t, 3)
	t.Chdir(dir)
	a := newViewApp(t)
	v := launchCommitsIn(t, a)
	var got []string
	v.GetTable().SetEnterFn(func(_ *App, _ ui.Tabular, _ resource.GVR, path string) {
		got = append(got, path)
	})
	v.GetTable().Select(2, 0)

	// when
	v.GetTable().keyboard(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone))

	// then
	assert.Equal(t, []string{commitSHA(t, dir, "HEAD~1")}, got)
}

func TestCommits_BackRestoresTheSelection(t *testing.T) {
	// given
	dir := buildCommitRepo(t, 5)
	t.Chdir(dir)
	a := newViewApp(t)
	v := launchCommitsIn(t, a)
	v.GetTable().Select(3, 0)
	sha := v.GetTable().GetSelectedItem()

	// when
	require.NoError(t, a.inject(NewDetails(a, "Commit", sha, contentTXT, false), false))
	a.PrevCmd(nil)

	// then
	require.Equal(t, "git/commits", a.Content.Current().Name())
	assert.Equal(t, 3, v.GetTable().GetSelectedRowIndex())
	assert.Equal(t, sha, v.GetTable().GetSelectedItem())
}

func TestCommits_ColorerHighlightsTheHeadRow(t *testing.T) {
	// given
	dir := buildCommitRepo(t, 4)
	t.Chdir(dir)
	v := launchCommits(t)

	// when the selection sits off the rows under test, the drawn color is the colorer's own
	v.GetTable().Select(3, 0)
	screen := drawCommits(t, v)

	// then
	assert.Equal(t, tcell.ColorYellow, commitRowColor(t, screen, "commit three"))
	assert.Equal(t, model1.StdColor, commitRowColor(t, screen, "commit two"))
}

func TestCommits_MenuTextsAreDistinct(t *testing.T) {
	// given a commits view with every binding in place
	dir := buildCommitRepo(t, 2)
	t.Chdir(dir)
	v := launchCommits(t)

	// when
	hh := v.Actions().Hints()

	// then every menu line reads differently, so two keys never look like one action
	for _, hint := range hh {
		for _, other := range hh {
			if other.Mnemonic == hint.Mnemonic {
				continue
			}
			require.NotEqualf(t, hint.Description, other.Description,
				"%s and %s both read %q", hint.Mnemonic, other.Mnemonic, hint.Description)
		}
	}
}

func TestCommits_ShowsOneRebaseHint(t *testing.T) {
	// given
	dir := buildCommitRepo(t, 2)
	t.Chdir(dir)
	v := launchCommits(t)

	// when
	hh := v.Actions().Hints()

	// then the danger slot 1 is the only rebase key, and no line spells an alias or takes the freed Shift-E
	assert.Equal(t, "Rebase From Here", menuText(t, hh, "Shift-D"))
	assert.Equal(t, 1, rebaseHintCount(hh), "the menu shows %v", hintMnemonicsOf(hh))
	assert.NotContains(t, hintMnemonicsOf(hh), "Shift-E")
	for _, hint := range hh {
		assert.NotContains(t, strings.ToLower(hint.Description), "alias")
	}
}

func rebaseHintCount(hh model.MenuHints) int {
	count := 0
	for _, hint := range hh {
		if strings.Contains(hint.Description, "Rebase") {
			count++
		}
	}

	return count
}

func hintMnemonicsOf(hh model.MenuHints) []string {
	kk := make([]string, 0, len(hh))
	for _, hint := range hh {
		kk = append(kk, hint.Mnemonic)
	}

	return kk
}

// ----------------------------------------------------------------------------
// Helpers...

func menuText(t *testing.T, hh model.MenuHints, mnemonic string) string {
	t.Helper()
	for _, hint := range hh {
		if hint.Mnemonic == mnemonic {
			return hint.Description
		}
	}
	require.FailNowf(t, "no menu line for that key", "mnemonic %q", mnemonic)

	return ""
}

func newViewApp(t *testing.T) *App {
	t.Helper()

	return newViewAppWith(t, nil)
}

func launchCommits(t *testing.T) *Commits {
	t.Helper()

	return launchCommitsIn(t, newViewApp(t))
}

func launchCommitsIn(t *testing.T, a *App) *Commits {
	t.Helper()
	v, ok := NewCommits(commitCmd).(*Commits)
	require.True(t, ok)
	require.NoError(t, a.inject(v, true))

	return v
}

func commitsRow(t *testing.T, v *Commits, subject string) []string {
	t.Helper()
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		if strings.Contains(v.GetTable().GetCell(row, 2).Text, subject) {
			fields := make([]string, 0, v.GetTable().GetColumnCount())
			for col := range v.GetTable().GetColumnCount() {
				fields = append(fields, v.GetTable().GetCell(row, col).Text)
			}

			return fields
		}
	}
	require.FailNowf(t, "commit row not found", "subject %q", subject)

	return nil
}

func drawCommits(t *testing.T, v *Commits) tcell.SimulationScreen {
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

func commitRowColor(t *testing.T, screen tcell.SimulationScreen, subject string) tcell.Color {
	t.Helper()
	for y := range fixtureHeight {
		x := strings.Index(screenLine(screen, y), subject)
		if x < 0 {
			continue
		}
		_, style, _ := screen.Get(x, y)
		color, _, _ := style.Decompose()

		return color
	}
	require.FailNowf(t, "subject not drawn", "subject %q", subject)

	return tcell.ColorDefault
}

func screenLine(screen tcell.SimulationScreen, y int) string {
	return drawnLine(screen, y, fixtureWidth)
}

// drawnLine is one screen row as the terminal shows it, over the given number of columns.
func drawnLine(screen tcell.SimulationScreen, y, width int) string {
	var line strings.Builder
	for x := range width {
		cell, _, _ := screen.Get(x, y)
		line.WriteString(cell)
	}

	return line.String()
}

// buildCommitRepo lays out a repo of n commits on main with fixed identities so git log reads the same every run.
func buildCommitRepo(t *testing.T, n int) string {
	t.Helper()
	dir := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q"},
		{"symbolic-ref", "HEAD", "refs/heads/main"},
		{"config", "user.name", "G1t Test"},
		{"config", "user.email", "test@example.com"},
		{"config", "commit.gpgsign", "false"},
		{"config", "tag.gpgSign", "false"},
	} {
		runGit(t, dir, args...)
	}
	importCommits(t, dir, n)

	return dir
}

// importCommits appends commits until the repo holds n of them, using fast-import so a 10k+ page stays cheap.
func importCommits(t *testing.T, dir string, n int) {
	t.Helper()
	have := commitCount(t, dir)

	var stream strings.Builder
	for i := have; i < n; i++ {
		subject := commitSubject(i)
		fmt.Fprintf(&stream, "commit refs/heads/main\nmark :%d\n", i+1)
		fmt.Fprintf(&stream, "committer G1t Test <test@example.com> %d +0000\n", fixtureEpoch+i)
		fmt.Fprintf(&stream, "data %d\n%s\n", len(subject), subject)
		if parent := commitParent(t, dir, have); parent != "" {
			fmt.Fprintf(&stream, "from %s\n", parent)
		}
		stream.WriteString("\n")
	}
	if stream.Len() == 0 {
		return
	}

	cmd := exec.CommandContext(t.Context(), "git", "fast-import", "--quiet")
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(stream.String())
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "git fast-import: %s", out)
}

func commitSubject(i int) string {
	if i < len(subjectWords) {
		return "commit " + subjectWords[i]
	}

	return fmt.Sprintf("commit %d", i)
}

// commitParent names the commit a new import should chain onto: marks do not survive between imports.
func commitParent(t *testing.T, dir string, have int) string {
	t.Helper()
	if have == 0 {
		return ""
	}

	return commitSHA(t, dir, "HEAD")
}

// commitCount counts the loaded commits, treating an unborn branch as empty.
func commitCount(t *testing.T, dir string) int {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", "rev-list", "--count", "HEAD")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return 0
	}

	count, convErr := strconv.Atoi(strings.TrimSpace(string(out)))
	if convErr != nil {
		return 0
	}

	return count
}

func commitSHA(t *testing.T, dir, rev string) string {
	t.Helper()

	return strings.TrimSpace(runGit(t, dir, "rev-parse", rev))
}

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "git %v: %s", args, out)

	return string(out)
}

func TestCommits_FilterKeepsOnlyMatchingRows(t *testing.T) {
	// given
	dir := buildCommitRepo(t, 4)
	t.Chdir(dir)
	v := launchCommits(t)
	require.Equal(t, 5, v.GetTable().GetRowCount())

	// when
	v.GetTable().CmdBuff().SetText("three", "", true)
	v.GetTable().Refresh()

	// then
	require.Equal(t, 2, v.GetTable().GetRowCount())
	assert.Contains(t, v.GetTable().GetCell(1, 2).Text, "commit three")
}

func TestCommits_EnterWithoutADiffSeamReportsItInsteadOfPanicking(t *testing.T) {
	// given
	dir := buildCommitRepo(t, 3)
	t.Chdir(dir)
	v, ok := NewCommits(commitCmd).(*Commits)
	require.True(t, ok)
	require.NoError(t, newViewApp(t).inject(v, true))
	require.Nil(t, v.GetTable().enterFn)

	// when
	assert.NotPanics(t, func() { v.enterCmd(nil) })
}

func TestCommits_PaintsTheGraphCellFromTheLanePalette(t *testing.T) {
	// given
	dir := buildCommitRepo(t, 3)
	t.Chdir(dir)
	v := launchCommits(t)

	// when
	cell := v.GetTable().GetCell(1, 0)

	// then
	require.NotEmpty(t, v.App().Styles.Views().Graph.Lanes)
	require.NotNil(t, cell)
	assert.Equal(t, "["+v.App().Styles.Views().Graph.Lanes[0].String()+"]●", strings.TrimSpace(cell.Text))
}

func TestCommits_KeepsTheLaneColorAcrossARefresh(t *testing.T) {
	// given
	dir := buildCommitRepo(t, 5)
	t.Chdir(dir)
	v := launchCommits(t)
	before := make(map[string]tcell.Color)
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		c := v.GetTable().GetCell(row, 0)
		fg, _, _ := c.Style.Decompose()
		before[v.GetTable().GetCell(row, 1).Text] = fg
	}

	// when
	v.load()

	// then
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		c := v.GetTable().GetCell(row, 0)
		fg, _, _ := c.Style.Decompose()
		assert.Equal(t, before[v.GetTable().GetCell(row, 1).Text], fg, "cell %d changed color", row)
	}
}

func TestCommits_CustomJQColumnComputesOnEachRow(t *testing.T) {
	// given the sample views config is the session's views.yaml
	sample, err := filepath.Abs("../../internal/config/testdata/views/views.yaml")
	require.NoError(t, err)
	config.AppViewsFile = sample
	t.Cleanup(func() { config.AppViewsFile = "" })
	dir := buildCommitRepo(t, 3)
	t.Chdir(dir)
	a := newViewApp(t)
	require.NoError(t, a.RefreshCustomViews())
	v := launchCommitsIn(t, a)

	// when
	v.Start()

	// then
	assert.Contains(t, v.GetTable().GetCell(0, 0).Text, "COMMIT")
	assert.Contains(t, v.GetTable().GetCell(0, 1).Text, "SUBJECT")
	assert.Contains(t, v.GetTable().GetCell(0, 2).Text, "UP")
	assert.Contains(t, v.GetTable().GetCell(1, 1).Text, "commit two")
	assert.Contains(t, v.GetTable().GetCell(1, 2).Text, "COMMIT TWO")
}

func TestCommits_CutsAClippedSubjectWithItsOwnMarkerTag(t *testing.T) {
	// given a terminal narrower than the subject of the newest commit
	dir := buildLongSubjectRepo(t)
	t.Chdir(dir)
	a := newViewAppWith(t, func(c *config.Config) { c.G1t.UI.EllipsisColor = config.NewColor(ellipsisHex) })
	v := launchCommitsIn(t, a)
	table := v.GetTable()

	// when
	table.SetRect(0, 0, narrowWidth, fixtureHeight)
	drawTable(t, table, narrowWidth)

	// then g1t cut the text itself with the tagged marker before the inline labels; tview's own bare cut is gone
	assert.Contains(t, subjectCell(t, v), "["+ellipsisHex+"::]"+ellipsisMark)
	assert.Contains(t, subjectCell(t, v), "main")
}

func TestCommits_DrawsTheMarkerInTheConfiguredEllipsisColor(t *testing.T) {
	// given
	dir := buildLongSubjectRepo(t)
	t.Chdir(dir)
	a := newViewAppWith(t, func(c *config.Config) { c.G1t.UI.EllipsisColor = config.NewColor(ellipsisHex) })
	v := launchCommitsIn(t, a)
	table := v.GetTable()
	table.SetRect(0, 0, narrowWidth, fixtureHeight)
	table.Select(2, 0) // the marker color is the row's own only off the cursor, which tview paints in cursor colors

	// when
	screen := drawTable(t, table, narrowWidth)

	// then
	x, y := markerCell(t, screen, table)
	assert.Equal(t, config.NewColor(ellipsisHex).Color(), cellColor(t, screen, x, y))
}

func TestCommits_FallsBackToTheSkinCounterColorForTheMarker(t *testing.T) {
	// given a skin that sets no ui.ellipsisColor
	dir := buildLongSubjectRepo(t)
	t.Chdir(dir)
	a := newViewApp(t)
	v := launchCommitsIn(t, a)
	table := v.GetTable()
	table.SetRect(0, 0, narrowWidth, fixtureHeight)
	table.Select(2, 0)

	// when
	screen := drawTable(t, table, narrowWidth)

	// then
	x, y := markerCell(t, screen, table)
	assert.Equal(t, a.Styles.Frame().Title.CounterColor.Color(), cellColor(t, screen, x, y))
}

func TestCommits_WideningTheViewportRestoresTheFullSubject(t *testing.T) {
	// given a clipped row
	dir := buildLongSubjectRepo(t)
	t.Chdir(dir)
	v := launchCommitsIn(t, newViewApp(t))
	table := v.GetTable()
	table.SetRect(0, 0, narrowWidth, fixtureHeight)
	drawTable(t, table, narrowWidth)
	require.Contains(t, subjectCell(t, v), ellipsisMark)

	// when the viewport grows past the subject
	table.SetRect(0, 0, fixtureWidth, fixtureHeight)
	drawTable(t, table, fixtureWidth)

	// then the cut is gone: the rebuild reads the model, not the cut cell, and the inline labels stay beside the subject
	assert.True(t, strings.HasPrefix(subjectCell(t, v), longSubject), subjectCell(t, v))
	assert.NotContains(t, subjectCell(t, v), ellipsisMark)
}

func TestCommits_AShortRowCarriesNoMarkerInACutSubjectColumn(t *testing.T) {
	// given a repo whose newest subject overflows a narrow subject column and whose older subjects do not
	dir := buildLongSubjectRepo(t)
	t.Chdir(dir)
	a := newViewAppWith(t, func(c *config.Config) { c.G1t.UI.EllipsisColor = config.NewColor(ellipsisHex) })
	v := launchCommitsIn(t, a)
	table := v.GetTable()

	short := []commitRow{{subject: "commit one", row: commitsRowOf(t, v, "commit one")},
		{subject: "commit zero", row: commitsRowOf(t, v, "commit zero")}}
	overflowRow := commitsRowOf(t, v, longSubject[:16])

	// when the viewport is narrow enough that the subject column is the one it cuts
	table.SetRect(0, 0, narrowSubjectWidth, fixtureHeight)
	screen := drawTable(t, table, narrowSubjectWidth)

	// then a subject the cut column still holds whole is neither cut nor marked
	for _, r := range short {
		assert.Equal(t, r.subject, strings.TrimRight(table.GetCell(r.row, subjectCol).Text, " "))
		assert.NotContains(t, drawnRowLine(t, screen, table, r.row, narrowSubjectWidth), ellipsisMark)
	}
	// and the header over the same column fits the room it gets, so it carries no marker either
	assert.NotContains(t, table.GetCell(0, subjectCol).Text, ellipsisMark)
	// while the subject wider than the room ends with exactly one marker, tagged in its own color
	overflow := table.GetCell(overflowRow, subjectCol).Text
	assert.True(t, strings.HasSuffix(overflow, "["+ellipsisHex+"::]"+ellipsisMark), overflow)
	assert.Equal(t, 1, strings.Count(overflow, ellipsisMark), overflow)
}

func TestCommits_TheNextDrawOfTheSameWidthLeavesTheSameRowsMarked(t *testing.T) {
	// given a narrow viewport whose subject column is cut, drawn once
	dir := buildLongSubjectRepo(t)
	t.Chdir(dir)
	v := launchCommitsIn(t, newViewApp(t))
	table := v.GetTable()
	short := []commitRow{{subject: "commit one", row: commitsRowOf(t, v, "commit one")},
		{subject: "commit zero", row: commitsRowOf(t, v, "commit zero")}}
	overflowRow := commitsRowOf(t, v, longSubject[:16])
	table.SetRect(0, 0, narrowSubjectWidth, fixtureHeight)
	drawTable(t, table, narrowSubjectWidth)

	// when the same width is drawn again
	screen := drawTable(t, table, narrowSubjectWidth)

	// then only the subject wider than the room stays marked, once
	overflow := table.GetCell(overflowRow, subjectCol).Text
	assert.Equal(t, 1, strings.Count(overflow, ellipsisMark), overflow)
	// and the short rows are still whole and clean
	for _, r := range short {
		assert.Equal(t, r.subject, strings.TrimRight(table.GetCell(r.row, subjectCol).Text, " "))
		assert.NotContains(t, drawnRowLine(t, screen, table, r.row, narrowSubjectWidth), ellipsisMark)
	}
}

// ----------------------------------------------------------------------------
// Ellipsis helpers...

const (
	narrowWidth = 80
	// narrowSubjectWidth cuts the commits subject column at a width that still holds a short subject whole.
	narrowSubjectWidth = 30
	// subjectCol is the SUBJECT column of the commits table.
	subjectCol = 2

	ellipsisHex  = "#ff00ff"
	ellipsisMark = "\u2026"

	longSubject = "a subject long enough to run well past the edge of a narrow terminal and keep going"
)

// buildLongSubjectRepo lays out a repo whose newest commit carries a subject wider than a narrow terminal.
func buildLongSubjectRepo(t *testing.T) string {
	t.Helper()
	dir := buildCommitRepo(t, 2)
	writeFile(t, dir, "long.txt", "x\n")
	runGit(t, dir, "add", "long.txt")
	runGit(t, dir, "commit", "-q", "-m", longSubject)

	return dir
}

// missingGitBinary is an executable name no PATH answers, so a boot with it lands without a git binary.
const missingGitBinary = "g1t-no-such-git-binary"

func newViewAppWith(t *testing.T, tune func(*config.Config)) *App {
	t.Helper()

	return newViewAppWithGit(t, "", tune)
}

// newViewAppWithGit boots the app for the named git executable, which a test names to boot a session without git; the
// empty name keeps the session's own default. The resolution lives for the process, so the real binary goes back after.
func newViewAppWithGit(t *testing.T, gitBinary string, tune func(*config.Config)) *App {
	t.Helper()
	dir := t.TempDir()
	config.AppConfigDir, config.AppContextsDir = dir, dir
	cfg := config.NewConfig()
	if tune != nil {
		tune(cfg)
	}
	a := NewApp(cfg)
	if gitBinary != "" {
		a.SetGitBinary(gitBinary)
		t.Cleanup(restoreDefaultGitBinary(t))
	}
	require.NoError(t, a.Init("test", 1))

	return a
}

// restoreDefaultGitBinary puts the real executable back in the session after a test booted without git.
func restoreDefaultGitBinary(t *testing.T) func() {
	t.Helper()

	return func() {
		_, err := git.ResolveBinary(git.DefaultBinary)
		require.NoError(t, err)
	}
}

func drawTable(t *testing.T, table *Table, width int) tcell.SimulationScreen {
	t.Helper()
	screen := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, screen.Init())
	t.Cleanup(screen.Fini)
	screen.SetSize(width, fixtureHeight)
	table.Draw(screen)

	return screen
}

// subjectCell is the SUBJECT cell of the newest commit row.
func subjectCell(t *testing.T, v *Commits) string {
	t.Helper()

	return v.GetTable().GetCell(1, subjectCol).Text
}

// commitRow names a commits row and the subject it carries.
type commitRow struct {
	subject string
	row     int
}

// commitsRowOf is the row index of the commit whose subject starts with prefix: read before a draw cuts the cell.
func commitsRowOf(t *testing.T, v *Commits, prefix string) int {
	t.Helper()
	table := v.GetTable()
	for row := 1; row < table.GetRowCount(); row++ {
		cell := table.GetCell(row, subjectCol)
		if cell != nil && strings.HasPrefix(strings.TrimRight(cell.Text, " "), prefix) {
			return row
		}
	}
	require.FailNow(t, "no commits row carries the subject "+prefix)

	return 0
}

// drawnRowLine is the screen line the draw puts a table row on: the header sits on row zero, inside the table.
func drawnRowLine(t *testing.T, screen tcell.SimulationScreen, table *Table, row, width int) string {
	t.Helper()
	_, y0, _, _ := table.GetInnerRect()

	return drawnLine(screen, y0+row, width)
}

// drawnLineShowing is the drawn screen line that shows text.
func drawnLineShowing(t *testing.T, screen tcell.SimulationScreen, width int, text string) string {
	t.Helper()
	for y := range fixtureHeight {
		if line := drawnLine(screen, y, width); strings.Contains(line, text) {
			return line
		}
	}
	require.FailNow(t, "no drawn line shows "+text)

	return ""
}

// markerCell reports the screen cell the clipped subject row shows its ellipsis on.
func markerCell(t *testing.T, screen tcell.SimulationScreen, table *Table) (x, y int) {
	t.Helper()
	x0, y0, innerWidth, innerHeight := table.GetInnerRect()
	for row := y0; row < y0+innerHeight; row++ {
		if !strings.Contains(screenLine(screen, row), longSubject[:16]) {
			continue
		}
		for col := x0 + innerWidth - 1; col >= x0; col-- {
			if cell, _, _ := screen.Get(col, row); cell == ellipsisMark {
				return col, row
			}
		}
	}
	require.FailNow(t, "the clipped subject row is not drawn")

	return 0, 0
}

func cellColor(t *testing.T, screen tcell.SimulationScreen, x, y int) tcell.Color {
	t.Helper()
	cell, style, _ := screen.Get(x, y)
	assert.Equal(t, ellipsisMark, cell, "the marker is the last thing the row shows")
	color, _, _ := style.Decompose()

	return color
}

func TestCommits_DefaultHeaderDropsTheRefsColumn(t *testing.T) {
	// given a repo history
	dir := buildCommitRepo(t, 2)
	t.Chdir(dir)
	v := launchCommits(t)

	// then the six-column default is now five, with REFS rendered inline after the subject
	assert.Equal(t, []string{"GRAPH", "COMMIT", "SUBJECT", "AUTHOR", "DATE"}, headerNames(v.GetTable()))
}

func TestCommits_InlineRefLabelsDrawBesideTheSubjectAt80Columns(t *testing.T) {
	// given a branched repo whose tip carries a local branch, a remote branch and a tag
	dir := buildBranchedLookRepo(t)
	t.Chdir(dir)
	v := launchCommits(t)
	table := v.GetTable()
	table.SetRect(0, 0, narrowWidth, fixtureHeight)

	// when the 80-column frame is drawn
	screen := drawTable(t, table, narrowWidth)

	// then every column header and all three bracketed labels render on the row, local -> remote -> tag
	header := drawnLineShowing(t, screen, narrowWidth, "SUBJECT")
	for _, name := range []string{"GRAPH", "COMMIT", "SUBJECT", "AUTHOR", "DATE"} {
		assert.Contains(t, header, name)
	}
	line := drawnLineShowing(t, screen, narrowWidth, "[origin/main]")
	idxLocal := strings.Index(line, "[main]")
	idxRemote := strings.Index(line, "[origin/main]")
	idxTag := strings.Index(line, "[tag: v1.0.0]")
	require.NotEqual(t, -1, idxLocal, line)
	require.NotEqual(t, -1, idxRemote, line)
	require.NotEqual(t, -1, idxTag, line)
	assert.Less(t, idxLocal, idxRemote)
	assert.Less(t, idxRemote, idxTag)
}

func TestCommits_DrawsBoxGraphGlyphsOnABranchedHistory(t *testing.T) {
	// given a real branched repo with a merge and a branch point
	dir := buildBranchedLookRepo(t)
	t.Chdir(dir)
	v := launchCommits(t)
	table := v.GetTable()
	table.SetRect(0, 0, fixtureWidth, fixtureHeight)

	// when
	screen := drawTable(t, table, fixtureWidth)
	all := allDrawnLines(screen, fixtureWidth)

	// then the graph uses the box glyph set and the merge row opens a lane with an arc
	assert.Contains(t, all, "●")
	assert.Contains(t, all, "│")
	assert.Contains(t, all, "─")
	assert.Contains(t, all, "╮")
	assert.NotContains(t, all, "*")
	line := drawnLineShowing(t, screen, fixtureWidth, "merge")
	assert.Contains(t, line, "●─╮")
}

func TestCommits_DateIsRelativeByDefault(t *testing.T) {
	// given a commit dated in the past
	dir := buildCommitRepo(t, 3)
	t.Chdir(dir)
	v := launchCommits(t)
	table := v.GetTable()

	// when the DATE cell is read
	var date string
	for row := 1; row < table.GetRowCount(); row++ {
		cell := table.GetCell(row, 4)
		if cell != nil && strings.Contains(cell.Text, "commit") {
			continue
		}
	}
	for row := 1; row < table.GetRowCount(); row++ {
		subject := strings.TrimSpace(table.GetCell(row, 2).Text)
		if strings.HasPrefix(subject, "commit two") {
			date = strings.TrimSpace(table.GetCell(row, 4).Text)
		}
	}

	// then relative time is drawn rather than the absolute timestamp
	require.NotEmpty(t, date)
	assert.True(t, strings.HasSuffix(date, " ago"), date)
}

func TestCommits_AbsoluteDateFromTheViewSetting(t *testing.T) {
	// given a views file asking the commits view for absolute dates
	views := filepath.Join(t.TempDir(), "views.yaml")
	require.NoError(t, os.WriteFile(views, []byte("views:\n  git/commits:\n    columns:\n      - GRAPH\n      - COMMIT\n      - SUBJECT\n      - AUTHOR\n      - DATE\n    dateFormat: absolute\n"), 0o600))
	config.AppViewsFile = views
	t.Cleanup(func() { config.AppViewsFile = "" })
	dir := buildCommitRepo(t, 3)
	t.Chdir(dir)
	a := newViewApp(t)
	require.NoError(t, a.RefreshCustomViews())
	v := launchCommitsIn(t, a)
	table := v.GetTable()

	// when the DATE cell of a fixture commit is read
	row := commitsRowOf(t, v, "commit two")

	// then it carries the absolute timestamp
	assert.Equal(t, "2026-01-02 00:00", strings.TrimSpace(table.GetCell(row, 4).Text))
}

func TestCommits_SelectionStaysReadableOverColoredLanesAndLabels(t *testing.T) {
	// given the labeled merge row selected on an 80-column frame
	dir := buildBranchedLookRepo(t)
	t.Chdir(dir)
	v := launchCommits(t)
	table := v.GetTable()
	table.SetRect(0, 0, narrowWidth, fixtureHeight)
	row := commitsRowOf(t, v, "merge")
	table.Select(row, 0)

	// when
	screen := drawTable(t, table, narrowWidth)

	// then the whole row keeps the cursor background and foreground over the colored graph and labels
	x0, y0, innerWidth, _ := table.GetInnerRect()
	y := y0 + row
	wantBg := v.App().Styles.Table().CursorBgColor.Color()
	wantFg := v.App().Styles.Table().CursorFgColor.Color()
	for x := x0; x < x0+innerWidth; x++ {
		ch, style, _ := screen.Get(x, y)
		if ch == " " {
			continue
		}
		fg, bg, _ := style.Decompose()
		assert.Equal(t, wantFg, fg, "cell %d fg", x)
		assert.Equal(t, wantBg, bg, "cell %d bg", x)
	}
	line := drawnLine(screen, y, narrowWidth)
	assert.Contains(t, line, "[main]")
	assert.Contains(t, line, "[origin/main]")
}

func TestCommits_ViewSettingReAddsTheStandaloneRefsColumn(t *testing.T) {
	// given a views file listing REFS for commits
	views := filepath.Join(t.TempDir(), "views.yaml")
	require.NoError(t, os.WriteFile(views, []byte("views:\n  git/commits:\n    columns:\n      - GRAPH\n      - COMMIT\n      - SUBJECT\n      - REFS\n      - AUTHOR\n      - DATE\n"), 0o600))
	config.AppViewsFile = views
	t.Cleanup(func() { config.AppViewsFile = "" })
	dir := buildCommitRepo(t, 3)
	t.Chdir(dir)
	a := newViewApp(t)
	require.NoError(t, a.RefreshCustomViews())
	v := launchCommitsIn(t, a)

	// when the header and row are read
	table := v.GetTable()

	// then the standalone REFS column is back
	assert.Equal(t, []string{"GRAPH", "COMMIT", "SUBJECT", "REFS", "AUTHOR", "DATE"}, headerNames(table))
	row := commitsRowOf(t, v, "commit two")
	assert.Equal(t, "HEAD -> main", strings.TrimSpace(table.GetCell(row, 3).Text))
}

var headerTagRX = regexp.MustCompile(`\[[^]]*\]`)

// headerNames lists the header cells of the commits table with their style tags stripped.
func headerNames(table *Table) []string {
	names := make([]string, 0, table.GetColumnCount())
	for col := range table.GetColumnCount() {
		cell := table.GetCell(0, col)
		if cell == nil {
			continue
		}
		names = append(names, strings.TrimSpace(headerTagRX.ReplaceAllString(cell.Text, "")))
	}

	return names
}

// allDrawnLines collects the drawn frame as text, one line per screen row.
func allDrawnLines(screen tcell.SimulationScreen, width int) string {
	var b strings.Builder
	for y := range fixtureHeight {
		b.WriteString(drawnLine(screen, y, width))
		b.WriteRune('\n')
	}

	return b.String()
}

// buildBranchedLookRepo lays out a repo with a branch point and a merge, whose merge tip carries local, remote
// and tag refs.
func buildBranchedLookRepo(t *testing.T) string {
	t.Helper()
	dir := buildCommitRepo(t, 1)
	runGit(t, dir, "branch", "feature")
	runGit(t, dir, "checkout", "-q", "feature")
	writeFile(t, dir, "feature.txt", "feature\n")
	runGit(t, dir, "add", "feature.txt")
	runGit(t, dir, "commit", "-q", "-m", "feature work")
	runGit(t, dir, "checkout", "-q", "main")
	writeFile(t, dir, "main.txt", "main\n")
	runGit(t, dir, "add", "main.txt")
	runGit(t, dir, "commit", "-q", "-m", "main work")
	runGit(t, dir, "merge", "-q", "--no-ff", "feature", "-m", "merge")
	runGit(t, dir, "tag", "v1.0.0")
	bare := filepath.Join(filepath.Dir(dir), "origin.git")
	runGit(t, filepath.Dir(dir), "init", "-q", "--bare", bare)
	runGit(t, dir, "remote", "add", "origin", bare)
	runGit(t, dir, "push", "-q", "-u", "origin", "main")
	runGit(t, dir, "fetch", "-q", "origin")

	return dir
}

func TestCommits_PPushesTheCurrentBranch(t *testing.T) {
	// given a branch one commit ahead of origin/main
	dir, _ := buildRefsRepo(t)
	writeFile(t, dir, "second.txt", "second\n")
	runGit(t, dir, "add", "second.txt")
	runGit(t, dir, "commit", "-q", "-m", "second")
	t.Chdir(dir)
	v := launchCommits(t)

	// when Shift-P pushes the current branch from the commits view
	pressKey(t, v.Actions(), ui.KeyShiftP)

	// then origin/main carries the new tip and the flash reports it
	assert.Equal(t, headOf(t, dir), remoteHeadOf(t, dir, "main"))
	assert.Contains(t, flashText(t, v), "Pushed")
}

func TestCommits_pPullBringsTheRemoteCommit(t *testing.T) {
	// given a commit the other clone pushed to origin/main
	dir, bare := buildRefsRepo(t)
	pushed := pushRemoteCommit(t, bare, "upstream.txt", "upstream\n", "upstream work")
	t.Chdir(dir)
	v := launchCommits(t)
	require.NotEqual(t, pushed, headOf(t, dir))

	// when p pulls the branch's upstream from the commits view
	pressKey(t, v.Actions(), ui.KeyP)

	// then the current branch holds the remote commit and the flash reports it
	assert.Equal(t, pushed, headOf(t, dir))
	assert.Contains(t, flashText(t, v), "Pulled")
}

func TestCommits_PWithoutUpstreamPromptsAndSetsIt(t *testing.T) {
	// given a local branch with no upstream and a commit of its own
	dir, _ := buildRefsRepo(t)
	runGit(t, dir, "checkout", "-q", "dev")
	writeFile(t, dir, "dev.txt", "dev\n")
	runGit(t, dir, "add", "dev.txt")
	runGit(t, dir, "commit", "-q", "-m", "dev work")
	t.Chdir(dir)
	v := launchCommits(t)
	var offered []string
	v.pick = func(title string, options []string) (int, bool) {
		assert.Equal(t, "Set upstream", title)
		offered = options

		return indexOf(t, options, "origin/topic"), true
	}

	// when Shift-P runs on the branch with no upstream
	pressKey(t, v.Actions(), ui.KeyShiftP)

	// then the prompt offered the remote branches, set the picked upstream, and pushed to it
	assert.Equal(t, []string{"origin/main", "origin/topic"}, offered)
	assert.Equal(t, 0, indexOf(t, offered, "origin/main"))
	assert.Equal(t, "origin/topic", upstreamOf(t, dir, "dev"))
	assert.Equal(t, headOf(t, dir), remoteHeadOf(t, dir, "topic"))
	assert.Contains(t, runGit(t, dir, "ls-remote", "origin", "topic"), headOf(t, dir))
	assert.Contains(t, flashText(t, v), "Pushed")
}

func TestCommits_PullAndPushAreHinted(t *testing.T) {
	// given the commits view
	dir := buildCommitRepo(t, 2)
	t.Chdir(dir)
	v := launchCommits(t)

	// when the hint bar is read
	hh := v.Actions().Hints()

	// then pull and push are both listed as their own task descriptions
	assert.Equal(t, "Pull", menuText(t, hh, "p"))
	assert.Equal(t, "Push", menuText(t, hh, "Shift-P"))
}
