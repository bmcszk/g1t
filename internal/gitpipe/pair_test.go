// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitpipe_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bmcszk/g1t/internal/gitpipe"
)

func TestPairLines_PairsTheHunkShapes(t *testing.T) {
	tests := []struct {
		name  string
		lines []gitpipe.DiffLine
		want  []gitpipe.Pair
	}{
		{
			name:  "pure add keeps the addition on the new side",
			lines: []gitpipe.DiffLine{hunkHeader("@@ -1,0 +1,1 @@"), addLine(1, "added")},
			want: []gitpipe.Pair{
				{Kind: gitpipe.DiffHunkHdr, Old: side(0, "@@ -1,0 +1,1 @@", gitpipe.DiffHunkHdr)},
				{Kind: gitpipe.DiffAdd, New: side(1, "added", gitpipe.DiffAdd)},
			},
		},
		{
			name:  "pure del keeps the deletion on the old side",
			lines: []gitpipe.DiffLine{hunkHeader("@@ -1,1 +1,0 @@"), delLine(1, "dropped"), ctxLine(2, 2, "keep")},
			want: []gitpipe.Pair{
				{Kind: gitpipe.DiffHunkHdr, Old: side(0, "@@ -1,1 +1,0 @@", gitpipe.DiffHunkHdr)},
				{Kind: gitpipe.DiffDel, Old: side(1, "dropped", gitpipe.DiffDel)},
				{Kind: gitpipe.DiffContext, Old: side(2, "keep", gitpipe.DiffContext), New: side(2, "keep", gitpipe.DiffContext)},
			},
		},
		{
			name: "one to one change pairs the deletion with the addition",
			lines: []gitpipe.DiffLine{
				fileHeader(),
				hunkHeader("@@ -1,2 +1,2 @@"),
				ctxLine(1, 1, "line01"),
				{Kind: gitpipe.DiffDel, OldNo: 2, Text: "line02"},
				{Kind: gitpipe.DiffAdd, NewNo: 2, Text: "LINE02", NoNewline: true},
			},
			want: []gitpipe.Pair{
				{Kind: gitpipe.DiffFileHdr, Old: side(0, "diff --git a/a.txt b/a.txt", gitpipe.DiffFileHdr)},
				{Kind: gitpipe.DiffHunkHdr, Old: side(0, "@@ -1,2 +1,2 @@", gitpipe.DiffHunkHdr)},
				{Kind: gitpipe.DiffContext, Old: side(1, "line01", gitpipe.DiffContext), New: side(1, "line01", gitpipe.DiffContext)},
				{
					Kind:      gitpipe.DiffChange,
					Old:       side(2, "line02", gitpipe.DiffDel),
					New:       side(2, "LINE02", gitpipe.DiffAdd),
					NoNewline: true,
				},
			},
		},
		{
			name: "two deletions against one addition pair the first and leave the second",
			lines: []gitpipe.DiffLine{
				hunkHeader("@@ -1,2 +1,1 @@"),
				delLine(1, "old one"),
				delLine(2, "old two"),
				addLine(1, "new one"),
				ctxLine(3, 2, "keep"),
			},
			want: []gitpipe.Pair{
				{Kind: gitpipe.DiffHunkHdr, Old: side(0, "@@ -1,2 +1,1 @@", gitpipe.DiffHunkHdr)},
				{Kind: gitpipe.DiffChange, Old: side(1, "old one", gitpipe.DiffDel), New: side(1, "new one", gitpipe.DiffAdd)},
				{Kind: gitpipe.DiffDel, Old: side(2, "old two", gitpipe.DiffDel)},
				{Kind: gitpipe.DiffContext, Old: side(3, "keep", gitpipe.DiffContext), New: side(2, "keep", gitpipe.DiffContext)},
			},
		},
		{
			name:  "context only hunk shows every line on both sides",
			lines: []gitpipe.DiffLine{hunkHeader("@@ -3,2 +3,2 @@"), ctxLine(3, 3, "line03"), ctxLine(4, 4, "line04")},
			want: []gitpipe.Pair{
				{Kind: gitpipe.DiffHunkHdr, Old: side(0, "@@ -3,2 +3,2 @@", gitpipe.DiffHunkHdr)},
				{Kind: gitpipe.DiffContext, Old: side(3, "line03", gitpipe.DiffContext), New: side(3, "line03", gitpipe.DiffContext)},
				{Kind: gitpipe.DiffContext, Old: side(4, "line04", gitpipe.DiffContext), New: side(4, "line04", gitpipe.DiffContext)},
			},
		},
		{
			name: "a word diff row keeps its tokens and is never split",
			lines: []gitpipe.DiffLine{
				hunkHeader("@@ -2,1 +2,1 @@"),
				{
					Kind:   gitpipe.DiffContext,
					OldNo:  2,
					NewNo:  2,
					Text:   "line02LINE02",
					Tokens: []gitpipe.WordToken{{Kind: gitpipe.DiffDel, Text: "line02"}, {Kind: gitpipe.DiffAdd, Text: "LINE02"}},
				},
			},
			want: []gitpipe.Pair{
				{Kind: gitpipe.DiffHunkHdr, Old: side(0, "@@ -2,1 +2,1 @@", gitpipe.DiffHunkHdr)},
				{
					Kind:   gitpipe.DiffChange,
					Tokens: []gitpipe.WordToken{{Kind: gitpipe.DiffDel, Text: "line02"}, {Kind: gitpipe.DiffAdd, Text: "LINE02"}},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// when
			got := gitpipe.PairLines(tt.lines)

			// then
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPairLines_KeepsEveryDeletionAndAdditionOfALongRun(t *testing.T) {
	// given a rewrite of three lines for two, as git prints it: every deletion, then every addition
	lines := []gitpipe.DiffLine{
		hunkHeader("@@ -1,3 +1,2 @@"),
		delLine(1, "d1"),
		delLine(2, "d2"),
		delLine(3, "d3"),
		addLine(1, "a1"),
		addLine(2, "a2"),
	}

	// when
	pairs := gitpipe.PairLines(lines)

	// then the run collapses into two changes and one trailing deletion, in reading order
	assert.Equal(t, []gitpipe.Pair{
		{Kind: gitpipe.DiffHunkHdr, Old: side(0, "@@ -1,3 +1,2 @@", gitpipe.DiffHunkHdr)},
		{Kind: gitpipe.DiffChange, Old: side(1, "d1", gitpipe.DiffDel), New: side(1, "a1", gitpipe.DiffAdd)},
		{Kind: gitpipe.DiffChange, Old: side(2, "d2", gitpipe.DiffDel), New: side(2, "a2", gitpipe.DiffAdd)},
		{Kind: gitpipe.DiffDel, Old: side(3, "d3", gitpipe.DiffDel)},
	}, pairs)
}

func TestPair_WordLineRestoresTheTokenMarkers(t *testing.T) {
	// given a paired word diff row
	pair := gitpipe.Pair{
		Kind:   gitpipe.DiffChange,
		Tokens: []gitpipe.WordToken{{Kind: gitpipe.DiffDel, Text: "line02"}, {Kind: gitpipe.DiffAdd, Text: "LINE02"}},
	}

	// when
	text := pair.WordLine()

	// then
	assert.Equal(t, "[-line02-]{+LINE02+}", text)
}

func side(no int, text string, kind gitpipe.DiffKind) *gitpipe.Side {
	return &gitpipe.Side{No: no, Text: text, Kind: kind}
}

func fileHeader() gitpipe.DiffLine {
	return gitpipe.DiffLine{Kind: gitpipe.DiffFileHdr, Text: "diff --git a/a.txt b/a.txt"}
}

func hunkHeader(text string) gitpipe.DiffLine {
	return gitpipe.DiffLine{Kind: gitpipe.DiffHunkHdr, OldNo: 1, NewNo: 1, Text: text}
}

func ctxLine(oldNo, newNo int, text string) gitpipe.DiffLine {
	return gitpipe.DiffLine{Kind: gitpipe.DiffContext, OldNo: oldNo, NewNo: newNo, Text: text}
}

func addLine(newNo int, text string) gitpipe.DiffLine {
	return gitpipe.DiffLine{Kind: gitpipe.DiffAdd, NewNo: newNo, Text: text}
}

func delLine(oldNo int, text string) gitpipe.DiffLine {
	return gitpipe.DiffLine{Kind: gitpipe.DiffDel, OldNo: oldNo, Text: text}
}
