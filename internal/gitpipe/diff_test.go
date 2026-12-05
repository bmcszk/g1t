// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitpipe_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/git"
	"github.com/bmcszk/g1t/internal/gitpipe"
)

func TestDiffFile_ParsesEveryLineKindAndNumber(t *testing.T) {
	// given
	f := newFixture(t)

	// when
	lines, err := gitpipe.DiffFile(context.Background(), f.repo, f.second, "a.txt", gitpipe.DiffOpts{})

	// then
	require.NoError(t, err)
	want := []gitpipe.DiffLine{
		{Kind: gitpipe.DiffFileHdr, Text: "diff --git a/a.txt b/a.txt"},
		{Kind: gitpipe.DiffFileHdr, Text: "index c6aa3e4..18f24f7 100644"},
		{Kind: gitpipe.DiffFileHdr, Text: "--- a/a.txt"},
		{Kind: gitpipe.DiffFileHdr, Text: "+++ b/a.txt"},
		{Kind: gitpipe.DiffHunkHdr, OldNo: 1, NewNo: 1, Text: "@@ -1,5 +1,5 @@"},
		{Kind: gitpipe.DiffContext, OldNo: 1, NewNo: 1, Text: "line01"},
		{Kind: gitpipe.DiffDel, OldNo: 2, Text: "line02"},
		{Kind: gitpipe.DiffAdd, NewNo: 2, Text: "LINE02"},
		{Kind: gitpipe.DiffContext, OldNo: 3, NewNo: 3, Text: "line03"},
		{Kind: gitpipe.DiffContext, OldNo: 4, NewNo: 4, Text: "line04"},
		{Kind: gitpipe.DiffContext, OldNo: 5, NewNo: 5, Text: "line05"},
		{Kind: gitpipe.DiffHunkHdr, OldNo: 12, NewNo: 12, Text: "@@ -12,7 +12,7 @@ line11"},
		{Kind: gitpipe.DiffContext, OldNo: 12, NewNo: 12, Text: "line12"},
		{Kind: gitpipe.DiffContext, OldNo: 13, NewNo: 13, Text: "line13"},
		{Kind: gitpipe.DiffContext, OldNo: 14, NewNo: 14, Text: "line14"},
		{Kind: gitpipe.DiffDel, OldNo: 15, Text: "line15"},
		{Kind: gitpipe.DiffAdd, NewNo: 15, Text: "LINE15"},
		{Kind: gitpipe.DiffContext, OldNo: 16, NewNo: 16, Text: "line16"},
		{Kind: gitpipe.DiffContext, OldNo: 17, NewNo: 17, Text: "line17"},
		{Kind: gitpipe.DiffContext, OldNo: 18, NewNo: 18, Text: "line18"},
	}
	assert.Equal(t, want, lines)
}

func TestDiffFile_MarksLinesWithoutTrailingNewline(t *testing.T) {
	// given
	f := newFixture(t)

	// when
	lines, err := gitpipe.DiffFile(context.Background(), f.repo, f.second, "b.txt", gitpipe.DiffOpts{})

	// then
	require.NoError(t, err)
	want := []gitpipe.DiffLine{
		{Kind: gitpipe.DiffFileHdr, Text: "diff --git a/b.txt b/b.txt"},
		{Kind: gitpipe.DiffFileHdr, Text: "index 9ed40b4..530cc72 100644"},
		{Kind: gitpipe.DiffFileHdr, Text: "--- a/b.txt"},
		{Kind: gitpipe.DiffFileHdr, Text: "+++ b/b.txt"},
		{Kind: gitpipe.DiffHunkHdr, OldNo: 1, NewNo: 1, Text: "@@ -1,2 +1,2 @@"},
		{Kind: gitpipe.DiffContext, OldNo: 1, NewNo: 1, Text: "one"},
		{Kind: gitpipe.DiffDel, OldNo: 2, Text: "two", NoNewline: true},
		{Kind: gitpipe.DiffAdd, NewNo: 2, Text: "TWO", NoNewline: true},
	}
	assert.Equal(t, want, lines)
}

func TestDiffFile_SelectsOnlyTheRequestedPath(t *testing.T) {
	// given
	f := newFixture(t)

	// when
	lines, err := gitpipe.DiffFile(context.Background(), f.repo, f.second, "d.txt", gitpipe.DiffOpts{})

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{
		"diff --git a/d.txt b/d.txt",
		"index f384549..6addb9b 100644",
		"--- a/d.txt",
		"+++ b/d.txt",
	}, fileHeaders(lines))
	assert.Equal(t, []string{" one", "-two", "+TWO", " three", " four"}, bodyRows(lines))
}

func TestDiffStaged_ReadsStagedChangesOnly(t *testing.T) {
	// given
	f := newFixture(t)

	// when
	lines, err := gitpipe.DiffStaged(context.Background(), f.repo, gitpipe.DiffOpts{})

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"-s-one", "+s-two"}, bodyRows(lines))
}

