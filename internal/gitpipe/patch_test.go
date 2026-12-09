// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitpipe_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/git"
	"github.com/bmcszk/g1t/internal/gitpipe"
)

type patchCase struct {
	name     string
	changes  map[int]string
	context  int
	selected []string
	want     string
}

const (
	patchWantKeepsContext = `@@ -1,6 +1,6 @@
 line01
 line02
-line03
+L03
 line04
 line05
 line06
`

	patchWantUnselectedDeletionAsContext = `@@ -11,6 +11,7 @@
 line11
 line12
 line13
+L13
 line14
 line15
 line16
`

	patchWantDropsUnselectedAddition = `@@ -10,7 +10,6 @@
 line10
 line11
 line12
-line13
 line14
 line15
 line16
`

	patchWantSplitsTheHunks = `@@ -1,6 +1,6 @@
 line01
 line02
-line03
+L03
 line04
 line05
 line06
@@ -10,7 +10,7 @@
 line10
 line11
 line12
-line13
+L13
 line14
 line15
 line16
`

	patchWantKeepsOneHunkSixLinesApart = `@@ -1,13 +1,13 @@
 line01
 line02
-line03
+L03
 line04
 line05
 line06
 line07
 line08
 line09
-line10
+L10
 line11
 line12
 line13
`
)

func TestPatchFor_BuildsTheSubPatchOfASelection(t *testing.T) {
	// given one worktree per case: two changes far apart so a wide diff folds them into one hunk
	cases := []patchCase{
		{
			name:     "one change keeps three context lines each side",
			changes:  map[int]string{3: "L03"},
			context:  3,
			selected: []string{"-line03", "+L03"},
			want:     patchWantKeepsContext,
		},
		{
			name:     "an unselected deletion stays behind as context",
			changes:  map[int]string{3: "L03", 13: "L13"},
			context:  10,
			selected: []string{"+L13"},
			want:     patchWantUnselectedDeletionAsContext,
		},
		{
			name:     "an unselected addition is dropped from the patch",
			changes:  map[int]string{3: "L03", 13: "L13"},
			context:  10,
			selected: []string{"-line13"},
			want:     patchWantDropsUnselectedAddition,
		},
		{
			name:     "selections far apart split into one hunk each",
			changes:  map[int]string{3: "L03", 13: "L13"},
			context:  10,
			selected: []string{"-line03", "+L03", "-line13", "+L13"},
			want:     patchWantSplitsTheHunks,
		},
		{
			name:     "selections six context lines apart stay in one hunk",
			changes:  map[int]string{3: "L03", 10: "L10"},
			context:  3,
			selected: []string{"-line03", "+L03", "-line10", "+L10"},
			want:     patchWantKeepsOneHunkSixLinesApart,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newRepo(t)
			base := numberedLines(20)
			r.write("f.txt", base)
			r.commitAll()
			r.write("f.txt", replaceLines(base, c.changes))
			lines := worktreePatch(t, r, gitpipe.DiffOpts{Context: c.context})

			// when
			patch, err := gitpipe.PatchFor(lines, refsOf(t, lines, c.selected...))

			// then
			require.NoError(t, err)
			assert.Equal(t, headerText(lines)+c.want, patch)
		})
	}
}

func TestPatchFor_SplitsAZeroContextHunkIntoThePickedLines(t *testing.T) {
	// given a zero-context hunk holding two additions, where the caller picks one of them
	r := newRepo(t)
	r.write("f.txt", numberedLines(15))
	r.commitAll()
	r.write("f.txt", numberedLines(15)+"X1\nX2\n")
	lines := worktreePatch(t, r, gitpipe.DiffOpts{Context: -1})

	// when
	patch, err := gitpipe.PatchFor(lines, refsOf(t, lines, "+X1"))

	// then the sub-patch carries that addition alone, with no context for git to match on
	require.NoError(t, err)
	assert.Equal(t, headerText(lines)+"@@ -15,0 +16 @@\n+X1\n", patch)
	assert.Equal(t, "line01\nline02\nline03\nline04\nline05\nline06\nline07\nline08\nline09\nline10\n"+
		"line11\nline12\nline13\nline14\nline15\nX1", strings.TrimSuffix(appliedContent(t, r, patch), "\n"))
	assert.Equal(t, []string{"+X2"}, addedLines(r.git("diff", "--no-color")))
}

func TestPatchFor_OmitsABinaryFileBlock(t *testing.T) {
	// given a worktree holding one text change and one binary change
	r := newRepo(t)
	r.write("f.txt", numberedLines(20))
	r.write("raw.bin", "\x00alpha\x00beta\n")
	r.commitAll()
	r.write("f.txt", replaceLines(numberedLines(20), map[int]string{3: "L03"}))
	r.write("raw.bin", "\x00alpha\x00gamma\n")
	lines := worktreePatch(t, r, gitpipe.DiffOpts{Context: 3})
	require.Contains(t, strings.Join(fileHeaders(lines), "\n"), "raw.bin")

	// when
	patch, err := gitpipe.PatchFor(lines, refsOf(t, lines, "-line03", "+L03"))

	// then the patch stages the text change alone
	require.NoError(t, err)
	assert.NotContains(t, patch, "raw.bin")
	assert.Equal(t, "f.txt\n", applyCached(t, r, patch))
}

