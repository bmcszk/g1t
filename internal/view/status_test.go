// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/gitops"
	"github.com/bmcszk/g1t/internal/icons"
	"github.com/bmcszk/g1t/internal/ui"
)

const statusMessage = "record the status view"

func TestStatus_ShowsTheThreeSections(t *testing.T) {
	// given
	dir := buildStatusRepo(t)
	writeFile(t, dir, "README.md", "staged\n")
	runGit(t, dir, "add", "README.md")
	writeFile(t, dir, "README.md", "staged and edited\n")
	writeFile(t, dir, "notes.txt", "scratch\n")
	t.Chdir(dir)
	v := launchStatus(t)

	// when
	rows := v.GetTable().GetRowCount() - 1

	// then
	require.Equal(t, 3, rows)
	assert.Equal(t, []string{"staged", "M", "README.md"}, changeRow(t, v, 1))
	assert.Equal(t, []string{"unstaged", "M", "README.md"}, changeRow(t, v, 2))
	assert.Equal(t, []string{"untracked", "?", "notes.txt"}, changeRow(t, v, 3))
}

func TestStatus_HeaderCarriesTheDirtyCount(t *testing.T) {
	// given
	dir := buildStatusRepo(t)
	writeFile(t, dir, "README.md", "changed\n")
	writeFile(t, dir, "notes.txt", "scratch\n")
	t.Chdir(dir)

	// when
	v := launchStatus(t)

	// then
	assert.Contains(t, v.GetTable().GetTitle(), icons.Glyph(icons.Dirty, true)+"2")
}

func TestStatus_HeaderIsPlainOnACleanTree(t *testing.T) {
	// given
	dir := buildStatusRepo(t)
	t.Chdir(dir)

	// when
	v := launchStatus(t)

	// then
	assert.Contains(t, v.GetTable().GetTitle(), "git/status")
	assert.NotContains(t, v.GetTable().GetTitle(), icons.Glyph(icons.Dirty, true)+"2")
}

func TestStatus_SpaceStagesTheSelectedPath(t *testing.T) {
	// given
	dir := buildStatusRepo(t)
	writeFile(t, dir, "README.md", "changed\n")
	t.Chdir(dir)
	v := launchStatus(t)
	selectChange(t, v, "unstaged", "README.md")

	// when
	press(t, v, ui.KeySpace)

	// then
	assert.Equal(t, "M  README.md", porcelain(t, dir))
}

func TestStatus_SpaceOnAStagedRowUnstagesIt(t *testing.T) {
	// given
	dir := buildStatusRepo(t)
	writeFile(t, dir, "README.md", "changed\n")
	runGit(t, dir, "add", "README.md")
	t.Chdir(dir)
	v := launchStatus(t)
	selectChange(t, v, "staged", "README.md")

	// when
	press(t, v, ui.KeySpace)

	// then
	assert.Equal(t, " M README.md", porcelain(t, dir))
}

func TestStatus_UIsTheStageToggleAlias(t *testing.T) {
	// given
	dir := buildStatusRepo(t)
	writeFile(t, dir, "README.md", "changed\n")
	t.Chdir(dir)
	v := launchStatus(t)
	selectChange(t, v, "unstaged", "README.md")

	// when
	press(t, v, ui.KeyU)

	// then
	assert.Equal(t, "M  README.md", porcelain(t, dir))
}

func TestStatus_SpaceStagesAnUntrackedPath(t *testing.T) {
	// given
	dir := buildStatusRepo(t)
	writeFile(t, dir, "notes.txt", "scratch\n")
	t.Chdir(dir)
	v := launchStatus(t)
	selectChange(t, v, "untracked", "notes.txt")

	// when
	press(t, v, ui.KeySpace)

	// then
	assert.Equal(t, "A  notes.txt", porcelain(t, dir))
}

func TestStatus_StageAllStagesEveryChange(t *testing.T) {
	// given
	dir := buildStatusRepo(t)
	writeFile(t, dir, "README.md", "changed\n")
	writeFile(t, dir, "notes.txt", "scratch\n")
	t.Chdir(dir)
	v := launchStatus(t)

	// when
	press(t, v, ui.KeyA)

	// then
	assert.Equal(t, []string{"M  README.md", "A  notes.txt"}, statusLines(t, dir))
}

