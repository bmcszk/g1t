// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"fmt"
	"path/filepath"

	"github.com/gdamore/tcell/v2"

	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/resource"
)

const (
	colHead   = "HEAD"
	colBranch = "BRANCH"
	colBare   = "BARE"

	worktreeDetached = "detached"
	worktreeBareMark = "yes"
)

var defaultWorktreeHeader = model1.Header{
	model1.HeaderColumn{Name: colPath},
	model1.HeaderColumn{Name: colHead},
	model1.HeaderColumn{Name: colBranch},
	model1.HeaderColumn{Name: colBare},
}

// Worktree renders one worktree row and paints the worktree the session stands in.
type Worktree struct {
	Base

	current string
}

// NewWorktree returns a renderer over the worktrees of one repository, current being the worktree the session reads.
func NewWorktree(current string) *Worktree {
	return &Worktree{current: current}
}

// Header returns a header row.
func (*Worktree) Header(string) model1.Header {
	return defaultWorktreeHeader
}

// Render renders one worktree to screen; the row identity is the path the key handlers switch to.
func (*Worktree) Render(o resource.Object, _ string, r *model1.Row) error {
	res, ok := o.(WorktreeRes)
	if !ok {
		return fmt.Errorf("expected WorktreeRes, but got %T", o)
	}
	r.ID = res.Path
	r.Fields = append(r.Fields, res.Path, shortenSHA(res.Head), worktreeBranch(res), worktreeBare(res))

	return nil
}

// ColorerFunc marks the worktree the session stands in, the way the commits view marks the commit HEAD points at.
func (w *Worktree) ColorerFunc() model1.ColorerFunc {
	return func(_ string, _ model1.Header, re *model1.RowEvent) tcell.Color {
		if re == nil || w.current == "" {
			return model1.StdColor
		}
		if filepath.Clean(re.Row.ID) == filepath.Clean(w.current) {
			return tcell.ColorYellow
		}

		return model1.StdColor
	}
}

// worktreeBranch names the branch a worktree stands on, and says so when it stands detached.
func worktreeBranch(res WorktreeRes) string {
	if res.Detached {
		return worktreeDetached
	}

	return res.Branch
}

func worktreeBare(res WorktreeRes) string {
	if res.Bare {
		return worktreeBareMark
	}

	return ""
}

// WorktreeRes is one worktree row as a renderer payload.
type WorktreeRes struct {
	Path     string
	Head     string
	Branch   string
	Detached bool
	Bare     bool
}