func TestDiffWorktree_ReadsUnstagedChangesOnly(t *testing.T) {
	// given
	f := newFixture(t)

	// when
	lines, err := gitpipe.DiffWorktree(context.Background(), f.repo, gitpipe.DiffOpts{})

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"-w-one", "+w-two"}, bodyRows(lines))
}

func TestDiffOptions_DefaultContextKeepsGitContext(t *testing.T) {
	// given
	f := newFixture(t)

	// when
	lines, err := gitpipe.DiffFile(context.Background(), f.repo, f.second, "a.txt", gitpipe.DiffOpts{})

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"@@ -1,5 +1,5 @@", "@@ -12,7 +12,7 @@ line11"}, hunkHeaders(lines))
}

func TestDiffOptions_ContextNarrowsTheHunks(t *testing.T) {
	// given
	f := newFixture(t)

	// when
	lines, err := gitpipe.DiffFile(context.Background(), f.repo, f.second, "a.txt", gitpipe.DiffOpts{Context: 1})

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"@@ -1,3 +1,3 @@", "@@ -14,3 +14,3 @@ line13"}, hunkHeaders(lines))
	assert.Equal(t, []string{" line01", "-line02", "+LINE02", " line03", " line14", "-line15", "+LINE15", " line16"}, bodyRows(lines))
}

func TestDiffOptions_NegativeContextDropsEveryContextLine(t *testing.T) {
	// given
	f := newFixture(t)

	// when
	lines, err := gitpipe.DiffFile(context.Background(), f.repo, f.second, "a.txt", gitpipe.DiffOpts{Context: -1})

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"@@ -2 +2 @@ line01", "@@ -15 +15 @@ line14"}, hunkHeaders(lines))
	assert.Equal(t, []string{"-line02", "+LINE02", "-line15", "+LINE15"}, bodyRows(lines))
}

func TestDiffOptions_WordDiffEmitsTokens(t *testing.T) {
	// given
	f := newFixture(t)

	// when
	lines, err := gitpipe.DiffFile(context.Background(), f.repo, f.second, "a.txt", gitpipe.DiffOpts{WordDiff: true})

	// then
	require.NoError(t, err)
	want := []gitpipe.DiffLine{
		{Kind: gitpipe.DiffFileHdr, Text: "diff --git a/a.txt b/a.txt"},
		{Kind: gitpipe.DiffFileHdr, Text: "index c6aa3e4..18f24f7 100644"},
		{Kind: gitpipe.DiffFileHdr, Text: "--- a/a.txt"},
		{Kind: gitpipe.DiffFileHdr, Text: "+++ b/a.txt"},
		{Kind: gitpipe.DiffHunkHdr, OldNo: 1, NewNo: 1, Text: "@@ -1,5 +1,5 @@"},
		{Kind: gitpipe.DiffContext, OldNo: 1, NewNo: 1, Text: "line01", Tokens: []gitpipe.WordToken{{Kind: gitpipe.DiffContext, Text: "line01"}}},
		{
			Kind:   gitpipe.DiffContext,
			OldNo:  2,
			NewNo:  2,
			Text:   "line02LINE02",
			Tokens: []gitpipe.WordToken{{Kind: gitpipe.DiffDel, Text: "line02"}, {Kind: gitpipe.DiffAdd, Text: "LINE02"}},
		},
		{Kind: gitpipe.DiffContext, OldNo: 3, NewNo: 3, Text: "line03", Tokens: []gitpipe.WordToken{{Kind: gitpipe.DiffContext, Text: "line03"}}},
		{Kind: gitpipe.DiffContext, OldNo: 4, NewNo: 4, Text: "line04", Tokens: []gitpipe.WordToken{{Kind: gitpipe.DiffContext, Text: "line04"}}},
		{Kind: gitpipe.DiffContext, OldNo: 5, NewNo: 5, Text: "line05", Tokens: []gitpipe.WordToken{{Kind: gitpipe.DiffContext, Text: "line05"}}},
		{Kind: gitpipe.DiffHunkHdr, OldNo: 12, NewNo: 12, Text: "@@ -12,7 +12,7 @@ line11"},
		{Kind: gitpipe.DiffContext, OldNo: 12, NewNo: 12, Text: "line12", Tokens: []gitpipe.WordToken{{Kind: gitpipe.DiffContext, Text: "line12"}}},
		{Kind: gitpipe.DiffContext, OldNo: 13, NewNo: 13, Text: "line13", Tokens: []gitpipe.WordToken{{Kind: gitpipe.DiffContext, Text: "line13"}}},
		{Kind: gitpipe.DiffContext, OldNo: 14, NewNo: 14, Text: "line14", Tokens: []gitpipe.WordToken{{Kind: gitpipe.DiffContext, Text: "line14"}}},
		{
			Kind:   gitpipe.DiffContext,
			OldNo:  15,
			NewNo:  15,
			Text:   "line15LINE15",
			Tokens: []gitpipe.WordToken{{Kind: gitpipe.DiffDel, Text: "line15"}, {Kind: gitpipe.DiffAdd, Text: "LINE15"}},
		},
		{Kind: gitpipe.DiffContext, OldNo: 16, NewNo: 16, Text: "line16", Tokens: []gitpipe.WordToken{{Kind: gitpipe.DiffContext, Text: "line16"}}},
		{Kind: gitpipe.DiffContext, OldNo: 17, NewNo: 17, Text: "line17", Tokens: []gitpipe.WordToken{{Kind: gitpipe.DiffContext, Text: "line17"}}},
		{Kind: gitpipe.DiffContext, OldNo: 18, NewNo: 18, Text: "line18", Tokens: []gitpipe.WordToken{{Kind: gitpipe.DiffContext, Text: "line18"}}},
	}
	assert.Equal(t, want, lines)
}

