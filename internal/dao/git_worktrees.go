// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/bmcszk/g1t/internal/git"
)

const (
	worktreePathPrefix   = "worktree "
	worktreeHeadPrefix   = "HEAD "
	worktreeBranchPrefix = "branch "
	branchRefPrefix      = "refs/heads/"
)

// WorktreeRow is one worktree of a repository; the worktrees view binds to these fields.
type WorktreeRow struct {
	Path     string
	Head     string
	Branch   string
	Detached bool
	Bare     bool
	Current  bool
}

// GitWorktrees lists the worktrees sharing one repository, which is the only loader that answers for a path that is
// not the session's own worktree.
type GitWorktrees struct {
	NonResource
}

// List returns one row per worktree; git below the supported floor is refused instead of misread.
func (*GitWorktrees) List(ctx context.Context, ns string) ([]any, error) {
	repo, err := worktreeRepo(ns, gitWorktreesGVR)
	if err != nil {
		return nil, err
	}

	rows, err := loadWorktrees(ctx, repo)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", gitWorktreesGVR, err)
	}

	return anyRows(rows), nil
}

func loadWorktrees(ctx context.Context, repo git.Repo) ([]WorktreeRow, error) {
	version, err := gitVersions.Version(ctx, repo)
	if err != nil {
		return nil, err
	}
	if !version.AtLeast(git.MinVersion) {
		return nil, fmt.Errorf("git %s is below the %s floor; worktree list is unavailable", version, git.MinVersion)
	}

	out, err := repo.Command("worktree", "list", "--porcelain").Output(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := ParseWorktreePorcelain(string(out))
	if err != nil {
		return nil, err
	}
	markCurrent(rows, repo.Path)

	return rows, nil
}

// ParseWorktreePorcelain maps `worktree list --porcelain` blocks onto typed rows. Git prints one block per worktree,
// one attribute per line, and a blank line between blocks: `worktree <path>`, then `HEAD <sha>` and either
// `branch refs/heads/<name>` or `detached`, or a lone `bare` for a bare repository.
func ParseWorktreePorcelain(out string) ([]WorktreeRow, error) {
	var (
		rows []WorktreeRow
		row  *WorktreeRow
	)
	flush := func() {
		if row != nil {
			rows = append(rows, *row)
			row = nil
		}
	}
	for _, line := range strings.Split(out, "\n") {
		switch {
		case line == "":
			flush()
		case strings.HasPrefix(line, worktreePathPrefix):
			flush()
			var err error
			if row, err = newWorktreeRow(line); err != nil {
				return nil, err
			}
		case row == nil:
			return nil, fmt.Errorf("parse worktree record %q: no worktree path", line)
		default:
			if err := applyWorktreeAttr(row, line); err != nil {
				return nil, err
			}
		}
	}
	flush()

	return rows, nil
}

// newWorktreeRow opens the block of the worktree whose path starts the given line.
func newWorktreeRow(line string) (*WorktreeRow, error) {
	row := &WorktreeRow{Path: strings.TrimPrefix(line, worktreePathPrefix)}
	if row.Path == "" {
		return nil, fmt.Errorf("parse worktree record %q: empty path", line)
	}

	return row, nil
}

// applyWorktreeAttr reads one attribute line onto the open worktree block and rejects a line git does not print.
func applyWorktreeAttr(row *WorktreeRow, line string) error {
	switch {
	case strings.HasPrefix(line, worktreeHeadPrefix):
		row.Head = strings.TrimPrefix(line, worktreeHeadPrefix)
	case strings.HasPrefix(line, worktreeBranchPrefix):
		row.Branch = strings.TrimPrefix(strings.TrimPrefix(line, worktreeBranchPrefix), branchRefPrefix)
	case line == "detached":
		row.Detached = true
	case line == "bare":
		row.Bare = true
	case strings.HasPrefix(line, "locked"), strings.HasPrefix(line, "prunable"):
		// A locked or stale worktree carries one extra line. v1 shows neither as a column, and dropping the line here
		// keeps a worktree the view cannot act on from failing the whole listing.
	default:
		return fmt.Errorf("parse worktree record for %s: unknown line %q", row.Path, line)
	}

	return nil
}

// markCurrent flags the row git stands in right now, which is the row the worktrees view paints as taken.
func markCurrent(rows []WorktreeRow, path string) {
	here := filepath.Clean(path)
	for i := range rows {
		rows[i].Current = filepath.Clean(rows[i].Path) == here
	}
}