func TestStatus_DiscardDeclinedLeavesTheChange(t *testing.T) {
	// given
	dir := buildStatusRepo(t)
	writeFile(t, dir, "README.md", "changed\n")
	t.Chdir(dir)
	v := launchStatus(t)
	answers := &fakeAnswers{confirm: false}
	v.deps = answers.deps()
	selectChange(t, v, "unstaged", "README.md")

	// when
	press(t, v, ui.KeyShiftD)

	// then
	assert.Equal(t, " M README.md", porcelain(t, dir))
	assert.Equal(t, 1, answers.asked)
	assert.Equal(t, "Discard changes", answers.titles[0])
}

func TestStatus_DiscardRestoresTheWorktreeCopy(t *testing.T) {
	// given
	dir := buildStatusRepo(t)
	writeFile(t, dir, "README.md", "changed\n")
	t.Chdir(dir)
	v := launchStatus(t)
	v.deps = (&fakeAnswers{confirm: true}).deps()
	selectChange(t, v, "unstaged", "README.md")

	// when
	press(t, v, ui.KeyShiftD)

	// then
	assert.Empty(t, porcelain(t, dir))
	assert.Equal(t, "base\n", readFile(t, dir, "README.md"))
}

func TestStatus_DiscardOnAStagedRowEmptiesTheIndex(t *testing.T) {
	// given
	dir := buildStatusRepo(t)
	writeFile(t, dir, "README.md", "changed\n")
	runGit(t, dir, "add", "README.md")
	t.Chdir(dir)
	v := launchStatus(t)
	v.deps = (&fakeAnswers{confirm: true}).deps()
	selectChange(t, v, "staged", "README.md")

	// when
	press(t, v, ui.KeyShiftD)

	// then
	assert.Equal(t, " M README.md", porcelain(t, dir))
	assert.Equal(t, "changed\n", readFile(t, dir, "README.md"))
}

func TestStatus_DiscardUntrackedNeedsTheAckPhrase(t *testing.T) {
	// given
	dir := buildStatusRepo(t)
	writeFile(t, dir, "notes.txt", "scratch\n")
	t.Chdir(dir)
	v := launchStatus(t)
	answers := &fakeAnswers{ack: false}
	v.deps = answers.deps()
	selectChange(t, v, "untracked", "notes.txt")

	// when
	press(t, v, ui.KeyShiftD)

	// then
	assert.Equal(t, "?? notes.txt", porcelain(t, dir))
	assert.Equal(t, []string{"notes.txt"}, answers.phrases)
}

func TestStatus_DiscardUntrackedDeletesThePathWhenAcked(t *testing.T) {
	// given
	dir := buildStatusRepo(t)
	writeFile(t, dir, "notes.txt", "scratch\n")
	t.Chdir(dir)
	v := launchStatus(t)
	v.deps = (&fakeAnswers{ack: true}).deps()
	selectChange(t, v, "untracked", "notes.txt")

	// when
	press(t, v, ui.KeyShiftD)

	// then
	assert.Empty(t, porcelain(t, dir))
	assert.NoFileExists(t, filepath.Join(dir, "notes.txt"))
}

func TestStatus_CommitRunsThroughTheEditorSeam(t *testing.T) {
	// given
	dir := buildStatusRepo(t)
	writeFile(t, dir, "README.md", "changed\n")
	runGit(t, dir, "add", "README.md")
	t.Chdir(dir)
	v := launchStatus(t)
	v.deps = (&fakeAnswers{message: statusMessage}).deps()

	// when
	press(t, v, ui.KeyC)

	// then
	assert.Equal(t, statusMessage, subject(t, dir))
	assert.Empty(t, porcelain(t, dir))
	assert.Equal(t, statusMessage, v.App().CmdBuff().GetText())
	assert.True(t, v.App().CmdBuff().IsActive(), "the preview must show in the prompt")
}

