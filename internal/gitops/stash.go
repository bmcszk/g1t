// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops

import (
	"context"
	"fmt"
	"strings"
)

const stashCmd = "stash"

// StashPush saves the tracked worktree changes as a new stash entry.
func (o *Ops) StashPush(ctx context.Context, message string) (OpRecord, error) {
	if err := o.admit(ctx, OpStashPush, true); err != nil {
		return OpRecord{}, err
	}
	depth, err := o.stashDepth(ctx)
	if err != nil {
		return OpRecord{}, fmt.Errorf("%s: %w", OpStashPush, err)
	}

	return o.apply(ctx, &opPlan{
		kind: OpStashPush,
		args: pushArgs(message),
		undo: true,
		inverse: func(*OpRecord) Inverse {
			return func(ctx context.Context) error {
				return o.popNewestStash(ctx, depth)
			}
		},
	})
}

// StashPop applies the entry and drops it once the worktree took it.
func (o *Ops) StashPop(ctx context.Context, ref string) (OpRecord, error) {
	if err := o.admit(ctx, OpStashPop, false); err != nil {
		return OpRecord{}, err
	}

	return o.apply(ctx, &opPlan{kind: OpStashPop, args: entryArgs("pop", ref)})
}

// StashApply applies the entry and keeps it in the stash list.
func (o *Ops) StashApply(ctx context.Context, ref string) (OpRecord, error) {
	if err := o.admit(ctx, OpStashApply, false); err != nil {
		return OpRecord{}, err
	}

	return o.apply(ctx, &opPlan{kind: OpStashApply, args: entryArgs("apply", ref)})
}

// StashBranch creates name at the stash base and applies the entry there, dropping it once the branch took it.
func (o *Ops) StashBranch(ctx context.Context, name, ref string) (OpRecord, error) {
	if err := o.admit(ctx, OpStashBranch, false); err != nil {
		return OpRecord{}, err
	}
	if strings.TrimSpace(name) == "" {
		return OpRecord{}, fmt.Errorf("%s: %w", OpStashBranch, ErrNoBranch)
	}
	args := []string{stashCmd, branchCmd, name}
	if ref != "" {
		args = append(args, ref)
	}

	return o.apply(ctx, &opPlan{kind: OpStashBranch, args: args})
}

// StashDrop removes the entry for good.
func (o *Ops) StashDrop(ctx context.Context, ref string) (OpRecord, error) {
	if err := o.admit(ctx, OpStashDrop, false); err != nil {
		return OpRecord{}, err
	}
	if !o.ask("Drop stash entry", "Drop "+ref+"?") {
		return OpRecord{}, fmt.Errorf("%s: %w", OpStashDrop, ErrDeclined)
	}

	return o.apply(ctx, &opPlan{kind: OpStashDrop, args: entryArgs("drop", ref)})
}

// popNewestStash undoes a push only while our entry is still the newest one.
func (o *Ops) popNewestStash(ctx context.Context, depth int) error {
	now, err := o.stashDepth(ctx)
	if err != nil {
		return err
	}
	if now != depth+1 {
		return fmt.Errorf("%s: %w", OpStashPush, ErrStashMoved)
	}

	return o.repo.Command(stashCmd, "pop", "-q").Run(ctx)
}

func pushArgs(message string) []string {
	args := []string{stashCmd, pushCmd, "-q"}
	if message != "" {
		args = append(args, messageFlag, message)
	}

	return args
}

// entryArgs targets one stash entry; an empty ref means the newest entry.
func entryArgs(sub, ref string) []string {
	args := []string{stashCmd, sub, "-q"}
	if ref != "" {
		args = append(args, ref)
	}

	return args
}

// stashDepth counts the stash entries, which is how a later push is detected.
func (o *Ops) stashDepth(ctx context.Context) (int, error) {
	out, err := o.repo.Command(stashCmd, "list", "--format=%gd").Output(ctx)
	if err != nil {
		return 0, err
	}

	return len(strings.Fields(string(out))), nil
}
