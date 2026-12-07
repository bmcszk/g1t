// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

const shortRevision = 7

// ResetMode names how much of the index and the worktree one reset keeps.
type ResetMode string

const (
	ResetSoft  ResetMode = "soft"
	ResetMixed ResetMode = "mixed"
	ResetHard  ResetMode = "hard"
)

var ErrUnknownResetMode = errors.New("unknown reset mode")

// Reset moves HEAD to rev: soft keeps the index and the worktree, mixed keeps the worktree, hard discards both.
func (o *Ops) Reset(ctx context.Context, rev string, mode ResetMode) (OpRecord, error) {
	kind, err := resetKind(mode)
	if err != nil {
		return OpRecord{}, err
	}
	if err := o.writable(kind); err != nil {
		return OpRecord{}, err
	}
	if strings.TrimSpace(rev) == "" {
		return OpRecord{}, fmt.Errorf("%s: %w", kind, ErrNoRevision)
	}
	if mode == ResetHard {
		if err := o.requireCleanWorktree(ctx, kind); err != nil {
			return OpRecord{}, err
		}
	}
	if !o.approveReset(rev, mode) {
		return OpRecord{}, fmt.Errorf("%s: %w", kind, ErrDeclined)
	}

	return o.apply(ctx, o.resetPlan(kind, rev, mode))
}

// ResetHard moves HEAD and the worktree to rev; the user repeats the short revision to approve the loss.
func (o *Ops) ResetHard(ctx context.Context, rev string) (OpRecord, error) {
	return o.Reset(ctx, rev, ResetHard)
}

func resetKind(mode ResetMode) (OpKind, error) {
	switch mode {
	case ResetSoft:
		return OpResetSoft, nil
	case ResetMixed:
		return OpResetMixed, nil
	case ResetHard:
		return OpResetHard, nil
	default:
		return "", fmt.Errorf("reset: %w %q", ErrUnknownResetMode, mode)
	}
}

// approveReset asks the sharper question a lossy reset deserves: the revision typed back for --hard and for an
// upstream reset, which is the ref whose meaning depends on the remote; a plain confirm for soft and mixed.
func (o *Ops) approveReset(rev string, mode ResetMode) bool {
	short := shortenRevision(rev)
	if mode == ResetHard || isUpstreamRef(rev) {
		return o.acknowledge("Reset --"+string(mode), "Move HEAD to "+short+"? Type the revision to confirm.", short)
	}

	return o.ask("Reset --"+string(mode), "Move HEAD to "+short+"? The worktree keeps its content.")
}

// isUpstreamRef matches git's upstream spellings (@{u}, @{upstream}, @{push}), which one remote fetch can move.
func isUpstreamRef(rev string) bool {
	return strings.Contains(rev, "@{")
}

// resetPlan wires the git invocation and the inverse; only a hard reset is undoable, because a soft or mixed reset
// cannot restore the index it overwrote.
func (o *Ops) resetPlan(kind OpKind, rev string, mode ResetMode) *opPlan {
	plan := &opPlan{kind: kind, args: []string{"reset", "--" + string(mode), rev}}
	if mode != ResetHard {
		return plan
	}
	plan.undo = true
	plan.inverse = func(record *OpRecord) Inverse {
		return o.guarded(record, func(ctx context.Context) error {
			return o.repo.Command("reset", "--hard", record.Before.Head).Run(ctx)
		})
	}

	return plan
}

func shortenRevision(rev string) string {
	if len(rev) <= shortRevision {
		return rev
	}

	return rev[:shortRevision]
}
