// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitpipe

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/bmcszk/g1t/internal/git"
)

const blameCommand = "blame"

// BlameRow is one annotated source line.
type BlameRow struct {
	LineNo int
	SHA    string
	Author string
	Date   time.Time
	Text   string
}

// Blame returns one row per line of path as of rev.
func Blame(ctx context.Context, repo git.Repo, rev, path string) ([]BlameRow, error) {
	args := []string{blameCommand, "--porcelain"}
	if rev != "" {
		args = append(args, rev)
	}
	args = append(args, "--", path)

	parser := blameParser{}
	if err := streamLines(ctx, repo.Command(args...), parser.parse); err != nil {
		return nil, fmt.Errorf("gitpipe: blame %s: %w", path, err)
	}

	return parser.rows, nil
}

// blameParser reads porcelain records; a bare header reuses the metadata block of its group.
type blameParser struct {
	rows   []BlameRow
	sha    string
	author string
	date   time.Time
	lineNo int
}

func (p *blameParser) parse(line string) error {
	if content, ok := strings.CutPrefix(line, "\t"); ok {
		p.rows = append(p.rows, BlameRow{LineNo: p.lineNo, SHA: p.sha, Author: p.author, Date: p.date, Text: content})

		return nil
	}

	fields := strings.Fields(line)
	switch {
	case len(fields) == 0:
		return fmt.Errorf("blame line: empty record")
	case isBlameHeader(fields):
		return p.startGroup(fields)
	}

	return p.parseMeta(line)
}

func (p *blameParser) startGroup(fields []string) error {
	lineNo, err := strconv.Atoi(fields[2])
	if err != nil {
		return fmt.Errorf("blame header %q: %w", strings.Join(fields, " "), err)
	}

	p.sha = fields[0]
	p.lineNo = lineNo

	return nil
}

func (p *blameParser) parseMeta(line string) error {
	key, value, _ := strings.Cut(line, " ")
	switch key {
	case "author":
		p.author = value
	case "author-time":
		seconds, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("blame author-time %q: %w", value, err)
		}
		p.date = time.Unix(int64(seconds), 0).UTC()
	}

	return nil
}

// isBlameHeader tells a group header (`<sha> <orig> <final> [<count>]`) from the metadata lines that follow it.
func isBlameHeader(fields []string) bool {
	if len(fields) < 3 || len(fields) > 4 || !isCommitSHA(fields[0]) {
		return false
	}

	_, origErr := strconv.Atoi(fields[1])
	_, finalErr := strconv.Atoi(fields[2])

	return origErr == nil && finalErr == nil
}

func isCommitSHA(field string) bool {
	if len(field) != 40 {
		return false
	}
	for _, char := range field {
		if !strings.ContainsRune("0123456789abcdef", char) {
			return false
		}
	}

	return true
}
