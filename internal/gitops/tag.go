// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops

import (
	"context"
	"fmt"
	"strings"
)

// CreateTag makes name at HEAD; a non-empty message makes it an annotated tag.
func (o *Ops) CreateTag(ctx context.Context, name, message string) (OpRecord, error) {
	if err := o.admit(ctx, OpTagCreate, false); err != nil {
		return OpRecord{}, err
	}
	if strings.TrimSpace(name) == "" {
		return OpRecord{}, fmt.Errorf("%s: %w", OpTagCreate, ErrNoTag)
	}
	args := []string{"tag", name}
	if message != "" {
		args = append(args, messageFlag, message)
	}

	return o.apply(ctx, &opPlan{
		kind: OpTagCreate,
		args: args,
		undo: true,
		inverse: func(record *OpRecord) Inverse {
			return o.guarded(record, func(ctx context.Context) error {
				return o.repo.Command("tag", "-d", name).Run(ctx)
			})
		},
	})
}

// DeleteTag removes name after a confirm; a deleted tag has no reflog to rewind.
func (o *Ops) DeleteTag(ctx context.Context, name string) (OpRecord, error) {
	if err := o.admit(ctx, OpTagDelete, false); err != nil {
		return OpRecord{}, err
	}
	if strings.TrimSpace(name) == "" {
		return OpRecord{}, fmt.Errorf("%s: %w", OpTagDelete, ErrNoTag)
	}
	if !o.ask("Delete tag", "Delete tag "+name+"?") {
		return OpRecord{}, fmt.Errorf("%s: %w", OpTagDelete, ErrDeclined)
	}

	return o.apply(ctx, &opPlan{kind: OpTagDelete, args: []string{"tag", "-d", name}})
}

// PushTag publishes name to the remote after a confirm.
func (o *Ops) PushTag(ctx context.Context, remote, name string) (OpRecord, error) {
	if err := o.admit(ctx, OpTagPush, false); err != nil {
		return OpRecord{}, err
	}
	if strings.TrimSpace(name) == "" {
		return OpRecord{}, fmt.Errorf("%s: %w", OpTagPush, ErrNoTag)
	}
	if err := targetArgs(OpTagPush, remote, name); err != nil {
		return OpRecord{}, err
	}
	if !o.ask("Push tag", "Push tag "+name+" to "+remote+"?") {
		return OpRecord{}, fmt.Errorf("%s: %w", OpTagPush, ErrDeclined)
	}

	return o.apply(ctx, &opPlan{kind: OpTagPush, args: []string{pushCmd, remote, "refs/tags/" + name}})
}
