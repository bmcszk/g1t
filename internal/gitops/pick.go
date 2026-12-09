// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// CherryPick replays the chosen commits onto HEAD, oldest first. A pick that conflicts stops the sequence and is
// reported as the open cherry-pick state, which the in-progress menu finishes.
func (o *Ops) CherryPick(ctx context.Context, revs []string) (OpState, error) {
	return o.replayCommits(ctx, StateCherryPick, revs)
}

// Revert applies the reverse patch of the chosen commits, newest first, which is the order that keeps adjacent edits
// from conflicting with each other.
func (o *Ops) Revert(ctx context.Context, revs []string) (OpState, error) {
	return o.replayCommits(ctx, StateRevert, revs)
}

// replayCommits hands git one sequenced invocation, so git itself walks the commits and stops on each conflict alone.
func (o *Ops) replayCommits(ctx context.Context, kind StateKind, revs []string) (OpState, error) {
	if len(revs) == 0 {
		return OpState{}, fmt.Errorf("%s: %w", kind, ErrNoRevision)
	}
	if err := o.writable(stateOps[kind]); err != nil {
		return OpState{}, err
	}
	if err := o.requireNoOperation(ctx, kind); err != nil {
		return OpState{}, err
	}
	if err := o.requireCleanWorktree(ctx, stateOps[kind]); err != nil {
		return OpState{}, err
	}
	ordered, err := o.replayOrder(ctx, kind, revs)
	if err != nil {
		return OpState{}, err
	}
	runErr := o.run(ctx, o.repo.Command(replayArgs(kind, ordered)...))
	state, stopped, err := o.InProgress(ctx)
	if err != nil {
		return OpState{}, err
	}
	if stopped {
		return state, nil
	}
	if runErr != nil {
		return OpState{}, fmt.Errorf("%s: %w", kind, runErr)
	}

	return OpState{}, nil
}

// replayOrder sorts a selection by ancestry: a cherry-pick replays it oldest first, a revert newest first.
func (o *Ops) replayOrder(ctx context.Context, kind StateKind, revs []string) ([]string, error) {
	ordered, err := o.ancestryOrder(ctx, revs)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", kind, err)
	}
	if kind == StateRevert {
		slices.Reverse(ordered)
	}

	return ordered, nil
}

// ancestryOrder sorts the selection the way the history holds it. The table hands the selection over sorted by name,
// so the order comes from git: `rev-list --topo-order --reverse` shows every parent before its children.
func (o *Ops) ancestryOrder(ctx context.Context, revs []string) ([]string, error) {
	selected := make(map[string]bool, len(revs))
	args := make([]string, 0, len(revs)+3)
	args = append(args, "rev-list", "--topo-order", "--reverse")
	for _, rev := range revs {
		sha, err := o.revParse(ctx, rev)
		if err != nil {
			return nil, err
		}
		if sha == "" {
			return nil, fmt.Errorf("%w: %s", ErrNoRevision, rev)
		}
		if selected[sha] {
			continue
		}
		selected[sha] = true
		args = append(args, sha)
	}
	out, err := o.repo.Command(args...).Output(ctx)
	if err != nil {
		return nil, err
	}
	ordered := make([]string, 0, len(selected))
	for sha := range strings.FieldsSeq(string(out)) {
		if selected[sha] {
			ordered = append(ordered, sha)
			delete(selected, sha)
		}
	}
	if len(selected) > 0 {
		return nil, fmt.Errorf("%w: %d commits are not in the history", ErrNoRevision, len(selected))
	}

	return ordered, nil
}

// replayArgs is the one git invocation a kind runs; a revert keeps git's generated message, so no editor opens.
func replayArgs(kind StateKind, revs []string) []string {
	args := make([]string, 0, len(revs)+2)
	args = append(args, string(kind))
	if kind == StateRevert {
		args = append(args, noEditFlag)
	}

	return append(args, revs...)
}
