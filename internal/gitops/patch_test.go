// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/git"
	"github.com/bmcszk/g1t/internal/gitops"
	"github.com/bmcszk/g1t/internal/gitpipe"
)

func TestStageSelection_StagesHunkTwoWholeAndTwoOfFourLinesInHunkThree(t *testing.T) {
	// given a worktree with three hunks: one changed line in the first two, four changes in the third
	h := newHarness(t)
	h.write("f.txt", numberedLines(40))
	h.commitAll("numbered base")
	h.write("f.txt", replaceLines(numberedLines(40), map[int]string{
		3: "L03", 20: "L20", 33: "L33", 34: "L34", 35: "L35", 36: "L36",
	}))
	index := newPatchIndex(t, worktreePatch(t, h))
	ops := h.ops()

	// when hunk 2 is staged whole and two of hunk 3's four changes are staged line by line
	selection := append(index.hunk(1), index.change(2, "line33", "L33")...)
	selection = append(selection, index.change(2, "line35", "L35")...)
	patch, err := gitpipe.PatchFor(index.lines, selection)
	require.NoError(t, err)
	record, err := ops.StageSelection(t.Context(), patch)

	// then the commit holds exactly the staged subset and the rest stays in the worktree
	require.NoError(t, err)
	assert.Equal(t, gitops.OpStage, record.Kind)
	assert.True(t, record.Undoable)
	h.git("commit", "-q", "-m", "staged selection")
	assert.Equal(t, `@@ -20 +20 @@ line19
-line20
+L20
@@ -33 +33 @@ line32
-line33
+L33
@@ -35 +35 @@ line34
-line35
+L35
`, diffAt(t, h, "show", "--no-color", "--format=", "--unified=0", "HEAD"))
	assert.Equal(t, `@@ -3 +3 @@ line02
-line03
+L03
@@ -34 +34 @@ L33
-line34
+L34
@@ -36 +36 @@ L35
-line36
+L36
`, diffAt(t, h, "diff", "--no-color", "--unified=0"))
}

func TestUnstageSelection_LeavesTheIndexWhereItStarted(t *testing.T) {
	// given every change staged, at a tree the test records before the round trip
	h := newHarness(t)
	h.write("f.txt", numberedLines(40))
	h.commitAll("numbered base")
	h.write("f.txt", replaceLines(numberedLines(40), map[int]string{3: "L03", 20: "L20", 33: "L33", 34: "L34"}))
	h.git("add", "-A")
	before := indexTree(t, h)
	index := newPatchIndex(t, stagedPatch(t, h))
	selection := append(index.hunk(0), index.change(1, "line20", "L20")...)
	ops := h.ops()

	// when the selection is unstaged off the staged stream and then staged back the same way
	patch, err := gitpipe.PatchFor(index.lines, selection)
	require.NoError(t, err)
	_, err = ops.UnstageSelection(t.Context(), patch)
	require.NoError(t, err)
	_, err = ops.StageSelection(t.Context(), patch)
	require.NoError(t, err)

	// then the index is byte-identical to where it started, so write-tree matches
	assert.Equal(t, before, indexTree(t, h))
}

func TestUnstageSelection_TakesTheSelectedLinesBackOutOfTheIndex(t *testing.T) {
	// given two staged changes in one file
	h := newHarness(t)
	h.write("f.txt", numberedLines(20))
	h.commitAll("numbered base")
	h.write("f.txt", replaceLines(numberedLines(20), map[int]string{3: "L03", 13: "L13"}))
	h.git("add", "-A")
	index := newPatchIndex(t, stagedPatch(t, h))
	before := indexTree(t, h)

	// when one of them leaves the index
	selection := index.change(0, "line03", "L03")
	patch, err := gitpipe.PatchFor(index.lines, selection)
	require.NoError(t, err)
	record, err := h.ops().UnstageSelection(t.Context(), patch)

	// then only the other change is still staged, and the op records how to put it back
	require.NoError(t, err)
	assert.Equal(t, gitops.OpUnstage, record.Kind)
	assert.NotEqual(t, before, indexTree(t, h))
	assert.Equal(t, `@@ -13 +13 @@ line12
-line13
+L13
`, diffAt(t, h, "diff", "--cached", "--no-color", "--unified=0"))
	require.NoError(t, record.Inverse(t.Context()))
	assert.Equal(t, before, indexTree(t, h))
}

func TestStageSelection_RefusesAPatchGitRejectsAndKeepsItsStderr(t *testing.T) {
	// given a patch whose context no longer matches a changed file
	h := newHarness(t)
	h.write("f.txt", "one\ntwo\nthree\n")
	h.commitAll("lines")
	stale := "diff --git a/f.txt b/f.txt\n--- a/f.txt\n+++ b/f.txt\n@@ -1,3 +1,3 @@\n un\n-e\n+E\n deux\n"
	h.write("f.txt", "one\ndeux\ntrois\n")

	// when
	_, err := h.ops().StageSelection(t.Context(), stale)

	// then git's own words come through and the index did not move
	require.Error(t, err)
	assert.Contains(t, err.Error(), "patch does not apply")
	assert.Contains(t, err.Error(), "f.txt")
	assert.Empty(t, strings.TrimSpace(h.git("diff", "--cached", "--name-only")))
}

