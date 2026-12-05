// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops

import (
	"context"
	"fmt"
	"strings"
)

// MergeMode names the flag one merge runs with.
type MergeMode string

const (
	MergeDefault MergeMode = ""
	MergeSquash  MergeMode = "squash"
	MergeNoFF    MergeMode = "no-ff"
	MergeFFOnly  MergeMode = "ff-only"
)

// Merge brings ref into the checked-out branch. A merge that stops on a conflict is reported as the open merge state,
// and the in-progress menu commits or aborts it.
func (o *Ops) Merge(ctx context.Context, ref string, mode MergeMode) (OpState, error) {
	if strings.TrimSpace(ref) == "" {
		return OpState{}, fmt.Errorf("%s: %w", StateMerge, ErrNoBranch)
	}
	if err := o.writable(OpMerge); err != nil {
		return OpState{}, err
	}
	if err := o.requireNoOperation(ctx, StateMerge); err != nil {
		return OpState{}, err
	}
	if err := o.requireCleanWorktree(ctx, OpMerge); err != nil {
		return OpState{}, err
	}
	runErr := o.run(ctx, o.repo.Command(mergeArgs(ref, mode)...))
	state, stopped, err := o.InProgress(ctx)
	if err != nil {
		return OpState{}, err
	}
	if stopped {
		return state, nil
	}
	if runErr != nil {
		return OpState{}, fmt.Errorf("%s: %w", StateMerge, runErr)
	}

	return OpState{}, nil
}

// mergeArgs is the one invocation a mode runs; --no-edit keeps git's generated merge message without an editor.
func mergeArgs(ref string, mode MergeMode) []string {
	args := []string{string(StateMerge), noEditFlag}
	if mode != MergeDefault {
		args = append(args, "--"+string(mode))
	}

	return append(args, ref)
}
