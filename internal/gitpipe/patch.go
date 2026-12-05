// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitpipe

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

const patchMinimumContext = 3

var (
	ErrNoSelection = errors.New("no patch line selected")
	ErrStaleLine   = errors.New("the selected line is no longer in the diff")
	ErrWordDiff    = errors.New("a word diff has no patch body to stage")
)

// DiffLineRef names one line of a patch stream: the file it belongs to, its hunk, and its index among that hunk's
// lines, which is the row identity the diff view shows.
type DiffLineRef struct {
	File    string
	HunkIdx int
	LineIdx int
}

// PatchFor returns the smallest patch whose body carries the selected lines: an unselected deletion turns back into the
// context both sides share, an unselected addition disappears, and selections too far apart become one hunk each. The
// result is a patch git applies to the index with plain `git apply --cached`, no --unidiff-zero needed.
func PatchFor(lines []DiffLine, selection []DiffLineRef) (string, error) {
	if len(selection) == 0 {
		return "", ErrNoSelection
	}
	if slices.ContainsFunc(lines, func(l DiffLine) bool { return l.Tokens != nil }) {
		return "", ErrWordDiff
	}
	blocks := patchBlocks(lines)
	if len(blocks) == 0 {
		return "", fmt.Errorf("patch stream: %w", ErrStaleLine)
	}
	picked, err := pickBlocks(blocks, selection)
	if err != nil {
		return "", err
	}

	var patch strings.Builder
	for _, block := range picked {
		hunks := block.patchHunks(selection)
		if len(hunks) > 0 {
			patch.WriteString(strings.Join(block.header, "\n") + "\n" + strings.Join(hunks, ""))
		}
	}

	return patch.String(), nil
}

// patchBlock is one file's slice of a patch stream: the header lines git printed and the hunk bodies it holds.
type patchBlock struct {
	header []string
	hunks  [][]DiffLine
}

// path reads the post-image path a block names, from the `--- a/x` row git prints, falling back to the `diff --git`
// row because a binary block has no `---` row at all.
func (b patchBlock) path() string {
	for _, line := range b.header {
		rest, ok := strings.CutPrefix(line, "--- a/")
		if !ok {
			continue
		}
		path, _, _ := strings.Cut(rest, "\t")

		return path
	}
	for _, line := range b.header {
		rest, ok := strings.CutPrefix(line, "diff --git ")
		if !ok {
			continue
		}
		if _, after, found := strings.Cut(rest, " b/"); found {
			return after
		}
	}

	return ""
}

// patchHunks renders each hunk with its header rewritten to the lines that survived the selection.
func (b patchBlock) patchHunks(selection []DiffLineRef) []string {
	hunks := make([]string, 0, len(b.hunks))
	for i, hunk := range b.hunks {
		hunks = append(hunks, renderHunks(subPatchBody(hunk, picksIn(selection, b.path(), i)))...)
	}

	return hunks
}

func picksIn(selection []DiffLineRef, file string, hunk int) map[int]struct{} {
	picks := make(map[int]struct{}, len(selection))
	for _, ref := range selection {
		if ref.File == file && ref.HunkIdx == hunk {
			picks[ref.LineIdx] = struct{}{}
		}
	}

	return picks
}

// patchBlocks slices the stream into one block per file, keeping the leading header rows apart from the bodies.
func patchBlocks(lines []DiffLine) []patchBlock {
	var (
		blocks []patchBlock
		block  *patchBlock
	)
	for _, line := range lines {
		switch {
		case strings.HasPrefix(line.Text, fileHdrText):
			blocks = append(blocks, patchBlock{header: []string{line.Text}})
			block = &blocks[len(blocks)-1]
			continue
		case line.Kind == DiffFileHdr:
			if block != nil && len(block.hunks) == 0 {
				block.header = append(block.header, line.Text)
			}
			continue
		}
		if block == nil {
			continue
		}
		if line.Kind == DiffHunkHdr {
			block.hunks = append(block.hunks, []DiffLine{line})
			continue
		}
		if len(block.hunks) == 0 {
			block.header = append(block.header, line.Text)
			continue
		}
		last := &block.hunks[len(block.hunks)-1]
		*last = append(*last, line)
	}

	return blocks
}

