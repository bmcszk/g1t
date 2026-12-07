// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"context"
	"fmt"
	"strings"

	"github.com/bmcszk/g1t/internal/git"
)

// RemoteRow is one remote row with the branches it tracks; the remotes view binds to these fields.
type RemoteRow struct {
	Name     string
	FetchURL string
	PushURL  string
	Branches []string
}

// GitRemotes reads the remotes and their branches of one worktree.
type GitRemotes struct {
	NonResource
}

// List returns one row per remote, branches included.
func (*GitRemotes) List(ctx context.Context, ns string) ([]any, error) {
	repo, err := worktreeRepo(ns, gitRemotesGVR)
	if err != nil {
		return nil, err
	}

	rows, err := loadRemotes(ctx, repo)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", gitRemotesGVR, err)
	}

	return anyRows(rows), nil
}

func loadRemotes(ctx context.Context, repo git.Repo) ([]RemoteRow, error) {
	out, err := repo.Command("remote", "-v").Output(ctx)
	if err != nil {
		return nil, err
	}

	rows, err := parseRemoteVerbose(string(out))
	if err != nil {
		return nil, err
	}
	for i := range rows {
		branches, branchErr := loadRemoteBranches(ctx, repo, rows[i].Name)
		if branchErr != nil {
			return nil, branchErr
		}
		rows[i].Branches = branches
	}

	return rows, nil
}

// parseRemoteVerbose reads `git remote -v`, which prints one "<name>\t<url> (fetch|push)" line per URL.
func parseRemoteVerbose(out string) ([]RemoteRow, error) {
	var rows []RemoteRow
	at := make(map[string]int)
	for _, line := range strings.Split(out, "\n") {
		if line == "" {
			continue
		}
		name, target, found := strings.Cut(line, "\t")
		if !found {
			return nil, fmt.Errorf("parse remote %q: want name and url", line)
		}
		url, kind, found := strings.Cut(target, " (")
		if !found {
			return nil, fmt.Errorf("parse remote %q: want kind marker", line)
		}

		index, known := at[name]
		if !known {
			rows = append(rows, RemoteRow{Name: name})
			index = len(rows) - 1
			at[name] = index
		}
		switch strings.TrimSuffix(kind, ")") {
		case "fetch":
			rows[index].FetchURL = url
		case "push":
			rows[index].PushURL = url
		}
	}

	return rows, nil
}

func loadRemoteBranches(ctx context.Context, repo git.Repo, name string) ([]string, error) {
	format := "--format=%(refname:lstrip=3)%00%(symref)"
	out, err := repo.Command("for-each-ref", format, "refs/remotes/"+name).Output(ctx)
	if err != nil {
		return nil, err
	}

	var branches []string
	for _, record := range git.SplitFieldRecords(string(out)) {
		if len(record) != 2 {
			return nil, fmt.Errorf("parse remote branch record %q: want 2 fields", record)
		}
		if record[1] != "" {
			continue
		}
		branches = append(branches, record[0])
	}

	return branches, nil
}
