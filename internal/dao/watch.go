// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/fsnotify/fsnotify"

	"github.com/bmcszk/g1t/internal/slogs"
)

const (
	gitDirName   = ".git"
	headFile     = "HEAD"
	origHeadFile = "ORIG_HEAD"
	indexFile    = "index"
	packedRefs   = "packed-refs"
	refsDir      = "refs"
	refsPrefix   = refsDir + "/"
)

// gitWatchDirs are the directories a repo mutation lands in.
var gitWatchDirs = []string{
	"",
	filepath.Join(refsDir, "heads"),
	filepath.Join(refsDir, "tags"),
	filepath.Join(refsDir, "remotes"),
}

// Refresher reloads the rows of one table model from the repo.
type Refresher interface {
	Refresh(context.Context) error
}

// Watcher turns .git writes into coalesced refresh ticks for the models backed by one repo.
// Worktree edits stay on the poll: watching them costs an inotify watch per directory tree.
type Watcher struct {
	gitDir     string
	refreshers []Refresher
	mx         sync.Mutex
	wg         sync.WaitGroup
	changes    *Coalescer
	fwatch     *fsnotify.Watcher
	cancel     context.CancelFunc
	running    bool
}

// NewWatcher returns a watcher for the repo rooted at repoPath.
func NewWatcher(repoPath string, refreshers ...Refresher) *Watcher {
	return &Watcher{gitDir: filepath.Join(repoPath, gitDirName), refreshers: refreshers}
}

// Start begins watching. It is a no-op while already running.
func (w *Watcher) Start() error {
	w.mx.Lock()
	defer w.mx.Unlock()

	if w.running {
		return nil
	}
	fwatch, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("watch %s: %w", w.gitDir, err)
	}
	if err := w.addDirs(fwatch); err != nil {
		_ = fwatch.Close()

		return err
	}

	ctx, cancel := context.WithCancel(context.Background())
	changes := NewCoalescer(defaultCoalesceWindow)
	w.fwatch, w.cancel, w.changes, w.running = fwatch, cancel, changes, true
	w.wg.Add(2)
	go w.collect(ctx, fwatch, changes)
	go w.refresh(ctx, changes)

	return nil
}

// Terminate stops watching. It is a no-op when not running.
func (w *Watcher) Terminate() {
	w.mx.Lock()
	if !w.running {
		w.mx.Unlock()

		return
	}
	cancel, fwatch, changes := w.cancel, w.fwatch, w.changes
	w.fwatch, w.cancel, w.changes, w.running = nil, nil, nil, false
	w.mx.Unlock()

	cancel()
	_ = fwatch.Close()
	changes.Close()
	w.wg.Wait()
}

// HasSynced reports the watch as live: a repo has no cache to fill before the first read.
func (*Watcher) HasSynced() bool {
	return true
}

func (w *Watcher) collect(ctx context.Context, fwatch *fsnotify.Watcher, changes *Coalescer) {
	defer w.wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case evt, ok := <-fwatch.Events:
			if !ok {
				return
			}
			w.applyEvent(fwatch, changes, evt)
		case err, ok := <-fwatch.Errors:
			if !ok {
				return
			}
			slog.Warn("Repo watcher failed", slogs.Path, w.gitDir, slogs.Error, err)
		}
	}
}

func (w *Watcher) refresh(ctx context.Context, changes *Coalescer) {
	defer w.wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case <-changes.Ticks():
			w.refreshAll(ctx)
		}
	}
}

func (w *Watcher) refreshAll(ctx context.Context) {
	for _, r := range w.refreshers {
		if err := r.Refresh(ctx); err != nil {
			slog.Warn("Repo refresh failed", slogs.Path, w.gitDir, slogs.Error, err)
		}
	}
}

func (w *Watcher) applyEvent(fwatch *fsnotify.Watcher, changes *Coalescer, evt fsnotify.Event) {
	if evt.Has(fsnotify.Create) && isDir(evt.Name) {
		if err := fwatch.Add(evt.Name); err != nil {
			slog.Warn("Repo watch add failed", slogs.Path, evt.Name, slogs.Error, err)
		}
	}
	if kind, ok := w.classify(evt.Name); ok {
		changes.Notify(kind, evt.Name)
	}
}

func (w *Watcher) addDirs(fwatch *fsnotify.Watcher) error {
	for _, dir := range gitWatchDirs {
		path := filepath.Join(w.gitDir, dir)
		if err := fwatch.Add(path); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}

			return fmt.Errorf("watch %s: %w", path, err)
		}
	}

	return nil
}

func (w *Watcher) classify(name string) (ChangeKind, bool) {
	rel, err := filepath.Rel(w.gitDir, name)
	if err != nil {
		return 0, false
	}
	rel = filepath.ToSlash(rel)
	switch {
	case rel == headFile || rel == origHeadFile || strings.HasPrefix(rel, refsPrefix):
		return ChangeRefs, true
	case rel == indexFile:
		return ChangeIndex, true
	case rel == packedRefs:
		return ChangePackedRefs, true
	default:
		return 0, false
	}
}

func isDir(path string) bool {
	info, err := os.Stat(path)

	return err == nil && info.IsDir()
}
