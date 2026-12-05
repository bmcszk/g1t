// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/git"
	"github.com/bmcszk/g1t/internal/gitpipe"
	"github.com/bmcszk/g1t/internal/ui"
)

func TestSelectedLines_InHunkModeReportsEveryChangeOfTheSelectedHunk(t *testing.T) {
	// given hunk mode and the cursor on an unchanged line of the second hunk
	v := launchStageDiff(t, false, stageChange)
	v.GetTable().Select(diffRowWith(t, v, " line19"), 0)

	// when
	refs := v.SelectedLines()

	// then the hunk's change is reported and its unchanged lines are not
	assert.Equal(t, []string{"-line20", "+L20"}, stageLines(t, v, refs))
}

func TestSelectedLines_InHunkModeOnAHunkHeaderReportsThatHunk(t *testing.T) {
	// given hunk mode with the cursor on the header of the last hunk
	v := launchStageDiff(t, false, stageChange)
	require.Equal(t, 3, diffHunkCount(v))

	// when
	v.GetTable().Select(diffHunkRow(t, v, 2), 0)
	refs := v.SelectedLines()

	// then every change of that hunk is reported
	assert.Equal(t, []string{"-line33", "-line34", "-line35", "-line36", "+L33", "+L34", "+L35", "+L36"}, stageLines(t, v, refs))
}

func TestSelectedLines_InLineModeReportsTheChangedLineUnderTheCursor(t *testing.T) {
	// given line mode with the cursor on one added line
	v := launchStageDiff(t, false, stageChange)
	pressDiffKey(t, v, ui.KeyA)
	v.GetTable().Select(diffRowWith(t, v, "+L35"), 0)

	// when
	refs := v.SelectedLines()

	// then the change that line belongs to is reported, both halves of it
	assert.Equal(t, []string{"-line35", "+L35"}, stageLines(t, v, refs))
}

func TestSelectedLines_InLineModeIgnoresARowThatHoldsNoChange(t *testing.T) {
	// given line mode with the cursor on an unchanged line
	v := launchStageDiff(t, false, stageChange)
	pressDiffKey(t, v, ui.KeyA)

	// when
	v.GetTable().Select(diffRowWith(t, v, " line19"), 0)

	// then nothing is offered for staging
	assert.Empty(t, v.SelectedLines())
}

func TestSelectedLines_InLineModeIncludesEveryMarkedLine(t *testing.T) {
	// given two marked changes in different hunks
	v := launchStageDiff(t, false, stageChange)
	pressDiffKey(t, v, ui.KeyA)
	v.GetTable().ToggleMarkAt(diffRowWith(t, v, "+L33"))
	v.GetTable().ToggleMarkAt(diffRowWith(t, v, "-line03"))

	// when
	refs := v.SelectedLines()

	// then both are reported in stream order, whatever order they were marked in
	assert.Equal(t, []string{"-line03", "+L03", "-line33", "+L33"}, stageLines(t, v, refs))
}

func TestSelectedLines_IgnoresARowThatIsNotAPatchLine(t *testing.T) {
	// given a commit diff, whose message and diffstat rows are not patch lines
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	v := launchDiffCommit(t, f.second)
	pressDiffKey(t, v, ui.KeyA)

	// when
	v.GetTable().Select(1, 0)

	// then
	assert.Empty(t, v.SelectedLines())
}

func TestDiff_HunkModeIsTheDefaultAndToggles(t *testing.T) {
	// given a fresh diff view
	v := launchStageDiff(t, false, stageChange)

	// when the mode is toggled twice
	assert.False(t, v.lineMode, "hunk mode is the default, as in lazygit")
	pressDiffKey(t, v, ui.KeyA)
	lineMode := v.lineMode
	pressDiffKey(t, v, ui.KeyA)

	// then it flips and flips back, and enter stays free for the line-edit slice
	assert.True(t, lineMode)
	assert.False(t, v.lineMode)
}

func TestDiff_VSpansTheMarkedRange(t *testing.T) {
	// given one mark and the cursor a few rows below it
	v := launchStageDiff(t, false, stageChange)
	first := diffRowWith(t, v, "+L35")
	v.GetTable().ToggleMarkAt(first)
	v.GetTable().Select(first+2, 0)

	// when
	pressDiffKey(t, v, ui.KeyV)

	// then the rows between them joined the marks
	marked := v.GetTable().GetSelectedItems()
	assert.Greater(t, len(marked), 1)
	id, ok := v.GetTable().GetRowID(first)
	require.True(t, ok)
	assert.True(t, v.GetTable().IsMarked(id))
}

func TestDiff_SpaceStagesTheSelectedHunk(t *testing.T) {
	// given hunk mode on the second hunk of an unstaged file diff
	v := launchStageDiff(t, false, stageChange)
	v.GetTable().Select(diffRowWith(t, v, " line19"), 0)

	// when
	pressDiffKey(t, v, ui.KeySpace)

	// then the index holds that hunk alone and the worktree keeps the other changes
	assert.Equal(t, `@@ -20 +20 @@ line19
-line20
+L20
`, diffBody(t, v.diffDir(), "diff", "--cached", "--no-color", "--unified=0"))
	assert.Equal(t, `@@ -3 +3 @@ line02
-line03
+L03
@@ -33,4 +33,4 @@ line32
-line33
-line34
-line35
-line36
+L33
+L34
+L35
+L36
`, diffBody(t, v.diffDir(), "diff", "--no-color", "--unified=0"))
}

