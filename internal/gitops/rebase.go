// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/bmcszk/g1t/internal/git"
)

// StateKind names the git operation the worktree stands in the middle of.
type StateKind string

const (
	StateIdle       StateKind = ""
	StateRebase     StateKind = "rebase"
	StateMerge      StateKind = "merge"
	StateCherryPick StateKind = "cherry-pick"
	StateRevert     StateKind = "revert"
)

// OpStep is one command the in-progress menu offers.
type OpStep string

const (
	StepContinue OpStep = "continue"
	StepSkip     OpStep = "skip"
	StepAbort    OpStep = "abort"

	continueFlag = "--continue"
	skipFlag     = "--skip"
	abortFlag    = "--abort"
	noEditFlag   = "--no-edit"
)

// stateMarkers are the markers git leaves for the operations that keep one ref naming the stopped commit.
var stateMarkers = []StateKind{StateMerge, StateCherryPick, StateRevert}

// stateRefs is the ref each kind records the stopped commit in, which is the line the banner names.
var stateRefs = map[StateKind]string{
	StateRebase:     "REBASE_HEAD",
	StateMerge:      "MERGE_HEAD",
	StateCherryPick: "CHERRY_PICK_HEAD",
	StateRevert:     "REVERT_HEAD",
}

// stateOps maps the open operation onto the write op the journal and the read-only gate know it by.
var stateOps = map[StateKind]OpKind{
	StateRebase:     OpRebase,
	StateMerge:      OpMerge,
	StateCherryPick: OpCherryPick,
	StateRevert:     OpRevert,
}

// stateCommands is the one command table behind the in-progress menu: a kind maps a step onto the git arguments.
var stateCommands = map[StateKind]map[OpStep][]string{
	StateRebase: {
		StepContinue: {string(StateRebase), continueFlag},
		StepSkip:     {string(StateRebase), skipFlag},
		StepAbort:    {string(StateRebase), abortFlag},
	},
	StateMerge: {
		StepContinue: {string(OpCommit), noEditFlag},
		StepAbort:    {string(StateMerge), abortFlag},
	},
	StateCherryPick: {
		StepContinue: {string(StateCherryPick), continueFlag},
		StepSkip:     {string(StateCherryPick), skipFlag},
		StepAbort:    {string(StateCherryPick), abortFlag},
	},
	StateRevert: {
		StepContinue: {string(StateRevert), continueFlag},
		StepSkip:     {string(StateRevert), skipFlag},
		StepAbort:    {string(StateRevert), abortFlag},
	},
}

// stepOrder is the menu order the views show, which a kind filters down to the steps it can run.
var stepOrder = []OpStep{StepContinue, StepSkip, StepAbort}

var (
	ErrDirtyWorktree    = errors.New("the worktree has changes, commit or stash them first")
	ErrNoSequenceEditor = errors.New("no sequence editor configured")
	ErrNoOperation      = errors.New("no merge, rebase, or cherry-pick in progress")
	ErrStepUnavailable  = errors.New("that step is not available for this operation")
)

// OpState is what the view banners read: the operation that is open, and the commit it stopped on.
type OpState struct {
	Kind StateKind
	Step string
}

// RebaseOptions are the flags one interactive rebase starts with.
type RebaseOptions struct {
	Autosquash     bool
	SequenceEditor string
}

// Steps reports the commands the in-progress menu offers for one kind, in the order the views show them.
func Steps(kind StateKind) []OpStep {
	steps := make([]OpStep, 0, len(stepOrder))
	for _, step := range stepOrder {
		if _, ok := stateCommands[kind][step]; ok {
			steps = append(steps, step)
		}
	}

	return steps
}

// Labels names the menu entries one kind offers, matched by index with Steps.
func Labels(kind StateKind) []string {
	steps := Steps(kind)
	labels := make([]string, 0, len(steps))
	for _, step := range steps {
		labels = append(labels, string(kind)+" "+string(step))
	}

	return labels
}

// InProgress reports the operation the worktree stands in the middle of; a clean repository reports the idle state.
func (o *Ops) InProgress(ctx context.Context) (OpState, bool, error) {
	kind, err := o.stateKind(ctx)
	if err != nil {
		return OpState{}, false, err
	}
	if kind == StateIdle {
		return OpState{}, false, nil
	}
	step, err := o.stateStep(ctx, kind)
	if err != nil {
		return OpState{}, false, err
	}

	return OpState{Kind: kind, Step: step}, true, nil
}

// stateKind asks git which operation is open. `rebase --show-current-patch` succeeds only while a rebase is running,
// which covers both a conflict and a clean stop to edit or reword; the other three leave their own marker ref.
func (o *Ops) stateKind(ctx context.Context) (StateKind, error) {
	rebasing, err := o.rebasing(ctx)
	if err != nil {
		return StateIdle, err
	}
	if rebasing {
		return StateRebase, nil
	}
	for _, kind := range stateMarkers {
		ref, err := o.revParse(ctx, stateRefs[kind])
		if err != nil {
			return StateIdle, err
		}
		if ref != "" {
			return kind, nil
		}
	}

	return StateIdle, nil
}

