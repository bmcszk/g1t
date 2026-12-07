// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops

import (
	"context"
	"fmt"
	"strings"
)

// CreateBranch makes name at startPoint, or at HEAD when startPoint is empty.
func (o *Ops) CreateBranch(ctx context.Context, name, startPoint string) (OpRecord, error) {
	if err := o.admit(ctx, OpBranchCreate, false); err != nil {
		return OpRecord{}, err
	}
	args := []string{branchCmd, name}
	if startPoint != "" {
		args = append(args, startPoint)
	}

	return o.apply(ctx, &opPlan{
		kind: OpBranchCreate,
		args: args,
		undo: true,
		inverse: func(record *OpRecord) Inverse {
			return o.guarded(record, func(ctx context.Context) error {
				return o.repo.Command(branchCmd, "-D", name).Run(ctx)
			})
		},
	})
}

// Checkout switches the worktree to name; checking out the branch already on HEAD is refused.
func (o *Ops) Checkout(ctx context.Context, name string) (OpRecord, error) {
	if err := o.admit(ctx, OpCheckout, false); err != nil {
		return OpRecord{}, err
	}
	previous, err := o.currentBranch(ctx)
	if err != nil {
		return OpRecord{}, fmt.Errorf("%s: %w", OpCheckout, err)
	}
	if previous == name {
		return OpRecord{}, fmt.Errorf("%s: %w", OpCheckout, ErrAlreadyOnBranch)
	}

	return o.apply(ctx, &opPlan{
		kind: OpCheckout,
		args: []string{"checkout", name},
		undo: true,
		inverse: func(record *OpRecord) Inverse {
			return o.guarded(record, func(ctx context.Context) error {
				if previous == "" {
					return fmt.Errorf("%s: %w", OpCheckout, ErrHeadMoved)
				}

				return o.repo.Command("checkout", previous).Run(ctx)
			})
		},
	})
}

// CheckoutTracking checks a remote branch out into the local branch of the same name, tracking it. Git refuses with its
// own "already exists" message when a local branch of that name is there, which is the answer the user needs.
func (o *Ops) CheckoutTracking(ctx context.Context, remote, branch string) (OpRecord, error) {
	if err := o.admit(ctx, OpCheckoutTracking, false); err != nil {
		return OpRecord{}, err
	}
	if err := targetArgs(OpCheckoutTracking, remote, branch); err != nil {
		return OpRecord{}, err
	}
	previous, err := o.currentBranch(ctx)
	if err != nil {
		return OpRecord{}, fmt.Errorf("%s: %w", OpCheckoutTracking, err)
	}
	tracked := remote + "/" + branch

	return o.apply(ctx, &opPlan{
		kind: OpCheckoutTracking,
		args: []string{"checkout", "--track", tracked},
		undo: true,
		inverse: func(record *OpRecord) Inverse {
			return o.guarded(record, func(ctx context.Context) error {
				if previous == "" {
					return fmt.Errorf("%s: %w", OpCheckoutTracking, ErrHeadMoved)
				}
				if err := o.repo.Command("checkout", previous).Run(ctx); err != nil {
					return err
				}

				return o.repo.Command(branchCmd, "-D", branch).Run(ctx)
			})
		},
	})
}

// DeleteBranch removes name; force deletes an unmerged branch and needs the branch name typed back.
func (o *Ops) DeleteBranch(ctx context.Context, name string, force bool) (OpRecord, error) {
	if err := o.admit(ctx, OpBranchDelete, true); err != nil {
		return OpRecord{}, err
	}
	if err := o.refuseHead(ctx, name); err != nil {
		return OpRecord{}, err
	}
	if force {
		if !o.acknowledge("Force delete branch", "Delete "+name+" even though it is not merged? Type the branch name.", name) {
			return OpRecord{}, fmt.Errorf("%s: %w", OpBranchDelete, ErrDeclined)
		}
	} else if !o.ask("Delete branch", "Delete "+name+"?") {
		return OpRecord{}, fmt.Errorf("%s: %w", OpBranchDelete, ErrDeclined)
	}

	flag := "-d"
	if force {
		flag = "-D"
	}

	return o.apply(ctx, &opPlan{kind: OpBranchDelete, args: []string{branchCmd, flag, name}})
}

// RenameBranch renames a branch without touching the worktree.
func (o *Ops) RenameBranch(ctx context.Context, oldName, newName string) (OpRecord, error) {
	if err := o.admit(ctx, OpBranchRename, false); err != nil {
		return OpRecord{}, err
	}

	return o.apply(ctx, &opPlan{
		kind: OpBranchRename,
		args: []string{branchCmd, messageFlag, oldName, newName},
		undo: true,
		inverse: func(record *OpRecord) Inverse {
			return o.guarded(record, func(ctx context.Context) error {
				return o.repo.Command(branchCmd, messageFlag, newName, oldName).Run(ctx)
			})
		},
	})
}

// SetUpstream points a local branch at the remote branch it tracks.
func (o *Ops) SetUpstream(ctx context.Context, branch, upstream string) (OpRecord, error) {
	if err := o.admit(ctx, OpBranchUpstream, false); err != nil {
		return OpRecord{}, err
	}
	if strings.TrimSpace(branch) == "" || strings.TrimSpace(upstream) == "" {
		return OpRecord{}, fmt.Errorf("%s: %w", OpBranchUpstream, ErrNoBranch)
	}

	return o.apply(ctx, &opPlan{kind: OpBranchUpstream, args: []string{branchCmd, "--set-upstream-to=" + upstream, branch}})
}

// DeleteRemoteBranch deletes the branch on a shared remote; the caller has to type remote/branch back to approve it.
func (o *Ops) DeleteRemoteBranch(ctx context.Context, remote, branch string) (OpRecord, error) {
	if err := o.admit(ctx, OpRemoteBranchDelete, false); err != nil {
		return OpRecord{}, err
	}
	if strings.TrimSpace(remote) == "" || strings.TrimSpace(branch) == "" {
		return OpRecord{}, fmt.Errorf("%s: %w", OpRemoteBranchDelete, ErrNoRemote)
	}
	phrases := remote + "/" + branch
	if !o.acknowledge("Delete remote branch", "Delete "+phrases+" on the shared remote? Type "+phrases+" to confirm.", phrases) {
		return OpRecord{}, fmt.Errorf("%s: %w", OpRemoteBranchDelete, ErrDeclined)
	}

	return o.apply(ctx, &opPlan{kind: OpRemoteBranchDelete, args: []string{pushCmd, "--delete", remote, branch}})
}

func (o *Ops) refuseHead(ctx context.Context, name string) error {
	current, err := o.currentBranch(ctx)
	if err != nil {
		return fmt.Errorf("%s: %w", OpBranchDelete, err)
	}
	if current == name {
		return fmt.Errorf("%s %s: %w", OpBranchDelete, name, ErrDeleteHead)
	}

	return nil
}

// currentBranch returns the branch HEAD points at, or "" when HEAD is detached.
func (o *Ops) currentBranch(ctx context.Context) (string, error) {
	out, err := o.repo.Command("symbolic-ref", "-q", "--short", "HEAD").Output(ctx)
	if err != nil {
		if isExit(err, 1) {
			return "", nil
		}

		return "", err
	}

	return strings.TrimSpace(string(out)), nil
}
