// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitpipe

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/bmcszk/g1t/internal/git"
)

const (
	numStatFlag    = "--numstat"
	noPatchFlag    = "--no-patch"
	showFieldCount = 8
	showFormat     = "%H%x00%P%x00%an%x00%ae%x00%aI%x00%cn%x00%ce%x00%cI%x00%B"
)

// ShowHeader is one commit metadata row.
type ShowHeader struct {
	Key   string
	Value string
}

// DiffStatRow is one changed path in a commit's diffstat.
type DiffStatRow struct {
	Path       string
	Changes    int
	Insertions int
	Deletions  int
	Binary     bool
}

// StatSummary is the diffstat footer.
type StatSummary struct {
	Files      int
	Insertions int
	Deletions  int
}

// Show is everything a commit view draws about one commit.
type Show struct {
	Header  []ShowHeader
	Message []string
	Stat    []DiffStatRow
	Summary StatSummary
}

// ShowCommit returns the metadata, message, and diffstat rows of one commit.
func ShowCommit(ctx context.Context, repo git.Repo, rev string) (Show, error) {
	show, err := readShowHeader(ctx, repo, rev)
	if err != nil {
		return Show{}, err
	}

	stat, err := readNumStat(ctx, repo, rev)
	if err != nil {
		return Show{}, err
	}
	show.Stat = stat
	show.Summary = summarizeStat(stat)

	return show, nil
}

func readShowHeader(ctx context.Context, repo git.Repo, rev string) (Show, error) {
	args := []string{showCommand, noColorFlag, noPatchFlag, emptyFormat + showFormat, rev}
	parser := showParser{}
	if err := streamLines(ctx, repo.Command(args...), parser.parse); err != nil {
		return Show{}, fmt.Errorf("gitpipe: show %s: %w", rev, err)
	}
	if len(parser.fields) < showFieldCount {
		return Show{}, fmt.Errorf("gitpipe: show %s: commit header carries %d fields, want %d", rev, len(parser.fields), showFieldCount)
	}

	return parser.show(), nil
}

// readNumStat streams `<insertions>\t<deletions>\t<path>` rows; a binary path reports `-` for both counts.
func readNumStat(ctx context.Context, repo git.Repo, rev string) ([]DiffStatRow, error) {
	args := []string{showCommand, noColorFlag, numStatFlag, emptyFormat, rev}

	var rows []DiffStatRow
	collect := func(line string) error {
		if line == "" {
			return nil
		}
		row, err := parseNumStat(line)
		if err != nil {
			return err
		}
		rows = append(rows, row)

		return nil
	}
	if err := streamLines(ctx, repo.Command(args...), collect); err != nil {
		return nil, fmt.Errorf("gitpipe: show %s: %w", rev, err)
	}

	return rows, nil
}

func parseNumStat(line string) (DiffStatRow, error) {
	fields := strings.SplitN(line, "\t", 3)
	if len(fields) != 3 {
		return DiffStatRow{}, fmt.Errorf("numstat line %q: want 3 tab-separated fields", line)
	}

	row := DiffStatRow{Path: fields[2]}
	if fields[0] == "-" || fields[1] == "-" {
		row.Binary = true

		return row, nil
	}

	insertions, err := strconv.Atoi(fields[0])
	if err != nil {
		return DiffStatRow{}, fmt.Errorf("numstat line %q: insertions: %w", line, err)
	}
	deletions, err := strconv.Atoi(fields[1])
	if err != nil {
		return DiffStatRow{}, fmt.Errorf("numstat line %q: deletions: %w", line, err)
	}
	row.Insertions = insertions
	row.Deletions = deletions
	row.Changes = insertions + deletions

	return row, nil
}

func summarizeStat(rows []DiffStatRow) StatSummary {
	total := StatSummary{Files: len(rows)}
	for _, row := range rows {
		total.Insertions += row.Insertions
		total.Deletions += row.Deletions
	}

	return total
}

// showParser splits the NUL-delimited commit header and keeps the message lines that follow it.
type showParser struct {
	fields   []string
	pending  string
	body     []string
	bodyRead bool
}

func (p *showParser) parse(line string) error {
	if p.bodyRead {
		p.body = append(p.body, line)

		return nil
	}

	p.pending += line + "\n"
	for len(p.fields) < showFieldCount {
		field, rest, found := strings.Cut(p.pending, "\x00")
		if !found {
			return nil
		}
		p.fields = append(p.fields, field)
		p.pending = rest
	}
	p.bodyRead = true
	p.appendBody(p.pending)
	p.pending = ""

	return nil
}

func (p *showParser) appendBody(text string) {
	if text == "" {
		return
	}
	p.body = append(p.body, strings.Split(strings.TrimSuffix(text, "\n"), "\n")...)
}

func (p *showParser) show() Show {
	return Show{
		Header:  headerRows(p.fields),
		Message: trimBlankTail(p.body),
	}
}

func headerRows(fields []string) []ShowHeader {
	header := []ShowHeader{
		{Key: "commit", Value: fields[0]},
		{Key: "Author", Value: person(fields[2], fields[3])},
		{Key: "AuthorDate", Value: fields[4]},
		{Key: "Commit", Value: person(fields[5], fields[6])},
		{Key: "CommitDate", Value: fields[7]},
	}
	if parents := strings.Fields(fields[1]); len(parents) > 1 {
		header = append(header, ShowHeader{Key: "Merge", Value: strings.Join(parents, " ")})
	}

	return header
}

func person(name, email string) string {
	return name + " <" + email + ">"
}

func trimBlankTail(lines []string) []string {
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}

	return lines
}