func (o *Ops) rebasing(ctx context.Context) (bool, error) {
	_, err := o.repo.Command("rebase", "--show-current-patch").Output(ctx)
	if err == nil {
		return true, nil
	}
	if isExit(err, 128) {
		return false, nil
	}

	return false, fmt.Errorf("%s: %w", StateRebase, err)
}

// stateStep names the commit the operation stopped on, read from the wrapper commit git left on the branch.
func (o *Ops) stateStep(ctx context.Context, kind StateKind) (string, error) {
	rev := stateRefs[kind]
	if rev == "" {
		rev = "HEAD"
	}
	out, err := o.repo.Command("log", "-1", "--format=%s", rev).Output(ctx)
	if err != nil {
		return "", fmt.Errorf("%s step: %w", kind, err)
	}

	return strings.TrimSpace(string(out)), nil
}

// RebaseStart runs `git rebase -i` onto base. A rebase that stops on a conflict is reported as the state it stopped
// in, not as an error: the worktree is doing exactly what the user asked, and the menu finishes it.
func (o *Ops) RebaseStart(ctx context.Context, base string, opts RebaseOptions) (OpState, error) {
	if strings.TrimSpace(base) == "" {
		return OpState{}, fmt.Errorf("%s: %w", StateRebase, ErrNoRevision)
	}
	if strings.TrimSpace(opts.SequenceEditor) == "" {
		return OpState{}, fmt.Errorf("%s: %w", StateRebase, ErrNoSequenceEditor)
	}
	if err := o.admit(ctx, OpRebase, false); err != nil {
		return OpState{}, err
	}
	if err := o.requireNoOperation(ctx, StateRebase); err != nil {
		return OpState{}, err
	}
	if err := o.requireCleanWorktree(ctx, OpRebase); err != nil {
		return OpState{}, err
	}

	runErr := o.run(ctx, o.repo.Command(o.rebaseArgs(base, opts)...).Env("GIT_SEQUENCE_EDITOR="+opts.SequenceEditor))
	state, stopped, err := o.InProgress(ctx)
	if err != nil {
		return OpState{}, err
	}
	if stopped {
		return state, nil
	}
	if runErr != nil {
		return OpState{}, fmt.Errorf("%s: %w", StateRebase, runErr)
	}

	return OpState{}, nil
}

// run hands one git command to the session. A session that can give the terminal up runs it attached, because git
// starts child editors of its own: the sequence editor when the rebase begins, the message editor on --continue.
func (o *Ops) run(ctx context.Context, command *git.Command) error {
	if o.deps.Suspend == nil {
		return command.Run(ctx)
	}

	return o.deps.Suspend(func() error { return command.RunAttached(ctx) })
}

func (*Ops) rebaseArgs(base string, opts RebaseOptions) []string {
	args := []string{"rebase", "-i"}
	if opts.Autosquash {
		args = append(args, "--autosquash")
	}

	return append(args, base)
}

// Continue runs the step that carries the operation forward.
func (o *Ops) Continue(ctx context.Context) error {
	return o.RunStep(ctx, StepContinue)
}

// Skip drops the step the operation stopped on.
func (o *Ops) Skip(ctx context.Context) error {
	return o.RunStep(ctx, StepSkip)
}

// Abort puts the worktree back where the operation started.
func (o *Ops) Abort(ctx context.Context) error {
	return o.RunStep(ctx, StepAbort)
}

// RunStep runs one menu command of the operation in progress.
func (o *Ops) RunStep(ctx context.Context, step OpStep) error {
	state, ok, err := o.InProgress(ctx)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%s: %w", step, ErrNoOperation)
	}
	args, ok := stateCommands[state.Kind][step]
	if !ok {
		return fmt.Errorf("%s %s: %w", state.Kind, step, ErrStepUnavailable)
	}
	if err := o.writable(OpKind(state.Kind)); err != nil {
		return err
	}
	if runErr := o.run(ctx, o.repo.Command(args...)); runErr != nil {
		return fmt.Errorf("%s %s: %w", state.Kind, step, runErr)
	}

	return nil
}

func (o *Ops) requireNoOperation(ctx context.Context, kind StateKind) error {
	_, ok, err := o.InProgress(ctx)
	if err != nil {
		return err
	}
	if ok {
		return fmt.Errorf("%s: %w", kind, ErrOpInProgress)
	}

	return nil
}

// requireCleanWorktree refuses a history rewrite over uncommitted work, which a conflict would lose track of.
func (o *Ops) requireCleanWorktree(ctx context.Context, kind OpKind) error {
	status, err := o.status(ctx)
	if err != nil {
		return err
	}
	if hasUnmerged(&status) {
		return fmt.Errorf("%s: %w", kind, ErrOpInProgress)
	}
	if len(status.Changes) > 0 || len(status.Untracked) > 0 {
		return fmt.Errorf("%s: %w", kind, ErrDirtyWorktree)
	}

	return nil
}

func hasUnmerged(status *git.Status) bool {
	for i := range status.Changes {
		if status.Changes[i].Kind == git.ChangeUnmerged {
			return true
		}
	}

	return false
}
