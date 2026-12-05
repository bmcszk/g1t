// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import "strings"

const (
	graphCommitGlyph = "*"
	graphLaneGlyph   = "|"
)

// CommitNode is the graph input of one commit: its identity and its parent identities in order.
type CommitNode struct {
	SHA     string
	Parents []string
}

// GraphCell is one row's graph column: the lane glyphs and the lane the commit itself sits in.
type GraphCell struct {
	Glyphs string
	Lane   int
}

// Graph draws commit lanes from parent identities; lane assignment is kept here alone so a colorer can key on Lane.
type Graph struct {
	cells map[string]GraphCell
}

// NewGraph assigns lanes to commits given newest first, the order `git log` prints them in.
func NewGraph(nodes []CommitNode) *Graph {
	g := Graph{cells: make(map[string]GraphCell, len(nodes))}
	lanes := &laneSet{}

	for _, node := range nodes {
		lane := lanes.laneFor(node.SHA)
		lanes.advance(lane, node.Parents)
		g.cells[node.SHA] = GraphCell{Glyphs: lanes.draw(lane), Lane: lane}
	}

	return &g
}

// Cell returns the graph column of a commit; a commit outside the graph draws nothing.
func (g *Graph) Cell(sha string) GraphCell {
	return g.cells[sha]
}

// Paint tags each glyph of the commit's graph column with the palette color of the lane it draws, so passing
// lanes keep their own color on a merge row. An empty palette leaves the glyphs untagged.
func (g *Graph) Paint(sha string, palette []string) string {
	cell, ok := g.cells[sha]
	if !ok || len(palette) == 0 {
		return cell.Glyphs
	}

	var b strings.Builder
	for i, glyph := range cell.Glyphs {
		b.WriteString("[" + palette[i%len(palette)] + "]" + string(glyph))
	}

	return b.String()
}

// laneSet tracks which commit each open lane is drawn towards; an empty target is a free lane.
type laneSet struct {
	targets []string
}

// laneFor returns the lane reserved for sha, else the first free lane.
func (l *laneSet) laneFor(sha string) int {
	for i, target := range l.targets {
		if target == sha {
			return i
		}
	}
	for i, target := range l.targets {
		if target == "" {
			return i
		}
	}
	l.targets = append(l.targets, "")

	return len(l.targets) - 1
}

// advance closes the row's lane onto its first parent and opens a lane for every merge parent.
func (l *laneSet) advance(lane int, parents []string) {
	l.targets[lane] = ""
	for _, parent := range parents {
		l.targets[l.reserve(parent)] = parent
	}
	l.trim()
}

func (l *laneSet) reserve(parent string) int {
	for i, target := range l.targets {
		if target == parent {
			return i
		}
	}
	for i, target := range l.targets {
		if target == "" {
			return i
		}
	}
	l.targets = append(l.targets, "")

	return len(l.targets) - 1
}

func (l *laneSet) trim() {
	for len(l.targets) > 0 && l.targets[len(l.targets)-1] == "" {
		l.targets = l.targets[:len(l.targets)-1]
	}
}

// draw renders the lanes of one row: the commit glyph at lane and a passing glyph for every open lane.
func (l *laneSet) draw(lane int) string {
	var b strings.Builder
	for i := range max(lane+1, len(l.targets)) {
		if i == lane {
			b.WriteString(graphCommitGlyph)
			continue
		}
		b.WriteString(graphLaneGlyph)
	}

	return b.String()
}