func TestDiff_SpaceStagesTwoSelectedHunksAsOnePatch(t *testing.T) {
	// given two marked hunks
	v := launchStageDiff(t, false, stageChange)
	pressDiffKey(t, v, ui.KeyA)
	for _, text := range []string{"-line03", "+L03", "-line20", "+L20"} {
		v.GetTable().ToggleMarkAt(diffRowWith(t, v, text))
	}

	// when one space stages the selection
	pressDiffKey(t, v, ui.KeySpace)

	// then both hunks reached the index in one patch
	assert.Equal(t, `@@ -3 +3 @@ line02
-line03
+L03
@@ -20 +20 @@ line19
-line20
+L20
`, diffBody(t, v.diffDir(), "diff", "--cached", "--no-color", "--unified=0"))
}

func TestDiff_SpaceStagesASingleSelectedLine(t *testing.T) {
	// given line mode with one changed line picked
	v := launchStageDiff(t, false, stageChange)
	pressDiffKey(t, v, ui.KeyA)
	v.GetTable().Select(diffRowWith(t, v, "-line20"), 0)

	// when
	pressDiffKey(t, v, ui.KeySpace)

	// then only that change reached the index
	assert.Equal(t, `@@ -20 +20 @@ line19
-line20
+L20
`, diffBody(t, v.diffDir(), "diff", "--cached", "--no-color", "--unified=0"))
}

func TestDiff_SpaceUnstagesTheSelectedHunkOfTheStagedSide(t *testing.T) {
	// given the staged side of a file diff, in hunk mode
	v := launchStageDiff(t, true, stageChange)
	indexBefore := indexTree(t, v.diffDir())
	v.GetTable().Select(diffRowWith(t, v, " line19"), 0)

	// when
	pressDiffKey(t, v, ui.KeySpace)

	// then that hunk left the index and the worktree still holds every edit
	assert.NotEqual(t, indexBefore, indexTree(t, v.diffDir()))
	assert.Equal(t, `@@ -20 +20 @@ line19
-line20
+L20
`, diffBody(t, v.diffDir(), "diff", "--no-color", "--unified=0"))
	assert.Equal(t, `@@ -3 +3 @@ line02
-line03
+L03
@@ -33,4 +33,4 @@ line32
-line33
-line34
-line35
-line36
+L33
+L34
+L35
+L36
`, diffBody(t, v.diffDir(), "diff", "--cached", "--no-color", "--unified=0"))
}

func TestDiff_StageAndUnstageRestoreTheIndexTree(t *testing.T) {
	// given the staged side of a worktree diff, whose tree the test records first
	v := launchStageDiff(t, true, stageChange)
	before := indexTree(t, v.diffDir())
	v.GetTable().Select(diffRowWith(t, v, " line19"), 0)

	// when the selection leaves the index and is staged back through a reloaded view
	pressDiffKey(t, v, ui.KeySpace)
	mid := indexTree(t, v.diffDir())
	v.toggle[diffStagedOpt] = false
	v.load()
	require.Equal(t, `@@ -20 +20 @@ line19
-line20
+L20
`, diffBody(t, v.diffDir(), "diff", "--no-color", "--unified=0"))
	v.GetTable().Select(diffRowWith(t, v, " line19"), 0)
	pressDiffKey(t, v, ui.KeySpace)

	// then the index is byte-identical to where it started
	require.NotEqual(t, before, mid)
	assert.Equal(t, before, indexTree(t, v.diffDir()))
}

func TestDiff_SpaceOnACommitDiffShowsWhyThereIsNothingToStage(t *testing.T) {
	// given a commit diff, whose rows are history rather than a stageable side
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	v := launchDiffCommit(t, f.second)
	v.GetTable().Select(diffRowWith(t, v, "+LINE02"), 0)

	// when
	pressDiffKey(t, v, ui.KeySpace)

	// then nothing is written and the view says why
	assert.Contains(t, v.App().Flash().Last().Text, "worktree diff")
}

func TestDiff_SpaceWithoutASelectionSaysSoInsteadOfWriting(t *testing.T) {
	// given hunk mode with the cursor on a file header row
	v := launchStageDiff(t, false, stageChange)
	v.GetTable().Select(diffRowWith(t, v, "diff --git"), 0)

	// when
	pressDiffKey(t, v, ui.KeySpace)

	// then nothing is staged and the view explains it
	assert.Contains(t, v.App().Flash().Last().Text, "stage")
	assert.Empty(t, stagedPaths(t, v.diffDir()))
}

