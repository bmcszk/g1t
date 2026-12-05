// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops

import (
	"context"
	"fmt"
	"strings"
)

const shortRevision = 7

// ResetHard moves HEAD and the worktree to rev; the user repeats the short revision to approve the loss.
func (o *Ops) ResetHard(ctx context.Context, rev string) (OpRecord, error) {
	if err := o.admit(ctx, OpResetHard, true); err != nil {
		return OpRecord{}, err
	}
	if strings.TrimSpace(rev) == "" {
		return OpRecord{}, fmt.Errorf("%s: %w", OpResetHard, ErrNoRevision)
	}
	short := shortenRevision(rev)
	if !o.acknowledge("Reset --hard", "Move HEAD and the worktree to "+short+"? Type the revision to confirm.", short) {
		return OpRecord{}, fmt.Errorf("%s: %w", OpResetHard, ErrDeclined)
	}

	return o.apply(ctx, &opPlan{
		kind: OpResetHard,
		args: []string{"reset", "--hard", rev},
		undo: true,
		inverse: func(record *OpRecord) Inverse {
			return o.guarded(record, func(ctx context.Context) error {
				return o.repo.Command("reset", "--hard", record.Before.Head).Run(ctx)
			})
		},
	})
}

func shortenRevision(rev string) string {
	if len(rev) <= shortRevision {
		return rev
	}

	return rev[:shortRevision]
}
