// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/bmcszk/g1t/internal/git"
)

const (
	commitFormat = "%H%x00%P%x00%D%x00%an%x00%aI%x00%s"

	defaultCommitLimit = 1000
)

// CommitRow is one commit row; the commits view binds to these fields. SHA is the full row identity and the view
// draws the graph from Parents.
type CommitRow struct {
	SHA     string
	Parents []string
	Refs    []string
	Author  string
	Date    time.Time
	Subject string
}

// GitCommits reads a page of commit rows for one worktree.
type GitCommits struct {
	NonResource

	limit int
}

// NewGitCommits returns a commit reader paging log output at limit rows; a zero limit uses the default page.
func NewGitCommits(f Factory, limit int) *GitCommits {
	a := GitCommits{limit: limit}
	a.Init(f, gitCommitsGVR)

	return &a
}

// List returns the newest commits of the worktree HEAD.
func (a *GitCommits) List(ctx context.Context, ns string) ([]any, error) {
	repo, err := worktreeRepo(ns, gitCommitsGVR)
	if err != nil {
		return nil, err
	}

	rows, err := loadCommits(ctx, repo, a.limit)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", gitCommitsGVR, err)
	}

	return anyRows(rows), nil
}

// ListPath returns the commits that touched one path, newest first; a path history reads this instead of paging the
// whole log.
func (a *GitCommits) ListPath(ctx context.Context, ns, path string) ([]CommitRow, error) {
	repo, err := worktreeRepo(ns, gitCommitsGVR)
	if err != nil {
		return nil, err
	}

	rows, err := loadPathCommits(ctx, repo, path, a.limit)
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", gitCommitsGVR, path, err)
	}

	return rows, nil
}

func loadCommits(ctx context.Context, repo git.Repo, limit int) ([]CommitRow, error) {
	args := []string{"log", "--max-count=" + strconv.Itoa(pageSize(limit)), "--format=" + commitFormat, headRef}

	return runCommitLog(ctx, repo, args)
}

func loadPathCommits(ctx context.Context, repo git.Repo, path string, limit int) ([]CommitRow, error) {
	args := []string{
		"log",
		"--max-count=" + strconv.Itoa(pageSize(limit)),
		"--format=" + commitFormat,
		headRef,
		"--",
		path,
	}

	return runCommitLog(ctx, repo, args)
}

func pageSize(limit int) int {
	if limit <= 0 {
		return defaultCommitLimit
	}

	return limit
}

func runCommitLog(ctx context.Context, repo git.Repo, args []string) ([]CommitRow, error) {
	out, err := repo.Command(args...).Output(ctx)
	if err != nil {
		return nil, err
	}

	records := git.SplitFieldRecords(string(out))
	rows := make([]CommitRow, 0, len(records))
	for _, record := range records {
		row, parseErr := parseCommitRecord(record)
		if parseErr != nil {
			return nil, parseErr
		}
		rows = append(rows, row)
	}

	return rows, nil
}

func parseCommitRecord(fields []string) (CommitRow, error) {
	if len(fields) != 6 {
		return CommitRow{}, fmt.Errorf("parse commit record %q: want 6 fields", fields)
	}
	date, err := time.Parse(time.RFC3339, fields[4])
	if err != nil {
		return CommitRow{}, fmt.Errorf("parse commit date %q: %w", fields[4], err)
	}

	return CommitRow{
		SHA:     fields[0],
		Parents: strings.Fields(fields[1]),
		Refs:    splitRefList(fields[2]),
		Author:  fields[3],
		Date:    date,
		Subject: fields[5],
	}, nil
}

func splitRefList(value string) []string {
	if value == "" {
		return nil
	}

	return strings.Split(value, ", ")
}