func TestDiffOptions_IgnoreWSChangesParsedOutput(t *testing.T) {
	// given
	f := newFixture(t)

	// when
	plain, plainErr := gitpipe.DiffCommit(context.Background(), f.repo, f.whitespace, gitpipe.DiffOpts{})
	ignored, ignoredErr := gitpipe.DiffCommit(context.Background(), f.repo, f.whitespace, gitpipe.DiffOpts{IgnoreWS: true})

	// then
	require.NoError(t, plainErr)
	require.NoError(t, ignoredErr)
	assert.Equal(t, []string{" line01", " LINE02", " line03", "-line04", "+line04  ", " line05", " line06", " line07"}, bodyRows(plain))
	assert.Empty(t, ignored)
}

func TestDiffRoundTrip_ReassemblesCommitBytes(t *testing.T) {
	// given
	f := newFixture(t)
	reference := f.output("show", "--no-color", "--format=", f.second)

	// when
	lines, err := gitpipe.DiffCommit(context.Background(), f.repo, f.second, gitpipe.DiffOpts{})

	// then
	require.NoError(t, err)
	assert.Equal(t, reference, reassembled(lines))
}

func TestDiffRoundTrip_ReassemblesRootCommitBytes(t *testing.T) {
	// given
	f := newFixture(t)
	reference := f.output("show", "--no-color", "--format=", f.base)

	// when
	lines, err := gitpipe.DiffCommit(context.Background(), f.repo, f.base, gitpipe.DiffOpts{})

	// then
	require.NoError(t, err)
	assert.Equal(t, reference, reassembled(lines))
}

func TestDiffRoundTrip_ReassemblesStagedBytes(t *testing.T) {
	// given
	f := newFixture(t)
	reference := f.output("diff", "--no-color", "--cached")

	// when
	lines, err := gitpipe.DiffStaged(context.Background(), f.repo, gitpipe.DiffOpts{})

	// then
	require.NoError(t, err)
	assert.Equal(t, reference, reassembled(lines))
}

func TestDiffCommit_ReportsGitFailure(t *testing.T) {
	// given
	f := newFixture(t)

	// when
	_, err := gitpipe.DiffCommit(context.Background(), f.repo, "no-such-rev", gitpipe.DiffOpts{})

	// then
	require.Error(t, err)
	var exitErr *git.ExitError
	require.ErrorAs(t, err, &exitErr)
	assert.Contains(t, err.Error(), "no-such-rev")
}

func reassembled(lines []gitpipe.DiffLine) string {
	var out strings.Builder
	for _, line := range lines {
		out.WriteString(line.Emit())
	}

	return out.String()
}

func TestDiffLine_RawRestoresWordDiffLine(t *testing.T) {
	// given
	line := gitpipe.DiffLine{
		Kind:   gitpipe.DiffContext,
		Text:   "line02LINE02",
		Tokens: []gitpipe.WordToken{{Kind: gitpipe.DiffDel, Text: "line02"}, {Kind: gitpipe.DiffAdd, Text: "LINE02"}},
	}

	// when
	raw := line.Raw()

	// then
	assert.Equal(t, "[-line02-]{+LINE02+}", raw)
}

func TestDiffRoundTrip_ReassemblesCRLFPatchBytes(t *testing.T) {
	// given a worktree whose file uses CRLF endings, which git carries through the patch as content
	r := newRepo(t)
	r.write("f.txt", "a\r\nb\r\nc\r\n")
	r.commitAll()
	r.write("f.txt", "a\r\nB\r\nc\r\n")
	reference := r.git("diff", "--no-color")

	// when
	lines, err := gitpipe.DiffWorktree(context.Background(), git.Repo{Path: r.dir}, gitpipe.DiffOpts{})
	require.NoError(t, err)

	// then the carriage returns survive the round trip
	assert.Equal(t, reference, reassembled(lines))
}