func TestPatchFor_KeepsTheNoNewlineMarkerOnASelectedLine(t *testing.T) {
	// given a worktree whose file ends without a newline, before and after the change
	r := newRepo(t)
	r.write("f.txt", "one\ntwo")
	r.commitAll()
	r.write("f.txt", "one\nTWO")
	lines := worktreePatch(t, r, gitpipe.DiffOpts{Context: 3})

	// when
	patch, err := gitpipe.PatchFor(lines, refsOf(t, lines, "-two", "+TWO"))

	// then the marker rides on both selected lines and git stages the bytes unchanged
	require.NoError(t, err)
	assert.Equal(t, "one\nTWO", appliedContent(t, r, patch))
	assert.Equal(t, 2, strings.Count(patch, "\\ No newline at end of file\n"))
}

func TestPatchFor_PreservesCRLFBytes(t *testing.T) {
	// given a worktree whose file uses CRLF endings
	r := newRepo(t)
	r.write("f.txt", "a\r\nb\r\nc\r\n")
	r.commitAll()
	r.write("f.txt", "a\r\nB\r\nc\r\n")
	lines := worktreePatch(t, r, gitpipe.DiffOpts{Context: 3})

	// when
	patch, err := gitpipe.PatchFor(lines, refsOf(t, lines, "-b", "+B"))

	// then the patch carries the carriage returns and stages the CRLF bytes exactly
	require.NoError(t, err)
	assert.Equal(t, "a\r\nB\r\nc\r\n", appliedContent(t, r, patch))
	assert.Contains(t, patch, "-b\r\n")
}

func TestPatchFor_RefusesAnEmptySelection(t *testing.T) {
	// given a stream and nothing picked in it
	r := newRepo(t)
	r.write("f.txt", numberedLines(20))
	r.commitAll()
	r.write("f.txt", replaceLines(numberedLines(20), map[int]string{3: "L03"}))
	lines := worktreePatch(t, r, gitpipe.DiffOpts{Context: 3})

	// when
	_, err := gitpipe.PatchFor(lines, nil)

	// then
	require.ErrorIs(t, err, gitpipe.ErrNoSelection)
}

func TestPatchFor_RefusesASelectionTheDiffDoesNotHold(t *testing.T) {
	// given a stream and a line reference past its last hunk line
	r := newRepo(t)
	r.write("f.txt", numberedLines(20))
	r.commitAll()
	r.write("f.txt", replaceLines(numberedLines(20), map[int]string{3: "L03"}))
	lines := worktreePatch(t, r, gitpipe.DiffOpts{Context: 3})

	// when
	_, err := gitpipe.PatchFor(lines, []gitpipe.DiffLineRef{{File: "f.txt", HunkIdx: 0, LineIdx: 99}})

	// then
	require.ErrorIs(t, err, gitpipe.ErrStaleLine)
}

func TestPatchFor_RefusesAWordDiffStream(t *testing.T) {
	// given a word diff, whose lines carry tokens rather than a patch body
	r := newRepo(t)
	r.write("f.txt", numberedLines(20))
	r.commitAll()
	r.write("f.txt", replaceLines(numberedLines(20), map[int]string{3: "L03"}))
	lines := worktreePatch(t, r, gitpipe.DiffOpts{Context: 3, WordDiff: true})
	ref := gitpipe.DiffLineRef{File: "f.txt", HunkIdx: 0, LineIdx: 2}

	// when
	_, err := gitpipe.PatchFor(lines, []gitpipe.DiffLineRef{ref})

	// then
	require.ErrorIs(t, err, gitpipe.ErrWordDiff)
}

// worktreePatch reads the whole worktree patch of the fixture repo.
func worktreePatch(t *testing.T, r *repo, opts gitpipe.DiffOpts) []gitpipe.DiffLine {
	t.Helper()
	lines, err := gitpipe.DiffWorktree(context.Background(), git.Repo{Path: r.dir}, opts)
	require.NoError(t, err)
	require.NotEmpty(t, lines)

	return lines
}

// refsOf resolves the picked patch lines by their raw text, failing when one is missing or ambiguous.
func refsOf(t *testing.T, lines []gitpipe.DiffLine, raw ...string) []gitpipe.DiffLineRef {
	t.Helper()
	refs := make([]gitpipe.DiffLineRef, 0, len(raw))
	for _, want := range raw {
		refs = append(refs, lineRef(t, lines, want))
	}

	return refs
}

