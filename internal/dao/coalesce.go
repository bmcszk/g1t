// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"sync"
	"time"
)

// defaultCoalesceWindow matches the model refresh rate: one window covers one refresh cycle, so the refresh the
// updater drops while it is already running is re-issued by the next tick instead of being lost.
const defaultCoalesceWindow = 2 * time.Second

// ChangeKind classifies a repo change so a later pass can reload only the rows that moved.
type ChangeKind int

const (
	// ChangeRefs is a ref, HEAD or ORIG_HEAD move.
	ChangeRefs ChangeKind = iota

	// ChangeIndex is an index write.
	ChangeIndex

	// ChangePackedRefs is a packed-refs rewrite.
	ChangePackedRefs
)

// Coalescer turns a burst of repo changes into a single refresh tick once the burst settles.
type Coalescer struct {
	mx      sync.Mutex
	window  time.Duration
	ticks   chan struct{}
	timer   *time.Timer
	kind    ChangeKind
	path    string
	pending bool
	closed  bool
}

// NewCoalescer returns a coalescer that ticks once a burst of changes has been quiet for window.
func NewCoalescer(window time.Duration) *Coalescer {
	return &Coalescer{window: window, ticks: make(chan struct{}, 1)}
}

// Notify records one change and re-arms the debounce timer.
func (c *Coalescer) Notify(kind ChangeKind, path string) {
	c.mx.Lock()
	defer c.mx.Unlock()

	if c.closed {
		return
	}
	c.kind, c.path = kind, path
	c.pending = true
	c.arm()
}

// Ticks reports one tick per settled burst.
func (c *Coalescer) Ticks() <-chan struct{} {
	return c.ticks
}

// Change reports the classification of the burst that produced the last tick.
func (c *Coalescer) Change() (kind ChangeKind, path string) {
	c.mx.Lock()
	defer c.mx.Unlock()

	return c.kind, c.path
}

// Close stops the debounce timer. Pending changes are dropped.
func (c *Coalescer) Close() {
	c.mx.Lock()
	defer c.mx.Unlock()

	c.closed = true
	c.pending = false
	c.stop()
}

func (c *Coalescer) arm() {
	if c.timer == nil {
		c.timer = time.AfterFunc(c.window, c.fire)
	}
}

func (c *Coalescer) fire() {
	c.mx.Lock()
	defer c.mx.Unlock()

	c.timer = nil
	if c.closed || !c.pending {
		return
	}
	c.pending = false
	select {
	case c.ticks <- struct{}{}:
	default:
		c.pending = true
		c.arm()
	}
}

func (c *Coalescer) stop() {
	if c.timer != nil {
		c.timer.Stop()
		c.timer = nil
	}
}