// pickBlocks keeps the blocks a selection names, in stream order, and refuses a reference the stream cannot satisfy.
func pickBlocks(blocks []patchBlock, selection []DiffLineRef) ([]patchBlock, error) {
	picked := make([]patchBlock, 0, len(blocks))
	for _, ref := range selection {
		block, err := blockFor(blocks, ref)
		if err != nil {
			return nil, err
		}
		if !slices.ContainsFunc(picked, func(b patchBlock) bool { return b.path() == block.path() }) {
			picked = append(picked, block)
		}
	}

	return picked, nil
}

func blockFor(blocks []patchBlock, ref DiffLineRef) (patchBlock, error) {
	for _, block := range blocks {
		if block.path() != ref.File {
			continue
		}
		if ref.HunkIdx < 0 || ref.HunkIdx >= len(block.hunks) {
			return patchBlock{}, fmt.Errorf("%s hunk %d: %w", ref.File, ref.HunkIdx, ErrStaleLine)
		}
		if body := block.hunks[ref.HunkIdx][1:]; ref.LineIdx < 0 || ref.LineIdx >= len(body) {
			return patchBlock{}, fmt.Errorf("%s hunk %d line %d: %w", ref.File, ref.HunkIdx, ref.LineIdx, ErrStaleLine)
		}

		return block, nil
	}

	return patchBlock{}, fmt.Errorf("%s: %w", ref.File, ErrStaleLine)
}

// hunkLine is one body line of a hunk with the coordinate it starts at and whether the caller picked it.
type hunkLine struct {
	line     DiffLine
	preAt    int
	postAt   int
	selected bool
}

// changeGroup is the run of deletions and the run of additions that git printed for one cluster of changes; the two
// runs pair up by position, which is how a delete and the line that replaces it stay together.
type changeGroup struct {
	dels []groupLine
	adds []groupLine
}

// groupLine is one changed line of a group with its index in the hunk body.
type groupLine struct {
	line  DiffLine
	index int
}

// subPatchBody reduces one hunk to the lines the sub-patch carries: a picked change stays, an unpicked deletion turns
// back into the context both files share, and an unpicked addition is dropped because the index does not have it yet.
func subPatchBody(hunk []DiffLine, picks map[int]struct{}) []hunkLine {
	body := hunk[1:]
	kept := make([]hunkLine, 0, len(body))
	pre, post := hunk[0].OldNo, hunk[0].NewNo
	for _, group := range changeGroups(body) {
		lines, nextPre, nextPost := reduceGroup(group, picks, pre, post)
		kept = append(kept, lines...)
		pre, post = nextPre, nextPost
	}

	return kept
}

// changeGroups splits a hunk body into context lines and change groups, keeping the stream order.
func changeGroups(body []DiffLine) []changeGroup {
	groups := make([]changeGroup, 0, len(body))
	for i := 0; i < len(body); i++ {
		line := body[i]
		if line.Kind == DiffContext {
			groups = append(groups, changeGroup{dels: []groupLine{{line: line, index: i}}})
			continue
		}
		var group changeGroup
		for ; i < len(body) && body[i].Kind == DiffDel; i++ {
			group.dels = append(group.dels, groupLine{line: body[i], index: i})
		}
		for ; i < len(body) && body[i].Kind == DiffAdd; i++ {
			group.adds = append(group.adds, groupLine{line: body[i], index: i})
		}
		i--
		groups = append(groups, group)
	}

	return groups
}

