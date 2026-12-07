// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"context"
	"fmt"

	"github.com/bmcszk/g1t/internal/git"
)

const tagFormat = "%(refname)%00%(refname:short)%00%(objectname)%00%(objecttype)%00%(subject)"

// TagRow is one tag row; the tags view binds to these fields.
type TagRow struct {
	Ref       string
	Name      string
	OID       string
	Annotated bool
	Subject   string
}

// GitTags reads the tags of one worktree.
type GitTags struct {
	NonResource
}

// List returns one row per tag, annotated and lightweight alike.
func (*GitTags) List(ctx context.Context, ns string) ([]any, error) {
	repo, err := worktreeRepo(ns, gitTagsGVR)
	if err != nil {
		return nil, err
	}

	rows, err := loadTags(ctx, repo)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", gitTagsGVR, err)
	}

	return anyRows(rows), nil
}

func loadTags(ctx context.Context, repo git.Repo) ([]TagRow, error) {
	out, err := repo.Command("for-each-ref", "--format="+tagFormat, "refs/tags").Output(ctx)
	if err != nil {
		return nil, err
	}

	records := git.SplitFieldRecords(string(out))
	rows := make([]TagRow, 0, len(records))
	for _, record := range records {
		row, parseErr := parseTagRecord(record)
		if parseErr != nil {
			return nil, parseErr
		}
		rows = append(rows, row)
	}

	return rows, nil
}

func parseTagRecord(fields []string) (TagRow, error) {
	if len(fields) != 5 {
		return TagRow{}, fmt.Errorf("parse tag record %q: want 5 fields", fields)
	}

	return TagRow{
		Ref:       fields[0],
		Name:      fields[1],
		OID:       fields[2],
		Annotated: fields[3] == "tag",
		Subject:   fields[4],
	}, nil
}