func TestUnstageSelection_RefusesWhenTheIndexDoesNotHoldTheLines(t *testing.T) {
	// given a clean index and a patch written against staged content
	h := newHarness(t)
	h.write("f.txt", "one\ntwo\n")
	h.commitAll("lines")
	patch := "diff --git a/f.txt b/f.txt\n--- a/f.txt\n+++ b/f.txt\n@@ -1,2 +1,2 @@\n one\n-two\n+TWO\n"

	// when
	_, err := h.ops().UnstageSelection(t.Context(), patch)

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "patch does not apply")
}

func TestStageSelection_RefusesAnEmptyPatch(t *testing.T) {
	// given
	h := newHarness(t)

	// when
	_, err := h.ops().StageSelection(t.Context(), "")

	// then
	require.ErrorIs(t, err, gitops.ErrNoPatch)
}

// patchIndex resolves the references the diff view would hand over: one per hunk body line, numbered per file and hunk.
type patchIndex struct {
	lines []gitpipe.DiffLine
	refs  []gitpipe.DiffLineRef
}

func newPatchIndex(t *testing.T, lines []gitpipe.DiffLine) patchIndex {
	t.Helper()
	refs := make([]gitpipe.DiffLineRef, 0, len(lines))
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
		refs = append(refs, gitpipe.DiffLineRef{File: file, HunkIdx: hunk, LineIdx: index})
		index++
	}
	require.NotEmpty(t, refs)

	return patchIndex{lines: lines, refs: refs}
}

// hunk picks every line of one hunk, which is what hunk mode hands the transformer.
func (p patchIndex) hunk(hunk int) []gitpipe.DiffLineRef {
	picked := make([]gitpipe.DiffLineRef, 0, len(p.refs))
	for _, ref := range p.refs {
		if ref.HunkIdx == hunk {
			picked = append(picked, ref)
		}
	}

	return picked
}

// change picks the deletion of one hunk by its text together with the addition that replaces it.
func (p patchIndex) change(hunk int, del, add string) []gitpipe.DiffLineRef {
	deletion := p.line(hunk, "-", del)
	addition := p.line(hunk, "+", add)

	return []gitpipe.DiffLineRef{deletion, addition}
}

// line resolves one changed line of a hunk by its prefix and text, so a test names a change instead of an index.
func (p patchIndex) line(hunk int, prefix, text string) gitpipe.DiffLineRef {
	var (
		found []gitpipe.DiffLineRef
		file  string
		hunks int
		index int
	)
	for _, line := range p.lines {
		if rest, ok := strings.CutPrefix(line.Text, "diff --git "); ok && line.Kind == gitpipe.DiffFileHdr {
			_, after, _ := strings.Cut(rest, " b/")
			file, hunks, index = after, -1, 0
			continue
		}
		if line.Kind == gitpipe.DiffHunkHdr {
			hunks++
			index = 0
			continue
		}
		if hunks == hunk && line.Raw() == prefix+text {
			found = append(found, gitpipe.DiffLineRef{File: file, HunkIdx: hunks, LineIdx: index})
		}
		index++
	}
	if len(found) != 1 {
		panic("line " + prefix + text + ": want exactly one match")
	}

	return found[0]
}

// worktreePatch reads the unstaged patch of the harness repo.
func worktreePatch(t *testing.T, h *harness) []gitpipe.DiffLine {
	t.Helper()
	lines, err := gitpipe.DiffWorktree(context.Background(), git.Repo{Path: h.dir}, gitpipe.DiffOpts{Context: 3})
	require.NoError(t, err)
	require.NotEmpty(t, lines)

	return lines
}

// stagedPatch reads the staged patch of the harness repo.
func stagedPatch(t *testing.T, h *harness) []gitpipe.DiffLine {
	t.Helper()
	lines, err := gitpipe.DiffStaged(context.Background(), git.Repo{Path: h.dir}, gitpipe.DiffOpts{Context: 3})
	require.NoError(t, err)
	require.NotEmpty(t, lines)

	return lines
}

func numberedLines(count int) string {
	var out strings.Builder
	for i := 1; i <= count; i++ {
		fmt.Fprintf(&out, "line%02d\n", i)
	}

	return out.String()
}

// replaceLines rewrites the numbered 1-based lines listed in changes, keeping every other line.
func replaceLines(content string, changes map[int]string) string {
	lines := strings.Split(strings.TrimRight(content, "\n"), "\n")
	for number, text := range changes {
		lines[number-1] = text
	}

	return strings.Join(lines, "\n") + "\n"
}

// indexTree writes the index out as a tree, which is the state the next commit would record: the AC 2 comparison.
func indexTree(t *testing.T, h *harness) string {
	t.Helper()

	return strings.TrimSpace(h.git("write-tree"))
}

// diffAt runs one read-only git command and keeps only its patch body, which is the golden shape the AC names.
func diffAt(t *testing.T, h *harness, args ...string) string {
	t.Helper()
	out := strings.Split(strings.TrimRight(h.git(args...), "\n"), "\n")
	body := make([]string, 0, len(out))
	for _, line := range out {
		if strings.HasPrefix(line, "diff --git ") || strings.HasPrefix(line, "index ") ||
			strings.HasPrefix(line, "--- ") || strings.HasPrefix(line, "+++ ") {
			continue
		}
		body = append(body, line)
	}

	return strings.Join(body, "\n") + "\n"
}
