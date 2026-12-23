// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import "strings"

const graphNodeGlyph = '●'

var graphLineGlyphs = []rune(" │││─╯╮┤─╰╭├─┴┬┼")

const (
	dirUp    uint8 = 1
	dirDown  uint8 = 2
	dirLeft  uint8 = 4
	dirRight uint8 = 8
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

	lanes []int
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
		through := lanes.through(lane)
		parents := lanes.advance(lane, node.Parents)
		g.cells[node.SHA] = drawGraphCell(lane, through, parents)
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
	for i, glyph := range []rune(cell.Glyphs) {
		color := laneColor(cell, i)
		if color < 0 {
			b.WriteRune(glyph)
			continue
		}
		b.WriteString("[" + palette[color%len(palette)] + "]" + string(glyph))
	}

	return b.String()
}

func laneColor(cell GraphCell, col int) int {
	if col >= len(cell.lanes) {
		return -1
	}

	return cell.lanes[col]
}

type graphPath struct {
	dirs  uint8
	color int
}

func drawGraphCell(nodeLane int, through, parents []int) GraphCell {
	width := graphCellWidth(nodeLane, through, parents)
	paths := make([]graphPath, width)
	for i := range paths {
		paths[i].color = -1
	}

	for _, parent := range parents {
		connectParent(paths, nodeLane, parent)
	}
	for _, lane := range through {
		addThroughLane(paths, lane)
	}

	return buildGraphCell(paths, nodeLane)
}

func graphCellWidth(nodeLane int, through, parents []int) int {
	last := nodeLane
	for _, lane := range through {
		last = max(last, lane)
	}
	for _, lane := range parents {
		last = max(last, lane)
	}

	return 2*last + 1
}

func connectParent(paths []graphPath, nodeLane, parentLane int) {
	if parentLane == nodeLane {
		return
	}
	isRight := parentLane > nodeLane
	from, to := nodeLane, parentLane
	if from > to {
		from, to = to, from
	}
	for col := from*2 + 1; col < to*2; col++ {
		addDirection(paths, col, dirLeft|dirRight, parentLane)
	}
	sideways := dirRight
	if isRight {
		sideways = dirLeft
	}
	addDirection(paths, parentLane*2, dirDown|sideways, parentLane)
}

func addThroughLane(paths []graphPath, lane int) {
	col := lane * 2
	if paths[col].dirs == dirLeft|dirRight {
		return
	}
	addDirection(paths, col, dirUp|dirDown, lane)
}

func addDirection(paths []graphPath, col int, dirs uint8, lane int) {
	if col < 0 || col >= len(paths) {
		return
	}
	if paths[col].dirs == 0 {
		paths[col].color = lane
	}
	paths[col].dirs |= dirs
}

func buildGraphCell(paths []graphPath, nodeLane int) GraphCell {
	runes := make([]rune, len(paths))
	colors := make([]int, len(paths))
	for i := range paths {
		runes[i] = ' '
		colors[i] = -1
		if paths[i].dirs != 0 {
			runes[i] = graphLineGlyphs[int(paths[i].dirs)%len(graphLineGlyphs)]
			colors[i] = paths[i].color
		}
	}
	nodeCol := nodeLane * 2
	runes[nodeCol] = graphNodeGlyph
	colors[nodeCol] = nodeLane

	last := len(runes) - 1
	for last > nodeCol && paths[last].dirs == 0 {
		last--
	}

	return GraphCell{Glyphs: string(runes[:last+1]), Lane: nodeLane, lanes: colors[:last+1]}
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

// through returns the open lanes that pass this row without being the commit's own lane.
func (l *laneSet) through(nodeLane int) []int {
	lanes := make([]int, 0, len(l.targets))
	for i, target := range l.targets {
		if i != nodeLane && target != "" {
			lanes = append(lanes, i)
		}
	}

	return lanes
}

// advance closes the row's lane onto its first parent and opens a lane for every merge parent.
func (l *laneSet) advance(lane int, parents []string) []int {
	l.targets[lane] = ""
	lanes := make([]int, len(parents))
	for i, parent := range parents {
		lane := l.reserve(parent)
		l.targets[lane] = parent
		lanes[i] = lane
	}
	l.trim()

	return lanes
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
