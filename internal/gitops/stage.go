// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops

import (
	"context"
	"fmt"
	"strings"

	"github.com/bmcszk/g1t/internal/git"
)

// Stage adds the paths to the index.
func (o *Ops) Stage(ctx context.Context, paths ...string) (OpRecord, error) {
	named, err := o.preparePaths(ctx, OpStage, false, paths)
	if err != nil {
		return OpRecord{}, err
	}

	return o.apply(ctx, &opPlan{
		kind: OpStage,
		args: append([]string{addCommand, endOfOptions}, named...),
		undo: true,
		inverse: func(*OpRecord) Inverse {
			return func(ctx context.Context) error {
				return o.restoreIndex(ctx, named)
			}
		},
	})
}

// Unstage returns the paths to their pre-stage index state, keeping the worktree edits.
func (o *Ops) Unstage(ctx context.Context, paths ...string) (OpRecord, error) {
	named, err := o.preparePaths(ctx, OpUnstage, false, paths)
	if err != nil {
		return OpRecord{}, err
	}
	args, err := o.unstageArgs(ctx, named)
	if err != nil {
		return OpRecord{}, fmt.Errorf("%s: %w", OpUnstage, err)
	}

	return o.apply(ctx, &opPlan{
		kind: OpUnstage,
		args: args,
		undo: true,
		inverse: func(*OpRecord) Inverse {
			return func(ctx context.Context) error {
				return o.repo.Command(append([]string{addCommand, endOfOptions}, named...)...).Run(ctx)
			}
		},
	})
}

// DiscardUnstaged restores the tracked paths to their HEAD content, dropping worktree edits.
func (o *Ops) DiscardUnstaged(ctx context.Context, paths ...string) (OpRecord, error) {
	named, err := o.preparePaths(ctx, OpDiscardUnstaged, true, paths)
	if err != nil {
		return OpRecord{}, err
	}
	if !o.ask("Discard changes", "Discard worktree changes to "+strings.Join(named, ", ")+"?") {
		return OpRecord{}, fmt.Errorf("%s: %w", OpDiscardUnstaged, ErrDeclined)
	}
	if err := o.requireRestore(ctx); err != nil {
		return OpRecord{}, fmt.Errorf("%s: %w", OpDiscardUnstaged, err)
	}

	return o.apply(ctx, &opPlan{kind: OpDiscardUnstaged, args: append([]string{"restore", endOfOptions}, named...)})
}

// DiscardUntracked deletes the untracked paths; the caller has to type the path list back to approve it.
func (o *Ops) DiscardUntracked(ctx context.Context, paths ...string) (OpRecord, error) {
	named, err := o.preparePaths(ctx, OpDiscardUntracked, true, paths)
	if err != nil {
		return OpRecord{}, err
	}
	phrases := strings.Join(named, " ")
	if !o.acknowledge("Delete untracked files", "Delete "+phrases+"? Type the names to confirm.", phrases) {
		return OpRecord{}, fmt.Errorf("%s: %w", OpDiscardUntracked, ErrDeclined)
	}

	return o.apply(ctx, &opPlan{kind: OpDiscardUntracked, args: append([]string{"clean", "-f", endOfOptions}, named...)})
}

func (o *Ops) restoreIndex(ctx context.Context, paths []string) error {
	args, err := o.unstageArgs(ctx, paths)
	if err != nil {
		return err
	}

	return o.repo.Command(args...).Run(ctx)
}

// unstageArgs picks the command that clears the index; an unborn HEAD has no restore target, so the entry is removed.
func (o *Ops) unstageArgs(ctx context.Context, paths []string) ([]string, error) {
	head, err := o.revParse(ctx, "HEAD")
	if err != nil {
		return nil, err
	}
	if head == "" {
		return append([]string{"rm", "-r", cachedFlag, "--force", endOfOptions}, paths...), nil
	}
	if err := o.requireRestore(ctx); err != nil {
		return nil, err
	}

	return append([]string{"restore", "--staged", endOfOptions}, paths...), nil
}

// requireRestore refuses the restore subcommand below the release that introduced it.
func (o *Ops) requireRestore(ctx context.Context) error {
	version, err := o.versions.Version(ctx, o.repo)
	if err != nil {
		return err
	}
	if !version.Has(git.FeatureSwitchRestore) {
		return fmt.Errorf("git %s has no restore subcommand, 2.23 is required: %w", version, ErrGitTooOld)
	}

	return nil
}
