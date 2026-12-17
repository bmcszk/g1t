// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/bmcszk/g1t/internal/git"
)

const (
	journalLimit = 32
	endOfOptions = "--"
	addCommand   = "add"
	branchCmd    = "branch"
	pushCmd      = "push"
	messageFlag  = "-m"
)

// OpKind names one write operation the undo layer can rewind.
type OpKind string

const (
	OpStage              OpKind = "stage"
	OpUnstage            OpKind = "unstage"
	OpDiscardUnstaged    OpKind = "discard-unstaged"
	OpDiscardUntracked   OpKind = "discard-untracked"
	OpCommit             OpKind = "commit"
	OpAmend              OpKind = "amend"
	OpBranchCreate       OpKind = "branch-create"
	OpBranchDelete       OpKind = "branch-delete"
	OpBranchRename       OpKind = "branch-rename"
	OpBranchUpstream     OpKind = "branch-upstream"
	OpMoveUnpushed       OpKind = "move-unpushed"
	OpCheckout           OpKind = "checkout"
	OpCheckoutTracking   OpKind = "checkout-tracking"
	OpStashPush          OpKind = "stash-push"
	OpStashPop           OpKind = "stash-pop"
	OpStashApply         OpKind = "stash-apply"
	OpStashDrop          OpKind = "stash-drop"
	OpPush               OpKind = "push"
	OpPushForce          OpKind = "push-force"
	OpPull               OpKind = "pull"
	OpFetch              OpKind = "fetch"
	OpRemoteBranchDelete OpKind = "remote-branch-delete"
	OpRemotePrune        OpKind = "remote-prune"
	OpRemoteAdd          OpKind = "remote-add"
	OpRemoteSetURL       OpKind = "remote-set-url"
	OpRemoteRemove       OpKind = "remote-remove"
	OpTagCreate          OpKind = "tag-create"
	OpTagDelete          OpKind = "tag-delete"
	OpTagPush            OpKind = "tag-push"
	OpResetSoft          OpKind = "reset-soft"
	OpResetMixed         OpKind = "reset-mixed"
	OpResetHard          OpKind = "reset-hard"
	OpStashBranch        OpKind = "stash-branch"
	OpRebase             OpKind = "rebase"
	OpMerge              OpKind = "merge"
	OpCherryPick         OpKind = "cherry-pick"
	OpRevert             OpKind = "revert"
	OpWorktreeAdd        OpKind = "worktree-add"
	OpWorktreeRemove     OpKind = "worktree-remove"
	OpWorktreePrune      OpKind = "worktree-prune"
)

var (
	ErrReadOnly              = errors.New("repository is in read-only mode")
	ErrDeclined              = errors.New("declined")
	ErrOpInProgress          = errors.New("a merge, rebase, or cherry-pick is in progress")
	ErrDeleteHead            = errors.New("refusing to delete the checked-out branch")
	ErrAlreadyOnBranch       = errors.New("already on that branch")
	ErrNoPaths               = errors.New("no paths given")
	ErrGitTooOld             = errors.New("git release is too old")
	ErrEmptyMessage          = errors.New("empty commit message")
	ErrNoEditor              = errors.New("no editor configured")
	ErrHeadMoved             = errors.New("HEAD moved since the operation")
	ErrNoRemote              = errors.New("no remote named")
	ErrNoURL                 = errors.New("no remote URL named")
	ErrNoUpstream            = errors.New("branch has no upstream")
	ErrNothingUnpushed       = errors.New("no unpushed commits to move")
	ErrDetachedHead          = errors.New("detached HEAD: check a branch out first")
	ErrUnknownMoveBase       = errors.New("unknown move base")
	ErrNoBranch              = errors.New("no branch named")
	ErrNoTag                 = errors.New("no tag named")
	ErrNoRevision            = errors.New("no revision named")
	ErrStashMoved            = errors.New("the stash entry is no longer the newest one")
	ErrNoPatch               = errors.New("no patch given")
	ErrRemoveCurrentWorktree = errors.New("refusing to remove the worktree this session stands in")
)

// Confirmer asks the user to approve one operation; a false answer leaves the repository untouched.
type Confirmer func(title, body string) bool

