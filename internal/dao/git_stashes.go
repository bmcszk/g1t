// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"context"
	"fmt"
	"time"

	"github.com/bmcszk/g1t/internal/git"
)

const stashFormat = "%H%x00%gd%x00%aI%x00%gs"

// StashRow is one stash entry; the stashes view binds to these fields.
type StashRow struct {
	Ref     string
	OID     string
	Date    time.Time
	Message string
}

// GitStashes reads the stash entries of one worktree.
type GitStashes struct {
	NonResource
}

// List returns one row per stash entry; git below the supported floor is refused instead of misread.
func (*GitStashes) List(ctx context.Context, ns string) ([]any, error) {
	repo, err := worktreeRepo(ns, gitStashesGVR)
	if err != nil {
		return nil, err
	}

	rows, err := loadStashes(ctx, repo)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", gitStashesGVR, err)
	}

	return anyRows(rows), nil
}

func loadStashes(ctx context.Context, repo git.Repo) ([]StashRow, error) {
	version, err := gitVersions.Version(ctx, repo)
	if err != nil {
		return nil, err
	}
	if !version.AtLeast(git.MinVersion) {
		return nil, fmt.Errorf("git %s is below the %s floor; stash list is unavailable", version, git.MinVersion)
	}

	out, err := repo.Command("stash", "list", "--format="+stashFormat).Output(ctx)
	if err != nil {
		return nil, err
	}

	records := git.SplitFieldRecords(string(out))
	rows := make([]StashRow, 0, len(records))
	for _, record := range records {
		row, parseErr := parseStashRecord(record)
		if parseErr != nil {
			return nil, parseErr
		}
		rows = append(rows, row)
	}

	return rows, nil
}

func parseStashRecord(fields []string) (StashRow, error) {
	if len(fields) != 4 {
		return StashRow{}, fmt.Errorf("parse stash record %q: want 4 fields", fields)
	}
	date, err := time.Parse(time.RFC3339, fields[2])
	if err != nil {
		return StashRow{}, fmt.Errorf("parse stash date %q: %w", fields[2], err)
	}

	return StashRow{Ref: fields[1], OID: fields[0], Date: date, Message: fields[3]}, nil
}
