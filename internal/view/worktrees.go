// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"fmt"

	"github.com/gdamore/tcell/v2"

	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/gitops"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/render"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/ui"
)

const worktreesCmd resource.GVR = "git/worktrees"

// Worktrees represents every worktree sharing the session's repository, with the one the session reads from marked.
type Worktrees struct {
	ResourceViewer
	writeSeam

	model    *model.Table
	path     string
	loadPath string
	byPath   map[string]dao.WorktreeRow
}

// NewWorktrees returns a new worktrees view.
func NewWorktrees(gvr resource.GVR) ResourceViewer {
	w := Worktrees{
		ResourceViewer: NewBrowser(gvr),
		model:          model.NewTable(gvr),
		byPath:         make(map[string]dao.WorktreeRow, 4),
	}
	w.AddBindKeysFn(w.bindKeys)

	return &w
}

// Init initializes the view.
func (w *Worktrees) Init(ctx context.Context) error {
	if err := w.ResourceViewer.Init(ctx); err != nil {
		return err
	}
	w.loadPath = w.App().RepoPath()
	w.path = w.loadPath
	w.app = w.App()
	w.worktree = func() (string, error) { return worktreeOf(w.App(), &w.path, w.loadPath) }
	w.reload = w.load
	w.deps = w.dialogs()
	w.GetTable().SetModel(w.model)
	w.GetTable().SetSortCol(colOrdinal, true)

	return nil
}

// Start loads the worktrees of the repository.
func (w *Worktrees) Start() {
	w.ResourceViewer.Start()
	w.load()
}

func (w *Worktrees) bindKeys(aa *ui.KeyActions) {
	// Enter switches the session to the selected worktree instead of filtering: pointing the session at another
	// worktree is what a reader opens this view for, and it is one keystroke away from the other row.
	aa.Delete(tcell.KeyEnter)
	aa.Bulk(ui.KeyMap{
		tcell.KeyEnter: ui.NewKeyAction("Switch To", w.enterCmd, true),
		ui.KeyA:        ui.NewKeyAction("Add", w.addCmd, true),
		ui.KeyShiftD:   keyActionDanger("Remove", w.removeCmd),
		ui.KeyShiftE:   keyActionDanger("Prune", w.pruneCmd),
	})
}

// enterCmd points the session at the selected worktree and opens its home view. It is the repo switch the dir command
// uses, so the catalog and the undo history reset per worktree by design; the worktree already on screen is left alone.
func (w *Worktrees) enterCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := w.selected()
	if !ok {
		return nil
	}
	if row.Current {
		w.App().Flash().Infof("Already in this worktree")
		return nil
	}
	if err := w.App().switchRepo(row.Path); err != nil {
		w.App().Flash().Err(err)
		return nil
	}
	w.App().Flash().Infof("Switched to worktree %s", row.Path)
	if err := w.App().gotoHome(); err != nil {
		w.App().Flash().Err(err)
	}

	return nil
}

// addCmd creates a worktree at the path the user names, on the branch they name next; leaving the branch empty lets git
// name one after the path. Both questions are asked off the event loop, inside the write, because the dialogs answer on
// later keystrokes and a blocked loop could never deliver them.
func (w *Worktrees) addCmd(*tcell.EventKey) *tcell.EventKey {
	w.write(func(ctx context.Context, ops *gitops.Ops) error {
		path, typed := w.askName("Add worktree", "path")
		if !typed {
			return nil
		}
		branch, answered := w.askOptional("Add worktree", "branch (empty names one after the path)")
		if !answered {
			return nil
		}
		_, err := ops.AddWorktree(ctx, path, branch)

		return err
	})

	return nil
}

// removeCmd deletes the selected worktree's directory. The ops layer refuses the worktree the session stands in and a
// dirty one, and asks for the confirm.
func (w *Worktrees) removeCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := w.selected()
	if !ok {
		return nil
	}
	w.write(func(ctx context.Context, ops *gitops.Ops) error {
		_, err := ops.RemoveWorktree(ctx, row.Path)

		return err
	})

	return nil
}

// pruneCmd drops the records of worktrees whose directories are gone; the ops layer asks for the phrase because the
// record it writes cannot be taken back.
func (w *Worktrees) pruneCmd(*tcell.EventKey) *tcell.EventKey {
	w.write(func(ctx context.Context, ops *gitops.Ops) error {
		_, err := ops.PruneWorktrees(ctx)

		return err
	})

	return nil
}

// selected returns the worktree row under the cursor.
func (w *Worktrees) selected() (dao.WorktreeRow, bool) {
	row, ok := w.byPath[w.GetTable().GetSelectedItem()]

	return row, ok
}

func (w *Worktrees) load() {
	rows, err := w.readRows()
	if err != nil {
		w.App().Flash().Err(err)
		return
	}
	events, err := worktreeEvents(rows)
	if err != nil {
		w.App().Flash().Err(err)
		return
	}
	w.byPath = indexRows(rows, func(row dao.WorktreeRow) string { return row.Path })
	w.GetTable().Extras = titleExtras(titleRepo, "", w.path, "")
	w.GetTable().SetColorerFn(render.NewWorktree(w.path).ColorerFunc())
	paint(w.GetTable(), w.model, worktreeTable(w.path, events))
}

func (w *Worktrees) readRows() ([]dao.WorktreeRow, error) {
	path, err := w.worktree()
	if err != nil {
		return nil, err
	}

	return readAccessorRows[dao.WorktreeRow](context.Background(), worktreesCmd, path)
}

func worktreeTable(ns string, events *model1.RowEvents) *model1.TableData {
	header := ordinalHeader(render.NewWorktree(ns).Header(ns))
	data := model1.NewTableDataWithRows(worktreesCmd, header, events)
	data.SetHeader(ns, header)

	return data
}

func worktreeEvents(rows []dao.WorktreeRow) (*model1.RowEvents, error) {
	oo := make([]resource.Object, 0, len(rows))
	for _, row := range rows {
		oo = append(oo, render.WorktreeRes{
			Path:     row.Path,
			Head:     row.Head,
			Branch:   row.Branch,
			Detached: row.Detached,
			Bare:     row.Bare,
		})
	}
	rendered := make(model1.Rows, len(oo))
	if err := model1.Hydrate("", oo, rendered, render.NewWorktree("")); err != nil {
		return nil, fmt.Errorf("render worktrees: %w", err)
	}
	ee := make([]model1.RowEvent, 0, len(rendered))
	for i, row := range rendered {
		row.Fields = append(row.Fields, fmt.Sprintf("%08d", i))
		ee = append(ee, model1.NewRowEvent(model1.EventAdd, row))
	}

	return model1.NewRowEventsWithEvts(ee...), nil
}
