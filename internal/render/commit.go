// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/bmcszk/g1t/internal/config"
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

	shortSHA           = 7
	commitDateFormat   = "2006-01-02 15:04"
	dateFormatAbsolute = "absolute"
	refsSeparator      = ", "
)

var defaultCommitHeader = model1.Header{
	model1.HeaderColumn{Name: colGraph},
	model1.HeaderColumn{Name: colCommit},
	model1.HeaderColumn{Name: colSubject},
	model1.HeaderColumn{Name: colAuthor},
	model1.HeaderColumn{Name: colDate, Attrs: model1.Attrs{Time: true}},
}

var allCommitHeader = model1.Header{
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

	graph        *Graph
	refs         map[string][]string
	lanes        []string
	absoluteDate bool
	subjectWidth int
	ellipsis     string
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

// SetViewSetting applies the view's columns and date presentation.
func (c *Commit) SetViewSetting(vs *config.ViewSetting) {
	c.Base.SetViewSetting(vs)
	c.absoluteDate = vs != nil && vs.DateFormat == dateFormatAbsolute
}

// Lane returns the lane the commit sits in, which a colorer keys on to paint the graph column.
func (c *Commit) Lane(sha string) int {
	return c.graph.Cell(sha).Lane
}

// SetLanePalette colors the graph column per lane; each glyph takes its own lane's color.
func (c *Commit) SetLanePalette(lanes []string) {
	c.lanes = lanes
}

// SetSubjectWidth plans the subject cell against the viewport: the subject portion clips with marker while the
// inline ref labels remain at the end of the cell.
func (c *Commit) SetSubjectWidth(width int, marker string) {
	c.subjectWidth = width
	c.ellipsis = marker
}

// LabelWidth reports the cells the inline ref labels of a row occupy, which the planner reserves before the subject.
func (c *Commit) LabelWidth(refs []string) int {
	return VisibleWidth(c.inlineRefs(refs))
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
	full := model1.Fields{
		c.graph.Paint(res.SHA, c.lanes),
		shortenSHA(res.SHA),
		c.subjectCell(&res),
		strings.Join(res.Refs, refsSeparator),
		res.Author,
		c.dateCell(res.Date),
	}
	r.Fields = c.fieldsFor(allCommitHeader, defaultCommitHeader, full)

	return nil
}

func (c *Commit) dateCell(date time.Time) string {
	if c.absoluteDate {
		return date.Format(commitDateFormat)
	}

	return relativeDate(date, time.Now())
}

func (c *Commit) subjectCell(res *CommitRes) string {
	subject := tview.Escape(res.Subject)
	labels := c.inlineRefs(res.Refs)
	if c.subjectWidth <= 0 {
		return joinInline(subject, labels)
	}

	return c.clipSubject(subject, labels)
}

func joinInline(subject, labels string) string {
	switch {
	case labels == "":
		return subject
	case subject == "":
		return labels
	default:
		return subject + " " + labels
	}
}

func (c *Commit) clipSubject(subject, labels string) string {
	if labels == "" {
		return TruncateMarked(subject, c.subjectWidth, c.marker())
	}
	if room := c.subjectWidth - VisibleWidth(labels) - 1; room > 0 {
		return TruncateMarked(subject, room, c.marker()) + " " + labels
	}

	return TruncateMarked(labels, c.subjectWidth, c.marker())
}

func (c *Commit) marker() string {
	if c.ellipsis != "" {
		return c.ellipsis
	}

	return string(tview.SemigraphicsHorizontalEllipsis)
}

type refKind int

const (
	refLocal refKind = iota
	refRemote
	refTag
)

type inlineRef struct {
	text string
	kind refKind
	head bool
}

func (c *Commit) inlineRefs(refs []string) string {
	ordered := orderInlineRefs(refs)
	labels := make([]string, 0, len(ordered))
	for _, ref := range ordered {
		labels = append(labels, c.coloredLabel(ref))
	}

	return strings.Join(labels, " ")
}

func orderInlineRefs(refs []string) []inlineRef {
	local := make([]inlineRef, 0, len(refs))
	remote := make([]inlineRef, 0, len(refs))
	tag := make([]inlineRef, 0, len(refs))
	for _, ref := range refs {
		switch {
		case strings.HasPrefix(ref, "HEAD -> "):
			local = append(local, inlineRef{text: strings.TrimPrefix(ref, "HEAD -> "), kind: refLocal, head: true})
		case ref == "HEAD":
			local = append(local, inlineRef{text: detachedHeadRef, kind: refLocal, head: true})
		case strings.HasPrefix(ref, "tag: "):
			tag = append(tag, inlineRef{text: ref, kind: refTag})
		case strings.Contains(ref, "/"):
			remote = append(remote, inlineRef{text: ref, kind: refRemote})
		default:
			local = append(local, inlineRef{text: ref, kind: refLocal})
		}
	}

	return append(append(local, remote...), tag...)
}

const detachedHeadRef = "HEAD"

func (c *Commit) coloredLabel(ref inlineRef) string {
	text := tview.Escape("[" + ref.text + "]")
	if color := refLabelColor(ref.kind, c.lanes); color != "" {
		attr := ""
		if ref.head {
			attr = "::b"
		}

		return "[" + color + attr + "]" + text + "[-]"
	}

	return text
}

func refLabelColor(kind refKind, palette []string) string {
	if len(palette) == 0 {
		return ""
	}

	return palette[int(kind)%len(palette)]
}

func relativeDate(t, now time.Time) string {
	if t.IsZero() {
		return UnknownValue
	}
	d := now.Sub(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return pluralAgo(int(d/time.Minute), "minute", "minutes")
	case d < 24*time.Hour:
		return pluralAgo(int(d/time.Hour), "hour", "hours")
	case d < 30*24*time.Hour:
		return pluralAgo(int(d/(24*time.Hour)), "day", "days")
	case d < 365*24*time.Hour:
		return pluralAgo(int(d/(30*24*time.Hour)), "month", "months")
	default:
		return pluralAgo(int(d/(365*24*time.Hour)), "year", "years")
	}
}

func pluralAgo(n int, one, many string) string {
	if n == 1 {
		return "1 " + one + " ago"
	}

	return strconv.Itoa(n) + " " + many + " ago"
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
