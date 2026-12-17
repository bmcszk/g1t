// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/bmcszk/g1t/internal/git"
)

// MoveBase names where a new branch that takes the unpushed commits is created from.
type MoveBase string

const (
	// MoveBaseStacked starts the new branch at the current branch tip, so it keeps the branch's own history.
	MoveBaseStacked MoveBase = "stacked"
	// MoveBaseMain starts the new branch at main and replays the unpushed range onto it.
	MoveBaseMain MoveBase = "main"
)

const (
	moveMainRef    = "main"
	moveMainLocal  = "refs/heads/main"
	moveBranchHead = "HEAD"
)

// MoveUnpushedToBranch creates name with the current branch's unpushed commits, then resets the current branch back to
// its upstream with a mixed reset, so the current branch stays checked out and the working tree keeps its content.
func (o *Ops) MoveUnpushedToBranch(ctx context.Context, name string, base MoveBase) (OpRecord, error) {
	if err := o.admit(ctx, OpMoveUnpushed, false); err != nil {
		return OpRecord{}, err
	}
	if err := validateMoveRequest(name, base); err != nil {
		return OpRecord{}, err
	}
	current, upstream, commits, err := o.unpushedRange(ctx)
	if err != nil {
		return OpRecord{}, err
	}
	before, err := o.snapshot(ctx)
	if err != nil {
		return OpRecord{}, err
	}
	if moveErr := o.moveUnpushed(ctx, name, base, current, upstream, commits); moveErr != nil {
		return OpRecord{}, moveErr
	}
	after, err := o.snapshot(ctx)
	if err != nil {
		return OpRecord{}, err
	}
	record := OpRecord{Kind: OpMoveUnpushed, Before: before, After: after}
	o.record(&journalEntry{record: record})

	return record, nil
}

func validateMoveRequest(name string, base MoveBase) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("%s: %w", OpMoveUnpushed, ErrNoBranch)
	}
	if base != MoveBaseStacked && base != MoveBaseMain {
		return fmt.Errorf("%s: %w %q", OpMoveUnpushed, ErrUnknownMoveBase, base)
	}

	return nil
}

// unpushedRange resolves the checked-out branch, its upstream, and the commits the upstream does not carry.
func (o *Ops) unpushedRange(ctx context.Context) (current, upstream string, commits []string, err error) {
	current, err = o.currentBranch(ctx)
	if err != nil {
		return "", "", nil, fmt.Errorf("%s: %w", OpMoveUnpushed, err)
	}
	if current == "" {
		return "", "", nil, fmt.Errorf("%s: %w", OpMoveUnpushed, ErrDetachedHead)
	}
	upstream, err = o.upstreamOf(ctx, current)
	if err != nil {
		return "", "", nil, fmt.Errorf("%s: %w", OpMoveUnpushed, err)
	}
	if upstream == "" {
		return "", "", nil, fmt.Errorf("%s: %w", OpMoveUnpushed, ErrNoUpstream)
	}
	commits, err = o.unpushedCommits(ctx, upstream)
	if err != nil {
		return "", "", nil, fmt.Errorf("%s: %w", OpMoveUnpushed, err)
	}
	if len(commits) == 0 {
		return "", "", nil, fmt.Errorf("%s: %w", OpMoveUnpushed, ErrNothingUnpushed)
	}

	return current, upstream, commits, nil
}

// upstreamOf names the ref current tracks, or "" when it tracks nothing.
func (o *Ops) upstreamOf(ctx context.Context, current string) (string, error) {
	out, err := o.repo.Command("for-each-ref", "--format=%(upstream)", "refs/heads/"+current).Output(ctx)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(out)), nil
}

// unpushedCommits lists the commits between upstream and HEAD, oldest first, which is the order a replay needs.
func (o *Ops) unpushedCommits(ctx context.Context, upstream string) ([]string, error) {
	out, err := o.repo.Command("rev-list", "--reverse", upstream+".."+moveBranchHead).Output(ctx)
	if err != nil {
		return nil, err
	}
	text := strings.TrimSpace(string(out))
	if text == "" {
		return nil, nil
	}

	return strings.Split(text, "\n"), nil
}

// moveUnpushed creates the branch and resets the current branch to upstream; a reset failure takes the new branch back.
func (o *Ops) moveUnpushed(ctx context.Context, name string, base MoveBase, current, upstream string, commits []string) error {
	if err := o.createMovedBranch(ctx, name, base, current, upstream, commits); err != nil {
		return err
	}
	if err := o.repo.Command("reset", "--"+string(ResetMixed), upstream).Run(ctx); err != nil {
		_ = o.repo.Command(branchCmd, "-D", name).Run(ctx)

		return err
	}

	return nil
}

func (o *Ops) createMovedBranch(ctx context.Context, name string, base MoveBase, current, upstream string, commits []string) error {
	if base == MoveBaseStacked {
		return o.repo.Command(branchCmd, name, moveBranchHead).Run(ctx)
	}
	baseRef := moveMainRef
	if current == moveMainRef {
		baseRef = upstream
	}

	return o.replayOntoBranch(ctx, name, baseRef, commits)
}

// replayOntoBranch applies the unpushed commits on a detached worktree of baseRef and points name at the result, so the
// current worktree, its branch and its dirty files stay untouched.
func (o *Ops) replayOntoBranch(ctx context.Context, name, baseRef string, commits []string) error {
	baseOID, err := o.revParse(ctx, baseRef)
	if err != nil {
		return err
	}
	if baseOID == "" && baseRef == moveMainRef {
		baseOID, err = o.revParse(ctx, moveMainLocal)
		if err != nil {
			return err
		}
	}
	if baseOID == "" {
		return fmt.Errorf("%s: %w %s", OpMoveUnpushed, ErrNoBranch, baseRef)
	}
	tmp, err := os.MkdirTemp("", "g1t-move-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if addErr := o.repo.Command("worktree", worktreeAdd, "--detach", tmp, baseOID).Run(ctx); addErr != nil {
		return addErr
	}
	defer func() {
		_ = o.repo.Command("worktree", worktreeRemove, "--force", tmp).Run(ctx)
	}()

	scratch := git.Repo{Path: tmp}
	if pickErr := scratch.Command(append([]string{"cherry-pick"}, commits...)...).Run(ctx); pickErr != nil {
		_ = scratch.Command("cherry-pick", "--abort").Run(ctx)

		return pickErr
	}
	out, err := scratch.Command("rev-parse", "HEAD").Output(ctx)
	if err != nil {
		return err
	}

	return o.repo.Command(branchCmd, name, strings.TrimSpace(string(out))).Run(ctx)
}
