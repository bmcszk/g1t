// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package git

import (
	"context"
	"fmt"
	"io/fs"
	"strings"
)

// OpenWorktree resolves the worktree root that holds dir, so a view launched anywhere inside a repository reads the
// whole repo.
func OpenWorktree(ctx context.Context, dir string) (Repo, error) {
	if strings.TrimSpace(dir) == "" {
		return Repo{}, fmt.Errorf("open worktree: empty path")
	}
	repo := Repo{Path: dir}
	out, err := repo.Command("rev-parse", "--show-toplevel").Output(ctx)
	if err != nil {
		return Repo{}, fmt.Errorf("open worktree %s: %w", dir, err)
	}
	root := strings.TrimSpace(string(out))
	if root == "" {
		return Repo{}, fmt.Errorf("open worktree %s: %w", dir, fs.ErrNotExist)
	}

	return Repo{Path: root}, nil
}