// Acker asks the user to repeat phrase verbatim before a sharp-edged operation runs.
type Acker func(title, body, phrase string) bool

// Editor opens path and returns once the user closed it.
type Editor func(path string) error

// Suspend hands the terminal to a program that needs it and returns once it exited, which is how git's child
// sequence editor gets the screen while the TUI stands aside.
type Suspend func(run func() error) error

// Deps are the seams the views inject; a nil Confirmer or Acker declines every question, and a nil Suspend runs the
// program inline.
type Deps struct {
	Confirm Confirmer
	Ack     Acker
	Editor  Editor
	Suspend Suspend
}

// Snapshot is the commit and tree one op started or ended at.
type Snapshot struct {
	Head string
	Tree string
}

// Inverse re-runs an operation backwards; it refuses once the repository moved on.
type Inverse func(ctx context.Context) error

// OpRecord is one finished write operation, as the undo layer sees it.
type OpRecord struct {
	Kind     OpKind
	Before   Snapshot
	After    Snapshot
	Undoable bool
	Inverse  Inverse
}

// Ops runs the write operations of one worktree.
type Ops struct {
	repo     git.Repo
	deps     Deps
	versions *git.VersionCache

	mx       sync.Mutex
	readOnly bool
	history  *History
}

// New returns the write layer of one worktree.
func New(repo git.Repo, deps Deps) *Ops {
	return &Ops{repo: repo, deps: deps, versions: new(git.VersionCache), history: NewHistory(repo)}
}

// SetHistory records the operations into history instead of the one this layer opened, which is how every view of a
// session shares one undo.
func (o *Ops) SetHistory(history *History) {
	o.mx.Lock()
	defer o.mx.Unlock()

	o.history = history
}

// History returns the undo state behind the journal.
func (o *Ops) History() *History {
	o.mx.Lock()
	defer o.mx.Unlock()

	return o.history
}

// SetReadOnly opens or closes the write gate, mirroring the app's config flag.
func (o *Ops) SetReadOnly(readOnly bool) {
	o.mx.Lock()
	defer o.mx.Unlock()

	o.readOnly = readOnly
}

// Journal returns the recorded operations, newest first.
func (o *Ops) Journal() []OpRecord {
	return o.History().Records()
}

// opPlan is one git invocation a write op is about to run.
type opPlan struct {
	kind    OpKind
	args    []string
	stdin   []byte
	undo    bool
	inverse func(record *OpRecord) Inverse
}

func (o *Ops) apply(ctx context.Context, plan *opPlan) (OpRecord, error) {
	before, err := o.snapshot(ctx)
	if err != nil {
		return OpRecord{}, err
	}
	runErr := o.repo.Command(plan.args...).Stdin(plan.stdin).Run(ctx)
	if runErr != nil {
		return OpRecord{}, runErr
	}
	after, err := o.snapshot(ctx)
	if err != nil {
		return OpRecord{}, err
	}
	record := OpRecord{Kind: plan.kind, Before: before, After: after, Undoable: plan.undo, Inverse: inverseOf(plan, before, after)}

	return o.record(&journalEntry{record: record, forward: o.forwardOf(plan, before)}), nil
}

// forwardOf is the closure that re-runs the recorded invocation, which is what a redo replays.
func (o *Ops) forwardOf(plan *opPlan, before Snapshot) Inverse {
	if !plan.undo {
		return nil
	}

	return o.at(plan.kind, before, func(ctx context.Context) error {
		return o.repo.Command(plan.args...).Stdin(plan.stdin).Run(ctx)
	})
}

func inverseOf(plan *opPlan, before, after Snapshot) Inverse {
	if !plan.undo || plan.inverse == nil {
		return nil
	}
	record := OpRecord{Kind: plan.kind, Before: before, After: after, Undoable: true}

	return plan.inverse(&record)
}

func (o *Ops) record(entry *journalEntry) OpRecord {
	o.History().Record(entry)

	return entry.record
}

// snapshot reads the commit and tree the worktree stands at; an unborn branch yields empty fields.
func (o *Ops) snapshot(ctx context.Context) (Snapshot, error) {
	head, err := o.revParse(ctx, "HEAD")
	if err != nil {
		return Snapshot{}, err
	}
	if head == "" {
		return Snapshot{}, nil
	}
	tree, err := o.revParse(ctx, "HEAD^{tree}")
	if err != nil {
		return Snapshot{}, err
	}

	return Snapshot{Head: head, Tree: tree}, nil
}