func TestStatus_AmendReplacesTheNewestCommit(t *testing.T) {
	// given
	dir := buildStatusRepo(t)
	t.Chdir(dir)
	v := launchStatus(t)
	v.deps = (&fakeAnswers{message: "reword the base"}).deps()

	// when
	press(t, v, ui.KeyShiftE)

	// then
	assert.Equal(t, "reword the base", subject(t, dir))
	assert.Equal(t, 1, commitCount(t, dir))
}

func TestStatus_StashPushSavesTheChanges(t *testing.T) {
	// given
	dir := buildStatusRepo(t)
	writeFile(t, dir, "README.md", "changed\n")
	t.Chdir(dir)
	v := launchStatus(t)

	// when
	press(t, v, ui.KeyS)

	// then
	assert.Empty(t, porcelain(t, dir))
	assert.Equal(t, 1, stashCount(t, dir))
}

func TestStatus_EditCycleRunsThroughTheBoundKeys(t *testing.T) {
	// given
	dir := buildStatusRepo(t)
	writeFile(t, dir, "notes.txt", "scratch\n")
	t.Chdir(dir)
	v := launchStatus(t)
	answers := &fakeAnswers{message: statusMessage}
	v.deps = answers.deps()
	selectChange(t, v, "untracked", "notes.txt")

	// when
	press(t, v, ui.KeySpace)
	press(t, v, ui.KeyC)
	answers.message = "record the status view again"
	press(t, v, ui.KeyShiftE)

	// then
	assert.Equal(t, "record the status view again", subject(t, dir))
	assert.Equal(t, 2, commitCount(t, dir))
	assert.Empty(t, porcelain(t, dir))
}

func TestStatus_ShiftSLeavesTheLoaderOrderAlone(t *testing.T) {
	// given a dirty tree whose sections hold paths out of alphabetical order
	dir := buildStatusRepo(t)
	writeFile(t, dir, "staged.txt", "staged\n")
	runGit(t, dir, "add", "staged.txt")
	writeFile(t, dir, "README.md", "edited\n")
	writeFile(t, dir, "alpha.txt", "untracked\n")
	t.Chdir(dir)
	v := launchStatus(t)
	before := drawnStatusFrame(t, v)

	// when the user presses Shift-S on the table itself
	v.GetTable().InputHandler()(tcell.NewEventKey(tcell.KeyRune, 'S', tcell.ModShift), func(tview.Primitive) {})

	// then the stroke is unbound and the drawn rows keep the loader order
	_, bound := v.GetTable().Actions().Get(ui.KeyShiftS)
	assert.False(t, bound, "the status table still binds Shift-S")
	assert.Equal(t, []string{"staged", "unstaged", "untracked"}, drawnSections(t, v))
	assert.Equal(t, before, drawnStatusFrame(t, v))
}

// drawnStatusFrame renders the status table into a simulation screen and reads every cell back, so a reorder or a
// repaint shows up as a frame that no longer matches the one drawn before the keystroke.
func drawnStatusFrame(t *testing.T, v *Status) string {
	t.Helper()
	screen := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, screen.Init())
	t.Cleanup(screen.Fini)
	screen.SetSize(fixtureWidth, fixtureHeight)
	v.GetTable().SetRect(0, 0, fixtureWidth, fixtureHeight)
	v.GetTable().Draw(screen)

	return allScreenText(screen, fixtureWidth, fixtureHeight)
}

// changeSections lists the SECTION of every drawn status row, in the order the table shows them.
func drawnSections(t *testing.T, v *Status) []string {
	t.Helper()
	ss := make([]string, 0, v.GetTable().GetRowCount()-1)
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		ss = append(ss, strings.TrimSpace(v.GetTable().GetCell(row, 0).Text))
	}

	return ss
}

// ----------------------------------------------------------------------------
// Helpers...

// fakeAnswers stands in for the tview dialogs the write layer asks; it is the ops-layer seam the view injects.
type fakeAnswers struct {
	confirm  bool
	ack      bool
	message  string
	asked    int
	titles   []string
	phrases  []string
	editPath string
}

