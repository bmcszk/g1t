// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops

import (
	"context"
	"fmt"
)

const (
	applyCommand = "apply"
	cachedFlag   = "--cached"
	stdinPatch   = "-"

	patchForward = "forward"
	patchReverse = "reverse"
)

// StageSelection applies a patch that carries only the selected diff lines to the index, so a hunk or a single line
// stages without staging its neighbors.
func (o *Ops) StageSelection(ctx context.Context, patch string) (OpRecord, error) {
	return o.applyPatch(ctx, OpStage, patch, patchForward)
}

// UnstageSelection takes the selected lines back out of the index by reversing the patch the staged side produced.
func (o *Ops) UnstageSelection(ctx context.Context, patch string) (OpRecord, error) {
	return o.applyPatch(ctx, OpUnstage, patch, patchReverse)
}

func (o *Ops) applyPatch(ctx context.Context, kind OpKind, patch, direction string) (OpRecord, error) {
	if patch == "" {
		return OpRecord{}, fmt.Errorf("%s: %w", kind, ErrNoPatch)
	}
	if err := o.admit(ctx, kind, false); err != nil {
		return OpRecord{}, err
	}

	record, err := o.apply(ctx, &opPlan{
		kind:  kind,
		args:  patchArgs(direction),
		stdin: []byte(patch),
		undo:  true,
		inverse: func(*OpRecord) Inverse {
			return func(ctx context.Context) error {
				return o.repo.Command(patchArgs(opposite(direction))...).Stdin([]byte(patch)).Run(ctx)
			}
		},
	})
	if err != nil {
		return OpRecord{}, fmt.Errorf("%s: %w", kind, err)
	}

	return record, nil
}

// patchArgs spells one patch application in the direction a selection travels.
func patchArgs(direction string) []string {
	if direction == patchReverse {
		return []string{applyCommand, cachedFlag, "-R", stdinPatch}
	}

	return []string{applyCommand, cachedFlag, stdinPatch}
}

// opposite flips the direction a patch application travels, which is how a selection goes back the way it came.
func opposite(direction string) string {
	if direction == patchReverse {
		return patchForward
	}

	return patchReverse
}