func lineRef(t *testing.T, lines []gitpipe.DiffLine, raw string) gitpipe.DiffLineRef {
	t.Helper()
	var (
		found []gitpipe.DiffLineRef
		file  string
		hunk  int
		index int
	)
	for _, line := range lines {
		switch line.Kind {
		case gitpipe.DiffFileHdr:
			if rest, ok := strings.CutPrefix(line.Text, "diff --git "); ok {
				file, hunk, index = diffFileOf(rest), 0, 0
			}
			continue
		case gitpipe.DiffHunkHdr:
			hunk++
			index = 0
			continue
		}
		if line.Raw() == raw {
			found = append(found, gitpipe.DiffLineRef{File: file, HunkIdx: hunk - 1, LineIdx: index})
		}
		index++
	}
	require.Lenf(t, found, 1, "patch line %q", raw)

	return found[0]
}

// diffFileOf reads the post-image path out of the rest of a `diff --git a/x b/x` header.
func diffFileOf(rest string) string {
	_, after, ok := strings.Cut(rest, " b/")
	if !ok {
		return rest
	}

	return after
}

// headerText renders the file header lines the patch copies verbatim.
func headerText(lines []gitpipe.DiffLine) string {
	var out strings.Builder
	for _, line := range lines {
		if line.Kind == gitpipe.DiffFileHdr {
			out.WriteString(line.Emit())
		}
	}

	return out.String()
}

// addedLines renders the additions of a patch, which is what a remainder assertion names.
func addedLines(patch string) []string {
	added := make([]string, 0, 4)
	for _, line := range strings.Split(patch, "\n") {
		if strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++") {
			added = append(added, line)
		}
	}

	return added
}

// applyPatch hands a patch to git on its standard input and reports git's own verdict, which is the only authority on
// whether a sub-patch is usable.
func applyPatch(r *repo, patch string) error {
	cmd := exec.CommandContext(context.Background(), "git", "apply", "--cached", "-")
	cmd.Dir = r.dir
	cmd.Stdin = strings.NewReader(patch)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git apply: %w: %s", err, out)
	}

	return nil
}

// applyCached applies the patch to the index and reports the staged paths, proving git accepted the bytes.
func applyCached(t *testing.T, r *repo, patch string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "selection.patch")
	require.NoError(t, os.WriteFile(path, []byte(patch), 0o600))
	r.git("apply", "--cached", path)

	return r.git("diff", "--cached", "--name-only")
}

// appliedContent stages the patch and reads the staged blob back, so an assertion compares real index bytes.
func appliedContent(t *testing.T, r *repo, patch string) string {
	t.Helper()
	applyCached(t, r, patch)

	return r.git("show", ":f.txt")
}

func TestPatchFor_StagesEveryCompleteChangeOfAFullContextStream(t *testing.T) {
	// given a worktree with a change at the top, one mid-file, a deletion, an addition, and an edit at the end
	r := newRepo(t)
	r.write("f.txt", numberedLines(12))
	r.commitAll()
	r.write("f.txt", "L01\nline02\nL04\nline05\nline06\nline07\nline08\nline10\nline11\nline12\nNEW\n")
	lines := worktreePatch(t, r, gitpipe.DiffOpts{Context: 3})
	require.NotEmpty(t, lines)

	// when each complete change is staged on its own, against a clean index
	for _, raw := range []string{"-line01", "-line03", "-line04", "-line09", "+NEW"} {
		patch, err := gitpipe.PatchFor(lines, changeSelection(t, lines, raw))
		require.NoErrorf(t, err, "patch for %q", raw)

		// then git accepts every one of them without --unidiff-zero
		r.git("reset", "-q")
		require.NoErrorf(t, applyPatch(r, patch), "git rejected the sub-patch for %q:\n%s", raw, patch)
	}
	r.git("reset", "-q")
}

func TestPatchFor_AtZeroContextKeepsNoContextLineToAnchorOn(t *testing.T) {
	// given a zero-context stream, where every hunk is changes only
	r := newRepo(t)
	r.write("f.txt", numberedLines(12))
	r.commitAll()
	r.write("f.txt", replaceLines(numberedLines(12), map[int]string{4: "L04"}))
	lines := worktreePatch(t, r, gitpipe.DiffOpts{Context: -1})
	require.NotEmpty(t, lines)

	// when
	patch, err := gitpipe.PatchFor(lines, changeSelection(t, lines, "-line04"))

	// then the sub-patch carries the change with nothing to anchor it, which git refuses mid-file: the caller has to
	// stage from a wider context. The transformer does not invent context lines it never saw.
	require.NoError(t, err)
	assert.NotContains(t, patch, "\n line")
	assert.Error(t, applyPatch(r, patch))
}

// changeSelection picks the whole change that starts at the given deletion or addition text: the deletion and the
// addition git printed for it, which is what a line selection in the diff view hands over.
func changeSelection(t *testing.T, lines []gitpipe.DiffLine, raw string) []gitpipe.DiffLineRef {
	t.Helper()
	ref := lineRef(t, lines, raw)
	if raw[0] == '+' {
		return []gitpipe.DiffLineRef{ref}
	}

	return []gitpipe.DiffLineRef{ref, {File: ref.File, HunkIdx: ref.HunkIdx, LineIdx: ref.LineIdx + 1}}
}