func TestDiff_SpaceSurfacesGitsOwnWordsWhenAPatchDoesNotApply(t *testing.T) {
	// given a painted worktree diff whose hunk left the index already, so the patch has nothing left to add
	dir := buildStageRepo(t, stageChange)
	t.Chdir(dir)
	v := launchDiffFile(t, stageFile, false)
	v.GetTable().Select(diffRowWith(t, v, " line19"), 0)
	runGit(t, dir, "add", stageFile)

	// when
	pressDiffKey(t, v, ui.KeySpace)

	// then git's stderr is what the view shows, verbatim
	assert.Contains(t, v.App().Flash().Last().Text, "patch does not apply")
}

const stageFile = "f.txt"

// stageChange is the worktree edit every staging test drives: one changed line in three hunks, four in the last.
var stageChange = map[int]string{3: "L03", 20: "L20", 33: "L33", 34: "L34", 35: "L35", 36: "L36"}

// launchStageDiff opens one file's diff in a repository holding the staged-or-unstaged fixture edit.
func launchStageDiff(t *testing.T, staged bool, changes map[int]string) *Diff {
	t.Helper()
	dir := buildStageRepo(t, changes)
	if staged {
		runGit(t, dir, "add", "-A")
	}
	t.Chdir(dir)
	return launchDiffFile(t, stageFile, staged)
}

// buildStageRepo lays out the fixture: forty numbered lines committed, then the changes left in the worktree.
func buildStageRepo(t *testing.T, changes map[int]string) string {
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
	writeFile(t, dir, stageFile, numberedLines(40))
	runGit(t, dir, "add", stageFile)
	runGit(t, dir, "commit", "-q", "-m", "numbered base")
	writeFile(t, dir, stageFile, replaceFileLines(numberedLines(40), changes))

	return dir
}

// diffDir is the fixture directory the view reads.
func (d *Diff) diffDir() string {
	return d.path
}

// stageLines renders a selection as its changed lines, so a failure names content rather than indices.
func stageLines(t *testing.T, d *Diff, refs []gitpipe.DiffLineRef) []string {
	t.Helper()
	lines, err := gitpipe.DiffWorktree(context.Background(), git.Repo{Path: d.diffDir()}, d.opts)
	require.NoError(t, err)
	rendered := make([]string, 0, len(refs))
	for _, ref := range refs {
		rendered = append(rendered, streamLineAt(t, lines, ref).Raw())
	}

	return rendered
}

// streamLineAt resolves one reference against the stream the view was painted from.
func streamLineAt(t *testing.T, lines []gitpipe.DiffLine, ref gitpipe.DiffLineRef) gitpipe.DiffLine {
	t.Helper()
	file, hunk, index := "", -1, 0
	for _, line := range lines {
		if rest, ok := strings.CutPrefix(line.Text, "diff --git "); ok && line.Kind == gitpipe.DiffFileHdr {
			_, after, _ := strings.Cut(rest, " b/")
			file, hunk, index = after, -1, 0
			continue
		}
		if line.Kind == gitpipe.DiffHunkHdr {
			hunk++
			index = 0
			continue
		}
		if file == ref.File && hunk == ref.HunkIdx && index == ref.LineIdx {
			return line
		}
		index++
	}
	require.FailNowf(t, "no stream line at reference", "%+v", ref)

	return gitpipe.DiffLine{}
}

// diffRowWith returns the table row whose text is the given patch line.
func diffRowWith(t *testing.T, v *Diff, text string) int {
	t.Helper()
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		if strings.HasPrefix(strings.TrimRight(v.GetTable().GetCell(row, 2).Text, " "), text) {
			return row
		}
	}
	require.FailNowf(t, "patch row not found", "text %q", text)

	return 0
}

// diffHunkRow returns the table row of the given hunk header, counted from zero.
func diffHunkRow(t *testing.T, v *Diff, hunk int) int {
	t.Helper()
	seen := 0
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		if strings.HasPrefix(v.GetTable().GetCell(row, 2).Text, "@@ ") {
			if seen == hunk {
				return row
			}
			seen++
		}
	}
	require.FailNowf(t, "hunk row not found", "hunk %d", hunk)

	return 0
}

// diffBody renders one git patch command's body, its file header rows dropped so a golden names only the change.
func diffBody(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out := strings.Split(strings.TrimRight(runGit(t, dir, args...), "\n"), "\n")
	body := make([]string, 0, len(out))
	for _, line := range out {
		if strings.HasPrefix(line, "diff --git ") || strings.HasPrefix(line, "index ") ||
			strings.HasPrefix(line, "--- ") || strings.HasPrefix(line, "+++ ") ||
			strings.HasPrefix(line, "new file mode ") {
			continue
		}
		body = append(body, line)
	}
	if len(body) == 0 {
		return ""
	}

	return strings.Join(body, "\n") + "\n"
}

// indexTree writes the index out as a tree: the state the next commit would record.
func indexTree(t *testing.T, dir string) string {
	t.Helper()

	return strings.TrimSpace(runGit(t, dir, "write-tree"))
}

func numberedLines(count int) string {
	var out strings.Builder
	for i := 1; i <= count; i++ {
		fmt.Fprintf(&out, "line%02d\n", i)
	}

	return out.String()
}
