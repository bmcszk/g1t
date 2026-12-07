// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/bmcszk/g1t/internal/git"
)

const (
	worktreeCmd    = "worktree"
	worktreeRemove = "remove"
	worktreeAdd    = "add"
	worktreePrune  = "prune"
)

// AddWorktree creates a worktree for branch at path; an empty branch lets git name a new branch after the path.
func (o *Ops) AddWorktree(ctx context.Context, path, branch string) (OpRecord, error) {
	if err := o.admit(ctx, OpWorktreeAdd, false); err != nil {
		return OpRecord{}, err
	}
	if strings.TrimSpace(path) == "" {
		return OpRecord{}, fmt.Errorf("%s: %w", OpWorktreeAdd, ErrNoPaths)
	}
	args := []string{worktreeCmd, worktreeAdd, path}
	if branch != "" {
		args = []string{worktreeCmd, worktreeAdd, "-b", branch, path}
	}

	return o.apply(ctx, &opPlan{
		kind: OpWorktreeAdd,
		args: args,
		undo: true,
		inverse: func(record *OpRecord) Inverse {
			return o.guarded(record, func(ctx context.Context) error {
				current, err := branchShown(ctx, git.Repo{Path: path})
				if err != nil {
					return err
				}
				if err := o.repo.Command(worktreeCmd, worktreeRemove, path).Run(ctx); err != nil {
					return err
				}
				if current == "" {
					return nil
				}

				// git keeps the branch when a worktree goes away, so the inverse takes it too: undo of an add has to
				// leave the branch list as it found it.
				return o.repo.Command(branchCmd, "-D", current).Run(ctx)
			})
		},
	})
}

// RemoveWorktree deletes one worktree of the repository. The worktree the session stands in is refused, and a dirty one
// stays put: v1 never passes --force, so git's own refusal reaches the user in its own words.
func (o *Ops) RemoveWorktree(ctx context.Context, path string) (OpRecord, error) {
	if err := o.admit(ctx, OpWorktreeRemove, false); err != nil {
		return OpRecord{}, err
	}
	if strings.TrimSpace(path) == "" {
		return OpRecord{}, fmt.Errorf("%s: %w", OpWorktreeRemove, ErrNoPaths)
	}
	if err := o.refuseCurrentWorktree(ctx, path); err != nil {
		return OpRecord{}, err
	}
	if !o.ask("Remove worktree", "Remove "+path+"? Uncommitted work in it is gone for good.") {
		return OpRecord{}, fmt.Errorf("%s: %w", OpWorktreeRemove, ErrDeclined)
	}

	return o.apply(ctx, &opPlan{kind: OpWorktreeRemove, args: []string{worktreeCmd, worktreeRemove, path}})
}

// PruneWorktrees drops the administrative records of worktrees whose directories no longer exist. It cannot be undone,
// so the caller has to type the phrase back first.
func (o *Ops) PruneWorktrees(ctx context.Context) (OpRecord, error) {
	if err := o.admit(ctx, OpWorktreePrune, false); err != nil {
		return OpRecord{}, err
	}
	if !o.acknowledge("Prune worktrees", "Drop the records of worktrees whose directories are gone? "+
		"Not undoable. Type prune to confirm.", "prune") {
		return OpRecord{}, fmt.Errorf("%s: %w", OpWorktreePrune, ErrDeclined)
	}

	return o.apply(ctx, &opPlan{kind: OpWorktreePrune, args: []string{worktreeCmd, worktreePrune}})
}

// refuseCurrentWorktree stops a removal of the worktree the session stands in: git refuses its own main worktree, but a
// linked one would be removed from under the running session.
func (o *Ops) refuseCurrentWorktree(ctx context.Context, path string) error {
	here, err := git.OpenWorktree(ctx, o.repo.Path)
	if err != nil {
		return fmt.Errorf("%s: %w", OpWorktreeRemove, err)
	}
	target, err := git.OpenWorktree(ctx, path)
	if err != nil {
		// a path that is no longer a worktree cannot be this one; git reports its own reason for the removal below.
		return nil
	}
	if filepath.Clean(here.Path) == filepath.Clean(target.Path) {
		return fmt.Errorf("%s %s: %w", OpWorktreeRemove, path, ErrRemoveCurrentWorktree)
	}

	return nil
}

// branchShown returns the branch HEAD of repo points at, or "" when that worktree stands detached.
func branchShown(ctx context.Context, repo git.Repo) (string, error) {
	out, err := repo.Command("symbolic-ref", "-q", "--short", "HEAD").Output(ctx)
	if err != nil {
		if isExit(err, 1) {
			return "", nil
		}

		return "", err
	}

	return strings.TrimSpace(string(out)), nil
}
