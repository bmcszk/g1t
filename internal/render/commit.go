// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"

	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/resource"
)

const (
	colGraph   = "GRAPH"
	colCommit  = "COMMIT"
	colSubject = "SUBJECT"
	colRefs    = "REFS"
	colAuthor  = "AUTHOR"
	colDate    = "DATE"

	shortSHA         = 7
	commitDateFormat = "2006-01-02 15:04"
	refsSeparator    = ", "
)

var defaultCommitHeader = model1.Header{
	model1.HeaderColumn{Name: colGraph},
	model1.HeaderColumn{Name: colCommit},
	model1.HeaderColumn{Name: colSubject},
	model1.HeaderColumn{Name: colRefs},
	model1.HeaderColumn{Name: colAuthor},
	model1.HeaderColumn{Name: colDate, Attrs: model1.Attrs{Time: true}},
}

// Commit renders a page of commits; the row identity stays the full SHA so a ref move cannot alias a row.
type Commit struct {
	Base

	graph *Graph
	refs  map[string][]string
	lanes []string
}

// NewCommit returns a renderer over one page of commits, newest first.
func NewCommit(page []CommitRes) *Commit {
	nodes := make([]CommitNode, 0, len(page))
	refs := make(map[string][]string, len(page))
	for _, res := range page {
		nodes = append(nodes, CommitNode{SHA: res.SHA, Parents: res.Parents})
		refs[res.SHA] = res.Refs
	}

	return &Commit{graph: NewGraph(nodes), refs: refs}
}

// Lane returns the lane the commit sits in, which a colorer keys on to paint the graph column.
func (c *Commit) Lane(sha string) int {
	return c.graph.Cell(sha).Lane
}

// SetLanePalette colors the graph column per lane; each glyph takes its own lane's color.
func (c *Commit) SetLanePalette(lanes []string) {
	c.lanes = lanes
}

// Header returns a header row, with the view's custom columns in front of the log columns.
func (c *Commit) Header(_ string) model1.Header {
	return c.doHeader(defaultCommitHeader)
}

// Render renders one commit to screen.
func (c *Commit) Render(o resource.Object, _ string, r *model1.Row) error {
	res, ok := o.(CommitRes)
	if !ok {
		return fmt.Errorf("expected CommitRes, but got %T", o)
	}
	r.ID = res.SHA
	r.Age = res.Date
	r.Fields = append(r.Fields,
		c.graph.Paint(res.SHA, c.lanes),
		shortenSHA(res.SHA),
		res.Subject,
		strings.Join(res.Refs, refsSeparator),
		res.Author,
		res.Date.Format(commitDateFormat),
	)
	c.applyCustomColumns(defaultCommitHeader, r)

	return nil
}

func shortenSHA(sha string) string {
	if len(sha) <= shortSHA {
		return sha
	}

	return sha[:shortSHA]
}

// ColorerFunc colors a commit row by what points at it: HEAD first, then tags, then branches.
func (c *Commit) ColorerFunc() model1.ColorerFunc {
	return func(_ string, _ model1.Header, re *model1.RowEvent) tcell.Color {
		if re == nil {
			return model1.StdColor
		}

		return commitColor(c.refs[re.Row.ID])
	}
}

// commitColor ranks refs so the strongest pointer at a commit wins the row color.
func commitColor(refs []string) tcell.Color {
	switch {
	case hasRefPrefix(refs, "HEAD"):
		return tcell.ColorYellow
	case hasRefPrefix(refs, "tag:"):
		return tcell.ColorOrange
	case len(refs) > 0:
		return tcell.ColorGreen
	default:
		return model1.StdColor
	}
}

func hasRefPrefix(refs []string, prefix string) bool {
	for _, ref := range refs {
		if ref == prefix || strings.HasPrefix(ref, prefix+" ") {
			return true
		}
	}

	return false
}

// CommitRes is one commit page entry as a renderer payload.
type CommitRes struct {
	SHA     string
	Parents []string
	Refs    []string
	Author  string
	Date    time.Time
	Subject string
}
