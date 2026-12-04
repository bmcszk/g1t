// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"context"
	"fmt"

	"github.com/bmcszk/g1t/internal/git"
)

// StatusSection groups a status row: staged, unstaged, or untracked.
type StatusSection string

const (
	StatusSectionStaged    StatusSection = "staged"
	StatusSectionUnstaged  StatusSection = "unstaged"
	StatusSectionUntracked StatusSection = "untracked"
)

// StatusRow is one changed path; a path with both index and worktree changes yields one row per section.
type StatusRow struct {
	Path     string
	OrigPath string
	Section  StatusSection
	Code     string
}

// DirtyCount counts the changed paths behind the rows, counting a path once when it sits in more than one section.
// The header of the status, commits, and branches views reads it from here, so a worktree reports one number.
func DirtyCount(rows []StatusRow) int {
	paths := make(map[string]struct{}, len(rows))
	for _, row := range rows {
		paths[row.Path] = struct{}{}
	}

	return len(paths)
}

// GitStatus reads the staged, unstaged, and untracked rows of one worktree.
type GitStatus struct {
	NonResource
}

// List returns staged rows, then unstaged rows, then untracked rows.
func (*GitStatus) List(ctx context.Context, ns string) ([]any, error) {
	repo, err := worktreeRepo(ns, gitStatusGVR)
	if err != nil {
		return nil, err
	}

	rows, err := loadStatus(ctx, repo)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", gitStatusGVR, err)
	}

	return anyRows(rows), nil
}

func loadStatus(ctx context.Context, repo git.Repo) ([]StatusRow, error) {
	out, err := repo.Command("status").PorcelainV2().Output(ctx)
	if err != nil {
		return nil, err
	}

	status, err := git.ParseStatus(string(out))
	if err != nil {
		return nil, err
	}

	return statusRowsOf(&status)
}

func statusRowsOf(status *git.Status) ([]StatusRow, error) {
	staged, unstaged, err := splitChanges(status.Changes)
	if err != nil {
		return nil, err
	}

	rows := make([]StatusRow, 0, len(staged)+len(unstaged)+len(status.Untracked))
	rows = append(rows, staged...)
	rows = append(rows, unstaged...)
	for _, path := range status.Untracked {
		rows = append(rows, StatusRow{Path: path, Section: StatusSectionUntracked, Code: "?"})
	}

	return rows, nil
}

func splitChanges(changes []git.Change) (staged, unstaged []StatusRow, err error) {
	for i := range changes {
		change := &changes[i]
		if len(change.XY) != 2 {
			return nil, nil, fmt.Errorf("parse status change %q: want two XY columns", change.XY)
		}
		if code := change.XY[0]; code != '.' {
			staged = append(staged, statusRowOf(change, StatusSectionStaged, code))
		}
		if code := change.XY[1]; code != '.' {
			unstaged = append(unstaged, statusRowOf(change, StatusSectionUnstaged, code))
		}
	}

	return staged, unstaged, nil
}

func statusRowOf(change *git.Change, section StatusSection, code byte) StatusRow {
	return StatusRow{
		Path:     change.Path,
		OrigPath: change.OrigPath,
		Section:  section,
		Code:     string(code),
	}
}