// revParse returns the object name, or "" for a ref that does not exist yet.
func (o *Ops) revParse(ctx context.Context, rev string) (string, error) {
	out, err := o.repo.Command("rev-parse", "-q", "--verify", rev).Output(ctx)
	if err != nil {
		if isExit(err, 1) {
			return "", nil
		}

		return "", err
	}

	return strings.TrimSpace(string(out)), nil
}

// guarded refuses the inverse once HEAD or the tree moved past the recorded op.
func (o *Ops) guarded(record *OpRecord, run func(context.Context) error) Inverse {
	return o.at(record.Kind, record.After, run)
}

// at refuses the step while HEAD or the tree stands anywhere but want.
func (o *Ops) at(kind OpKind, want Snapshot, run func(context.Context) error) Inverse {
	return func(ctx context.Context) error {
		now, err := o.snapshot(ctx)
		if err != nil {
			return err
		}
		if now != want {
			return fmt.Errorf("%s: %w", kind, ErrHeadMoved)
		}

		return run(ctx)
	}
}

// rewrite is the inverse of a commit: a soft reset back to the recorded HEAD, staged content kept.
func (o *Ops) rewrite(record *OpRecord) Inverse {
	return o.guarded(record, func(ctx context.Context) error {
		if record.Before.Head == "" {
			return o.repo.Command("update-ref", "-d", "HEAD").Run(ctx)
		}

		return o.repo.Command("reset", "--soft", record.Before.Head).Run(ctx)
	})
}

// preparePaths validates the path list and gates a path-based op.
func (o *Ops) preparePaths(ctx context.Context, kind OpKind, requireClean bool, paths []string) ([]string, error) {
	named, err := pathArgs(paths)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", kind, err)
	}
	if err := o.admit(ctx, kind, requireClean); err != nil {
		return nil, err
	}

	return named, nil
}

// admit gates one mutating call: read-only, then argument validity, then repo state.
func (o *Ops) admit(ctx context.Context, kind OpKind, requireClean bool) error {
	if err := o.writable(kind); err != nil {
		return err
	}
	if !requireClean {
		return nil
	}

	return o.cleanState(ctx, kind)
}

func (o *Ops) writable(kind OpKind) error {
	o.mx.Lock()
	defer o.mx.Unlock()
	if o.readOnly {
		return fmt.Errorf("%s: %w", kind, ErrReadOnly)
	}

	return nil
}

// cleanState refuses the op while porcelain reports unmerged paths, which is how a merge, rebase, or cherry-pick in
// progress shows up without reading the git directory.
func (o *Ops) cleanState(ctx context.Context, kind OpKind) error {
	status, err := o.status(ctx)
	if err != nil {
		return err
	}
	if hasUnmerged(&status) {
		return fmt.Errorf("%s: %w", kind, ErrOpInProgress)
	}

	return nil
}

// status reads the worktree state the way git reports it: porcelain v2, never the git directory.
func (o *Ops) status(ctx context.Context) (git.Status, error) {
	out, err := o.repo.Command("status").PorcelainV2().Output(ctx)
	if err != nil {
		return git.Status{}, err
	}

	return git.ParseStatus(string(out))
}

func (o *Ops) ask(title, body string) bool {
	if o.deps.Confirm == nil {
		return false
	}

	return o.deps.Confirm(title, body)
}

func (o *Ops) acknowledge(title, body, phrase string) bool {
	if o.deps.Ack == nil {
		return false
	}

	return o.deps.Ack(title, body, phrase)
}

// isExit reports whether git exited with code.
func isExit(err error, code int) bool {
	var exitErr *git.ExitError

	return errors.As(err, &exitErr) && exitErr.Code == code
}

func pathArgs(paths []string) ([]string, error) {
	if len(paths) == 0 {
		return nil, ErrNoPaths
	}
	for _, path := range paths {
		if strings.TrimSpace(path) == "" {
			return nil, fmt.Errorf("%w: blank path", ErrNoPaths)
		}
	}

	return paths, nil
}
