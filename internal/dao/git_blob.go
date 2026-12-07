// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"bytes"
	"context"
	"fmt"
	"strings"

	"github.com/bmcszk/g1t/internal/git"
)

// BinaryBlobText leads the single row a binary blob renders: git holds no lines to annotate.
const BinaryBlobText = "binary file"

// BlobRow is one line of a blob; a binary blob yields one row with no line number.
type BlobRow struct {
	LineNo int
	Text   string
}

// GitBlob reads one file at one revision.
type GitBlob struct {
	NonResource

	rev  string
	path string
}

// NewGitBlob returns a blob reader for one revision and path; an empty revision reads HEAD.
func NewGitBlob(rev, path string) *GitBlob {
	b := GitBlob{rev: orHead(rev), path: path}
	b.Init(nil, gitBlobGVR)

	return &b
}

// List returns one row per line of the blob, or one row when the blob is binary.
func (a *GitBlob) List(ctx context.Context, ns string) ([]any, error) {
	repo, err := worktreeRepo(ns, gitBlobGVR)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(a.path) == "" {
		return nil, fmt.Errorf("%s: a blob needs a path", gitBlobGVR)
	}

	rows, err := loadBlob(ctx, repo, a.rev, a.path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", gitBlobGVR, err)
	}

	return anyRows(rows), nil
}

func loadBlob(ctx context.Context, repo git.Repo, rev, path string) ([]BlobRow, error) {
	out, err := repo.Command("show", orHead(rev)+":"+path).Output(ctx)
	if err != nil {
		return nil, err
	}
	if bytes.IndexByte(out, 0) >= 0 {
		return binaryBlobRows(len(out)), nil
	}

	return blobLines(string(out)), nil
}

func binaryBlobRows(size int) []BlobRow {
	return []BlobRow{{Text: fmt.Sprintf("%s, %d bytes", BinaryBlobText, size)}}
}

// blobLines numbers the lines of a text blob; a trailing newline closes the last line instead of adding one.
func blobLines(text string) []BlobRow {
	text = strings.TrimSuffix(text, "\n")
	if text == "" {
		return nil
	}

	lines := strings.Split(text, "\n")
	rows := make([]BlobRow, 0, len(lines))
	for i, line := range lines {
		rows = append(rows, BlobRow{LineNo: i + 1, Text: strings.TrimSuffix(line, "\r")})
	}

	return rows
}