func (a *fakeAnswers) deps() gitops.Deps {
	return gitops.Deps{
		Confirm: func(title, _ string) bool {
			a.asked++
			a.titles = append(a.titles, title)

			return a.confirm
		},
		Ack: func(_, _, phrase string) bool {
			a.phrases = append(a.phrases, phrase)

			return a.ack
		},
		Editor: func(path string) error {
			a.editPath = path

			return os.WriteFile(path, []byte(a.message+"\n"), 0o600)
		},
	}
}

func launchStatus(t *testing.T) *Status {
	t.Helper()
	v, ok := NewStatus(statusCmd).(*Status)
	require.True(t, ok)
	require.NoError(t, newViewApp(t).inject(v, true))

	return v
}

func press(t *testing.T, v *Status, key tcell.Key) {
	t.Helper()
	action, ok := v.GetTable().Actions().Get(key)
	require.Truef(t, ok, "no binding for key %v", key)
	r := rune(0)
	if key >= ui.KeyA && key <= ui.KeyZ {
		r = rune(key)
	}
	action.Action(tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone))
}

func selectChange(t *testing.T, v *Status, section, path string) {
	t.Helper()
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		if strings.TrimSpace(v.GetTable().GetCell(row, 0).Text) != section {
			continue
		}
		if strings.TrimSpace(v.GetTable().GetCell(row, 2).Text) != path {
			continue
		}
		v.GetTable().Select(row, 0)

		return
	}
	require.FailNowf(t, "status row not found", "section %q path %q", section, path)
}

func changeRow(t *testing.T, v *Status, row int) []string {
	t.Helper()
	cells := make([]string, 0, 3)
	for col := range 3 {
		cells = append(cells, strings.TrimSpace(v.GetTable().GetCell(row, col).Text))
	}

	return cells
}

// buildStatusRepo lays out a repo with one base commit so a change reads the same every run.
func buildStatusRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q"},
		{"symbolic-ref", "HEAD", "refs/heads/main"},
		{"config", "user.name", "G1t Test"},
		{"config", "user.email", "test@example.com"},
		{"config", "commit.gpgsign", "false"},
	} {
		runGit(t, dir, args...)
	}
	writeFile(t, dir, "README.md", "base\n")
	runGit(t, dir, "add", "README.md")
	runGit(t, dir, "commit", "-q", "-m", "base")

	return dir
}

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600))
}

func readFile(t *testing.T, dir, name string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, name))
	require.NoError(t, err)

	return string(raw)
}

func porcelain(t *testing.T, dir string) string {
	t.Helper()

	return strings.TrimRight(runGit(t, dir, "status", "--porcelain"), "\n")
}

func statusLines(t *testing.T, dir string) []string {
	t.Helper()
	status := porcelain(t, dir)
	if status == "" {
		return nil
	}

	return strings.Split(status, "\n")
}

func subject(t *testing.T, dir string) string {
	t.Helper()

	return strings.TrimSpace(runGit(t, dir, "log", "-1", "--format=%s"))
}

func stashCount(t *testing.T, dir string) int {
	t.Helper()

	return len(strings.Fields(runGit(t, dir, "stash", "list", "--format=%gd")))
}

func TestStatus_HeaderDrawsTheNerdDirtyCount(t *testing.T) {
	// given
	dir := buildStatusRepo(t)
	writeFile(t, dir, "README.md", "changed\n")
	writeFile(t, dir, "notes.txt", "scratch\n")
	t.Chdir(dir)
	v, ok := NewStatus(statusCmd).(*Status)
	require.True(t, ok)
	a := newViewApp(t)
	a.Config.G1t.UI.NoIcons = false

	// when
	require.NoError(t, a.inject(v, true))

	// then
	assert.Contains(t, v.GetTable().GetTitle(), "\uea712")
}

func TestStatus_PPushesTheCurrentBranch(t *testing.T) {
	// given a branch one commit ahead of origin/main
	dir, _ := buildRefsRepo(t)
	writeFile(t, dir, "second.txt", "second\n")
	runGit(t, dir, "add", "second.txt")
	runGit(t, dir, "commit", "-q", "-m", "second")
	t.Chdir(dir)
	v := launchStatus(t)

	// when P pushes the current branch
	press(t, v, ui.KeyShiftP)

	// then origin/main carries the new tip and the flash reports it
	assert.Equal(t, headOf(t, dir), remoteHeadOf(t, dir, "main"))
	assert.Contains(t, flashText(t, v), "Pushed")
}

