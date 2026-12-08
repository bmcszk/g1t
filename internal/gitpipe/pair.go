// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitpipe

// Side is one half of a paired patch row: the line number and text the half shows, and the role that text plays, which
// is what colors it.
type Side struct {
	No   int
	Text string
	Kind DiffKind
}

// Pair is one row of a side-by-side patch: a deletion with the addition that replaces it, a lone deletion, a lone
// addition, or a context line shown on both halves. A header row is single-sided and carries its text on the old half. A
// word-diff row carries its Tokens instead of two sides, which the paired layout splits onto its two halves.
type Pair struct {
	Kind      DiffKind
	Old, New  *Side
	Tokens    []WordToken
	NoNewline bool
}

// WordLine returns a word-diff row as git wrote it, with the removed and added markers kept; a row without tokens has no
// such text.
func (p Pair) WordLine() string {
	return rawWordLine(p.Tokens)
}

// PairLines pairs the unified patch stream in one pass: consecutive deletions wait for the additions that replace them,
// and every other row ends the run that could have paired them.
func PairLines(lines []DiffLine) []Pair {
	p := pairer{pairs: make([]Pair, 0, len(lines))}
	for _, line := range lines {
		p.add(line)
	}
	p.flush()

	return p.pairs
}

type pairer struct {
	pairs   []Pair
	pending []DiffLine
}

func (p *pairer) add(line DiffLine) {
	switch {
	case line.Tokens != nil:
		p.flush()
		p.pairs = append(p.pairs, Pair{Kind: DiffChange, Tokens: line.Tokens, NoNewline: line.NoNewline})
	case line.Kind == DiffDel:
		p.pending = append(p.pending, line)
	case line.Kind == DiffAdd:
		p.pairs = append(p.pairs, p.pairAdd(line))
	default:
		p.flush()
		p.pairs = append(p.pairs, singlePair(line))
	}
}

// pairAdd pairs the addition with the oldest waiting deletion, which is the order git prints a rewrite in; without one it
// stands alone on the new half.
func (p *pairer) pairAdd(line DiffLine) Pair {
	if len(p.pending) == 0 {
		return Pair{Kind: DiffAdd, New: newSide(line), NoNewline: line.NoNewline}
	}
	old := p.pending[0]
	p.pending = p.pending[1:]

	return Pair{Kind: DiffChange, Old: newSide(old), New: newSide(line), NoNewline: old.NoNewline || line.NoNewline}
}

// flush emits the deletions still waiting for a partner, in git's own order.
func (p *pairer) flush() {
	for _, line := range p.pending {
		p.pairs = append(p.pairs, Pair{Kind: DiffDel, Old: newSide(line), NoNewline: line.NoNewline})
	}
	p.pending = nil
}

// singlePair lays a row that has no partner: a context line shows on both halves, a header on the old half alone. A
// header carries no line number, because it opens a range instead of holding one line.
func singlePair(line DiffLine) Pair {
	if line.Kind != DiffContext {
		return Pair{Kind: line.Kind, Old: &Side{Text: line.Text, Kind: line.Kind}, NoNewline: line.NoNewline}
	}

	return Pair{
		Kind:      DiffContext,
		Old:       newSide(line),
		New:       &Side{No: line.NewNo, Text: line.Text, Kind: line.Kind},
		NoNewline: line.NoNewline,
	}
}

func newSide(line DiffLine) *Side {
	no := line.OldNo
	if line.Kind == DiffAdd {
		no = line.NewNo
	}

	return &Side{No: no, Text: line.Text, Kind: line.Kind}
}
