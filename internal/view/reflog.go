// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"time"

	"github.com/gdamore/tcell/v2"

	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/gitops"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/render"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/ui"
)

const reflogCmd resource.GVR = "git/reflog"

// Reflog represents the HEAD movement history of one worktree, entry per row.
type Reflog struct {
	ResourceViewer
	writeSeam

	model    *model.Table
	path     string
	loadPath string
	byRef    map[string]dao.ReflogRow
}

// NewReflog returns a new reflog view.
func NewReflog(gvr resource.GVR) ResourceViewer {
	r := Reflog{
		ResourceViewer: NewBrowser(gvr),
		model:          model.NewTable(gvr),
		byRef:          make(map[string]dao.ReflogRow, 32),
	}
	r.AddBindKeysFn(r.bindKeys)

	return &r
}

// Init initializes the view.
func (r *Reflog) Init(ctx context.Context) error {
	if err := r.ResourceViewer.Init(ctx); err != nil {
		return err
	}
	r.loadPath = r.App().RepoPath()
	r.path = r.loadPath
	r.app = r.App()
	r.worktree = func() (string, error) { return worktreeOf(r.App(), &r.path, r.loadPath) }
	r.reload = r.load
	r.deps = r.dialogs()
	r.GetTable().SetModel(r.model)
	r.GetTable().SetSortCol(colOrdinal, true)

	return nil
}

// Start loads the HEAD reflog.
func (r *Reflog) Start() {
	r.ResourceViewer.Start()
	r.load()
}

func (r *Reflog) bindKeys(aa *ui.KeyActions) {
	// Space checks the selected entry out here instead of marking it: checkout is this view's primary action. Enter
	// shows the whole row, which is where a clipped subject stays readable.
	aa.Delete(ui.KeySpace, tcell.KeyEnter)
	aa.Bulk(ui.KeyMap{
		ui.KeySpace:    ui.NewKeyAction("Checkout", r.checkoutCmd, true),
		tcell.KeyEnter: ui.NewKeyAction("Expand (full row)", r.expandCmd, true),
		ui.KeyShiftD:   keyActionDanger("Reset --hard", r.resetCmd),
	})
}

// expandCmd opens the selected reflog entry in full.
func (r *Reflog) expandCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := r.selected()
	if !ok {
		return nil
	}
	showRowText(r.App(), reflogCmd, row.Ref, []string{
		"entry    " + row.Ref,
		"commit   " + row.OID,
		"date     " + row.Date.Format(time.RFC3339),
		"",
		row.Subject,
	})

	return nil
}

func (r *Reflog) checkoutCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := r.selected()
	if !ok {
		return nil
	}
	r.write(func(ctx context.Context, ops *gitops.Ops) error {
		_, err := ops.Checkout(ctx, row.OID)

		return err
	})

	return nil
}

func (r *Reflog) resetCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := r.selected()
	if !ok {
		return nil
	}
	r.write(func(ctx context.Context, ops *gitops.Ops) error {
		_, err := ops.ResetHard(ctx, row.OID)

		return err
	})

	return nil
}

// selected returns the reflog entry under the cursor.
func (r *Reflog) selected() (dao.ReflogRow, bool) {
	row, ok := r.byRef[r.GetTable().GetSelectedItem()]

	return row, ok
}

func (r *Reflog) load() {
	rows, err := r.readRows()
	if err != nil {
		r.App().Flash().Err(err)
		return
	}
	data, err := gitTableData(reflogCmd, r.path, ordinalHeader(render.Reflog{}.Header("")), reflogPayloads(rows), &render.Reflog{})
	if err != nil {
		r.App().Flash().Err(err)
		return
	}
	r.byRef = indexRows(rows, func(row dao.ReflogRow) string { return row.Ref })
	r.GetTable().Extras = titleExtras(titleRepo, "", r.path, "")
	paint(r.GetTable(), r.model, data)
}

func (r *Reflog) readRows() ([]dao.ReflogRow, error) {
	path, err := r.worktree()
	if err != nil {
		return nil, err
	}

	return readAccessorRows[dao.ReflogRow](context.Background(), reflogCmd, path)
}

func reflogPayloads(rows []dao.ReflogRow) []resource.Object {
	oo := make([]resource.Object, 0, len(rows))
	for _, row := range rows {
		oo = append(oo, render.ReflogRes{Ref: row.Ref, OID: row.OID, Date: row.Date, Subject: row.Subject})
	}

	return oo
}
