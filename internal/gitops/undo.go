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

var (
	ErrNothingToUndo = errors.New("nothing to undo")
	ErrNothingToRedo = errors.New("nothing to redo")
	ErrCannotUndo    = errors.New("cannot undo")
)

// Step is one operation taken back or replayed, with the HEAD subject the repository stands on afterwards.
type Step struct {
	Kind    OpKind
	Subject string
}

// journalEntry is one recorded operation plus the closure that re-runs it, which is what a redo replays.
type journalEntry struct {
	record  OpRecord
	forward Inverse
}

// History is the undo/redo state of one worktree: the operations the session recorded, newest last, and the ones it
// took back, newest last too. It lives above a single Ops because every view builds its own write layer, and an undo
// has to reach what another view did.
type History struct {
	repo git.Repo

	mx      sync.Mutex
	entries []journalEntry
	undone  []journalEntry

	// run serializes a step: reading the newest entry, running git, and moving the entry across rings is one action.
	run sync.Mutex
}

// NewHistory returns an empty history over one worktree.
func NewHistory(repo git.Repo) *History {
	return &History{repo: repo}
}

// Undo takes the newest recorded operation back and keeps it for a redo; it refuses an operation that cannot be taken
// back and one the repository has already moved past.
func (h *History) Undo(ctx context.Context) (Step, error) {
	h.run.Lock()
	defer h.run.Unlock()

	newest, ok := h.newest()
	if !ok {
		return Step{}, ErrNothingToUndo
	}
	if newest.record.Inverse == nil {
		return Step{}, fmt.Errorf("%w: %s is not undoable; %s", ErrCannotUndo, newest.record.Kind, blocked(h.behindTheWall()))
	}
	if err := newest.record.Inverse(ctx); err != nil {
		return Step{}, err
	}
	h.move(&h.entries, &h.undone, &newest)

	return h.reportStep(ctx, newest.record.Kind)
}

// Redo replays the operation taken back most recently.
func (h *History) Redo(ctx context.Context) (Step, error) {
	h.run.Lock()
	defer h.run.Unlock()

	newest, ok := h.newestUndone()
	if !ok {
		return Step{}, ErrNothingToRedo
	}
	if err := newest.forward(ctx); err != nil {
		return Step{}, err
	}
	h.move(&h.undone, &h.entries, &newest)

	return h.reportStep(ctx, newest.record.Kind)
}

// behindTheWall counts the recorded steps the newest entry keeps out of reach: the undo law makes one operation that
// cannot be taken back a wall in front of everything older, so the refusal has to say how deep that is.
func (h *History) behindTheWall() int {
	h.mx.Lock()
	defer h.mx.Unlock()

	return len(h.entries) - 1
}

// blocked phrases the depth of the wall, so a refusal reads as the law working instead of undo being broken.
func blocked(behind int) string {
	if behind == 1 {
		return "1 earlier step is blocked"
	}

	return fmt.Sprintf("%d earlier steps are blocked", behind)
}

func (h *History) newest() (journalEntry, bool) {
	h.mx.Lock()
	defer h.mx.Unlock()

	if len(h.entries) == 0 {
		return journalEntry{}, false
	}

	return h.entries[len(h.entries)-1], true
}

func (h *History) newestUndone() (journalEntry, bool) {
	h.mx.Lock()
	defer h.mx.Unlock()

	if len(h.undone) == 0 {
		return journalEntry{}, false
	}

	return h.undone[len(h.undone)-1], true
}

// move hands one entry from the top of a ring to the other, dropping the cap overflow of the ring it grows.
func (h *History) move(from, to *[]journalEntry, target *journalEntry) {
	h.mx.Lock()
	defer h.mx.Unlock()

	*from = (*from)[:len(*from)-1]
	*to = append(*to, *target)
	if len(*to) > journalLimit {
		*to = (*to)[len(*to)-journalLimit:]
	}
}

// reportStep names the operation with the HEAD subject the repository stands on after it.
func (h *History) reportStep(ctx context.Context, kind OpKind) (Step, error) {
	subject, err := h.subject(ctx)
	if err != nil {
		return Step{}, err
	}

	return Step{Kind: kind, Subject: subject}, nil
}

// subject reads the HEAD subject; an unborn branch has no commit to name.
func (h *History) subject(ctx context.Context) (string, error) {
	out, err := h.repo.Command("log", "-1", "--format=%s").Output(ctx)
	if err != nil {
		if isExit(err, 128) {
			return "", nil
		}

		return "", err
	}

	return strings.TrimSpace(string(out)), nil
}

// Record appends one finished operation and forgets the redo stack it branches away from.
func (h *History) Record(finished *journalEntry) {
	h.mx.Lock()
	defer h.mx.Unlock()

	h.undone = nil
	h.entries = append(h.entries, *finished)
	if len(h.entries) > journalLimit {
		h.entries = h.entries[len(h.entries)-journalLimit:]
	}
}

// Records returns the recorded operations, newest first.
func (h *History) Records() []OpRecord {
	h.mx.Lock()
	defer h.mx.Unlock()

	records := make([]OpRecord, len(h.entries))
	for i, finished := range h.entries {
		records[len(h.entries)-1-i] = finished.record
	}

	return records
}
