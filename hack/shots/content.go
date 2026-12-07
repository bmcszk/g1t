package main

// The fixture's file contents. They are plain source of a small git-shaped Go project, so the commits view, the
// worktree sections, and the patch view all show something a reader of the real repository recognizes.

const fixtureReadme = `# ledger

ledger reads a git worktree and prints what changed.

## Commands

    ledger status
    ledger log --limit 20

The worktree is the only input: no server, no index of its own.
`

const fixtureMain = `package main

import (
	"fmt"
	"os"

	"example.com/ledger/internal/git"
)

func main() {
	repo, err := git.Open(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	changes, err := repo.Status()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, change := range changes {
		fmt.Printf("%s %s\n", change.Section, change.Path)
	}
}
`

const fixtureMainDirty = `package main

import (
	"fmt"
	"os"

	"example.com/ledger/internal/git"
)

func main() {
	repo, err := git.Open(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	changes, err := repo.Status()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if len(changes) == 0 {
		fmt.Println("the worktree is clean")
		return
	}
	for _, change := range changes {
		fmt.Printf("%s %s\n", change.Section, change.Path)
	}
}
`

const fixtureRepo = `package git

import (
	"context"
	"fmt"
)

// Repo is one worktree, addressed by its root.
type Repo struct {
	Path string
}

// Open returns the repository rooted at path, without asking git whether the path is one.
func Open(path string) (Repo, error) {
	if path == "" {
		return Repo{}, fmt.Errorf("open: empty path")
	}

	return Repo{Path: path}, nil
}

// Status lists the worktree changes in git's own order.
func (r Repo) Status(ctx context.Context) ([]Change, error) {
	out, err := r.Command(ctx, "status", "--porcelain=v1", "-z")
	if err != nil {
		return nil, fmt.Errorf("status: %w", err)
	}

	return parseStatus(out), nil
}
`

const fixtureRepoDirty = `package git

import (
	"context"
	"fmt"
	"strings"
)

// Repo is one worktree, addressed by its root.
type Repo struct {
	Path string
}

// Open returns the repository rooted at path, without asking git whether the path is one.
func Open(path string) (Repo, error) {
	if path == "" {
		return Repo{}, fmt.Errorf("open: empty path")
	}

	return Repo{Path: strings.TrimSuffix(path, "/")}, nil
}

// Status lists the worktree changes in git's own order.
func (r Repo) Status(ctx context.Context) ([]Change, error) {
	out, err := r.Command(ctx, "status", "--porcelain=v1", "-z")
	if err != nil {
		return nil, fmt.Errorf("status: %w", err)
	}

	return parseStatus(out), nil
}

// Head reads the commit the worktree has checked out.
func (r Repo) Head(ctx context.Context) (string, error) {
	out, err := r.Command(ctx, "rev-parse", "HEAD")
	if err != nil {
		return "", fmt.Errorf("head: %w", err)
	}

	return strings.TrimSpace(string(out)), nil
}
`

const fixtureGraph = `package render

import "strings"

const (
	commitGlyph = "*"
	laneGlyph   = "|"
)

// Node is one commit of the page, newest first.
type Node struct {
	SHA     string
	Parents []string
}

// Graph draws the lanes of one page of commits.
type Graph struct {
	cells map[string]string
}

// NewGraph assigns a lane to every commit of the page.
func NewGraph(nodes []Node) *Graph {
	g := Graph{cells: make(map[string]string, len(nodes))}
	lanes := newLaneSet()
	for _, node := range nodes {
		lane := lanes.laneFor(node.SHA)
		g.cells[node.SHA] = lanes.draw(lane)
		lanes.advance(lane, node.Parents)
	}

	return &g
}

// Cell returns the graph column of one commit.
func (g *Graph) Cell(sha string) string {
	return g.cells[sha]
}
`

const fixtureGraphPainted = `package render

import "strings"

const (
	commitGlyph = "*"
	laneGlyph   = "|"
)

// Node is one commit of the page, newest first.
type Node struct {
	SHA     string
	Parents []string
}

// Graph draws the lanes of one page of commits.
type Graph struct {
	cells map[string]Cell
}

// Cell is one row's graph column: the glyphs and the lane the commit itself sits in.
type Cell struct {
	Glyphs string
	Lane   int
}

// NewGraph assigns a lane to every commit of the page.
func NewGraph(nodes []Node) *Graph {
	g := Graph{cells: make(map[string]Cell, len(nodes))}
	lanes := newLaneSet()
	for _, node := range nodes {
		lane := lanes.laneFor(node.SHA)
		g.cells[node.SHA] = Cell{Glyphs: lanes.draw(lane), Lane: lane}
		lanes.advance(lane, node.Parents)
	}

	return &g
}

// Paint tags each glyph with the palette color of the lane it draws, so a passing lane keeps its own color.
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
`

const fixtureStatus = `package view

import "context"

// Status lists the worktree changes: the staged paths, the unstaged paths, and the untracked ones.
type Status struct {
	repo Repo
	rows []Row
}

// Row is one worktree change.
type Row struct {
	Section string
	Path    string
}

// Load reads the worktree changes of the session's repository.
func (s *Status) Load(ctx context.Context) error {
	changes, err := s.repo.Status(ctx)
	if err != nil {
		return err
	}
	s.rows = rowsOf(changes)

	return nil
}

// rowsOf folds the changes into the three sections the view draws.
func rowsOf(changes []Change) []Row {
	rows := make([]Row, 0, len(changes))
	for _, change := range changes {
		rows = append(rows, Row{Section: change.Section, Path: change.Path})
	}

	return rows
}
`

const fixtureStatusStaged = `package view

import "context"

// Status lists the worktree changes: the staged paths, the unstaged paths, and the untracked ones.
type Status struct {
	repo Repo
	rows []Row
}

// Row is one worktree change.
type Row struct {
	Section string
	Path    string
}

// Load reads the worktree changes of the session's repository.
func (s *Status) Load(ctx context.Context) error {
	changes, err := s.repo.Status(ctx)
	if err != nil {
		return err
	}
	s.rows = rowsOf(changes)

	return nil
}

// Stage stages the path under the cursor.
func (s *Status) Stage(ctx context.Context, path string) error {
	return s.repo.Stage(ctx, path)
}

// Unstage drops the path back out of the index.
func (s *Status) Unstage(ctx context.Context, path string) error {
	return s.repo.Unstage(ctx, path)
}

// rowsOf folds the changes into the three sections the view draws.
func rowsOf(changes []Change) []Row {
	rows := make([]Row, 0, len(changes))
	for _, change := range changes {
		rows = append(rows, Row{Section: change.Section, Path: change.Path})
	}

	return rows
}
`

const fixtureUntracked = `package git

import "context"

// Tag is one tag of the repository.
type Tag struct {
	Name    string
	Subject string
}

// Tags lists the tags, newest first.
func (r Repo) Tags(ctx context.Context) ([]Tag, error) {
	out, err := r.Command(ctx, "for-each-ref", "--sort=-creatordate",
		"--format=%(refname:short)%00%(subject)", "refs/tags")
	if err != nil {
		return nil, err
	}

	return parseTags(out), nil
}
`
