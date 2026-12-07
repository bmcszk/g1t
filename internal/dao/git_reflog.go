// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"context"
	"fmt"
	"time"

	"github.com/bmcszk/g1t/internal/git"
)

const reflogFormat = "%H%x00%gd%x00%aI%x00%gs"

// ReflogRow is one HEAD reflog entry; the reflog view binds to these fields.
type ReflogRow struct {
	Ref     string
	OID     string
	Date    time.Time
	Subject string
}

// GitReflog reads the HEAD reflog of one worktree.
type GitReflog struct {
	NonResource
}

// List returns one row per HEAD reflog entry, newest first.
func (*GitReflog) List(ctx context.Context, ns string) ([]any, error) {
	repo, err := worktreeRepo(ns, gitReflogGVR)
	if err != nil {
		return nil, err
	}

	rows, err := loadReflog(ctx, repo)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", gitReflogGVR, err)
	}

	return anyRows(rows), nil
}

func loadReflog(ctx context.Context, repo git.Repo) ([]ReflogRow, error) {
	out, err := repo.Command("reflog", "--format="+reflogFormat, headRef).Output(ctx)
	if err != nil {
		return nil, err
	}

	records := git.SplitFieldRecords(string(out))
	rows := make([]ReflogRow, 0, len(records))
	for _, record := range records {
		row, parseErr := parseReflogRecord(record)
		if parseErr != nil {
			return nil, parseErr
		}
		rows = append(rows, row)
	}

	return rows, nil
}

func parseReflogRecord(fields []string) (ReflogRow, error) {
	if len(fields) != 4 {
		return ReflogRow{}, fmt.Errorf("parse reflog record %q: want 4 fields", fields)
	}
	date, err := time.Parse(time.RFC3339, fields[2])
	if err != nil {
		return ReflogRow{}, fmt.Errorf("parse reflog date %q: %w", fields[2], err)
	}

	return ReflogRow{Ref: fields[1], OID: fields[0], Date: date, Subject: fields[3]}, nil
}