// reduceGroup emits one group line by line, pairing each deletion with the addition at its position so a staged subset
// keeps the order of the file instead of moving every addition to the end of the group.
func reduceGroup(group changeGroup, picks map[int]struct{}, pre, post int) (emitted []hunkLine, nextPre, nextPost int) {
	if len(group.adds) == 0 && len(group.dels) == 1 && group.dels[0].line.Kind == DiffContext {
		line := group.dels[0].line

		return []hunkLine{{line: line, preAt: pre, postAt: post}}, pre + 1, post + 1
	}
	emitted = make([]hunkLine, 0, len(group.dels)+len(group.adds))
	for i := range max(len(group.dels), len(group.adds)) {
		lines, atPre, atPost := reducePair(group, i, picks, pre, post)
		emitted = append(emitted, lines...)
		pre, post = atPre, atPost
	}

	return emitted, pre, post
}

// reducePair emits one deletion with the addition at the same position: picked parts stay, an unpicked deletion becomes
// the context both files share, and an unpicked addition disappears.
func reducePair(group changeGroup, at int, picks map[int]struct{}, pre, post int) (emitted []hunkLine, nextPre, nextPost int) {
	emitted = make([]hunkLine, 0, 2)
	if at < len(group.dels) {
		del := group.dels[at]
		if picked(picks, del.index) {
			emitted = append(emitted, hunkLine{line: del.line, preAt: pre, postAt: post, selected: true})
			pre++
		} else {
			emitted = append(emitted, hunkLine{line: asContext(del.line, post), preAt: pre, postAt: post})
			pre++
			post++
		}
	}
	if at < len(group.adds) {
		add := group.adds[at]
		if picked(picks, add.index) {
			emitted = append(emitted, hunkLine{line: add.line, preAt: pre, postAt: post, selected: true})
			post++
		}
	}

	return emitted, pre, post
}

func picked(picks map[int]struct{}, index int) bool {
	_, ok := picks[index]

	return ok
}

// asContext makes a deletion read as the unchanged line both sides share.
func asContext(line DiffLine, number int) DiffLine {
	return DiffLine{Kind: DiffContext, OldNo: line.OldNo, NewNo: number, Text: line.Text, NoNewline: line.NoNewline, CRLF: line.CRLF}
}

// renderHunks cuts the kept body into hunks: each selected line reaches patchMinimumContext context lines around it, and
// stretches further apart than that start a hunk of their own.
func renderHunks(kept []hunkLine) []string {
	windows := contextWindows(kept)
	hunks := make([]string, 0, len(windows))
	for _, window := range windows {
		hunks = append(hunks, renderHunk(kept[window[0]:window[1]+1]))
	}

	return hunks
}

// contextWindows merges the patchMinimumContext neighborhoods of the selected lines into line ranges, ordered.
func contextWindows(kept []hunkLine) [][2]int {
	var windows [][2]int
	for i, line := range kept {
		if !line.selected {
			continue
		}
		window := [2]int{max(i-patchMinimumContext, 0), min(i+patchMinimumContext, len(kept)-1)}
		if n := len(windows); n > 0 && window[0] <= windows[n-1][1]+1 {
			windows[n-1][1] = window[1]
			continue
		}
		windows = append(windows, window)
	}

	return windows
}

func renderHunk(kept []hunkLine) string {
	var body strings.Builder
	pre, post := 0, 0
	for _, line := range kept {
		body.WriteString(line.line.Emit())
		if line.line.Kind != DiffAdd {
			pre++
		}
		if line.line.Kind != DiffDel {
			post++
		}
	}

	header := "@@ -" + rangeText(kept[0].preAt, pre) + " +" + rangeText(kept[0].postAt, post) + " @@"

	return header + "\n" + body.String()
}

// rangeText renders one side of a hunk header the way git does: a lone line drops its count, and an empty side keeps an
// explicit zero because the start alone would read as one line.
func rangeText(start, count int) string {
	if count == 1 {
		return strconv.Itoa(start)
	}

	return strconv.Itoa(start) + "," + strconv.Itoa(count)
}