func TestStatus_pPullBringsTheRemoteCommit(t *testing.T) {
	// given a commit the other clone pushed to origin/main
	dir, bare := buildRefsRepo(t)
	pushed := pushRemoteCommit(t, bare, "main", "remote.txt", "remote\n", "remote work")
	t.Chdir(dir)
	v := launchStatus(t)
	require.NotEqual(t, pushed, headOf(t, dir))

	// when p pulls the branch's upstream
	press(t, v, ui.KeyP)

	// then the current branch holds the remote commit and the flash reports it
	assert.Equal(t, pushed, headOf(t, dir))
	assert.Contains(t, flashText(t, v), "Pulled")
}

func TestStatus_PWithoutUpstreamPromptsAndSetsIt(t *testing.T) {
	// given a local branch with no upstream and a commit of its own
	dir, _ := buildRefsRepo(t)
	runGit(t, dir, "checkout", "-q", "dev")
	writeFile(t, dir, "dev.txt", "dev\n")
	runGit(t, dir, "add", "dev.txt")
	runGit(t, dir, "commit", "-q", "-m", "dev work")
	t.Chdir(dir)
	v := launchStatus(t)
	var offered []string
	v.pick = func(title string, options []string) (int, bool) {
		assert.Equal(t, "Set upstream", title)
		offered = options

		return indexOf(t, options, "origin/topic"), true
	}

	// when P runs on the branch with no upstream
	press(t, v, ui.KeyShiftP)

	// then the prompt offered the remote branches, set the picked upstream, and pushed to it
	assert.Equal(t, []string{"origin/main", "origin/topic"}, offered)
	assert.Equal(t, "origin/topic", upstreamOf(t, dir, "dev"))
	assert.Contains(t, runGit(t, dir, "ls-remote", "origin", "topic"), headOf(t, dir))
	assert.Contains(t, flashText(t, v), "Pushed")
}

// pushRemoteCommit clones bare, commits one file on branch's remote tip, pushes it, and returns the new tip.
func pushRemoteCommit(t *testing.T, bare, branch, name, content, message string) string {
	t.Helper()

	return pushRemoteCommitOn(t, bare, branch, branch, name, content, message)
}

// pushRemoteCommitOn commits on sourceBranch of a clone of bare and pushes the commit to targetBranch.
func pushRemoteCommitOn(t *testing.T, bare, sourceBranch, targetBranch, name, content, message string) string {
	t.Helper()
	root := filepath.Dir(bare)
	other := filepath.Join(t.TempDir(), "other")
	runGit(t, root, "clone", "-q", bare, other)
	runGit(t, other, "config", "user.name", "G1t Other")
	runGit(t, other, "config", "user.email", "other@example.com")
	runGit(t, other, "config", "commit.gpgsign", "false")
	runGit(t, other, "checkout", "-q", "-B", sourceBranch, "origin/"+sourceBranch)
	writeFile(t, other, name, content)
	runGit(t, other, "add", name)
	runGit(t, other, "commit", "-q", "-m", message)
	runGit(t, other, "push", "-q", "origin", "HEAD:"+targetBranch)

	return headOf(t, other)
}

// remoteHeadOf reads the tip branch names on origin.
func remoteHeadOf(t *testing.T, dir, branch string) string {
	t.Helper()
	fields := strings.Fields(runGit(t, dir, "ls-remote", "origin", branch))
	if len(fields) == 0 {
		return ""
	}

	return fields[0]
}

// indexOf reports the position of want in options, failing the test when it is missing.
func indexOf(t *testing.T, options []string, want string) int {
	t.Helper()
	for i, option := range options {
		if option == want {
			return i
		}
	}
	require.FailNowf(t, "option not offered", "want %q in %v", want, options)

	return -1
}
