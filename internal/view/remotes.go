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

const (
	remotesCmd resource.GVR = "git/remotes"

	headRef = "HEAD"
)

// Remotes represents the remotes of one worktree and the branches they carry.
type Remotes struct {
	ResourceViewer
	writeSeam

	model    *model.Table
	path     string
	loadPath string
	byName   map[string]dao.RemoteRow
}

// NewRemotes returns a new remotes view.
func NewRemotes(gvr resource.GVR) ResourceViewer {
	r := Remotes{
		ResourceViewer: NewBrowser(gvr),
		model:          model.NewTable(gvr),
		byName:         make(map[string]dao.RemoteRow, 4),
	}
	r.AddBindKeysFn(r.bindKeys)

	return &r
}

// Init initializes the view.
func (r *Remotes) Init(ctx context.Context) error {
	if err := r.ResourceViewer.Init(ctx); err != nil {
		return err
	}
	r.loadPath = r.App().Config.ActiveNamespace()
	r.path = r.loadPath
	r.app = r.App()
	r.worktree = func() (string, error) { return worktreeOf(&r.path, r.loadPath) }
	r.reload = r.load
	r.deps = r.dialogs()
	r.GetTable().SetModel(r.model)
	r.GetTable().SetSortCol(colOrdinal, true)

	return nil
}

// Start loads the remotes of the worktree.
func (r *Remotes) Start() {
	r.ResourceViewer.Start()
	r.load()
}

func (r *Remotes) bindKeys(aa *ui.KeyActions) {
	aa.Bulk(ui.KeyMap{
		ui.KeyF:      ui.NewKeyAction("Fetch", r.fetchCmd, true),
		ui.KeyP:      ui.NewKeyAction("Push", r.pushCmd, true),
		ui.KeyShiftF: ui.NewKeyAction("Prune", r.pruneCmd, true),
	})
}

func (r *Remotes) fetchCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := r.selected()
	if !ok {
		return nil
	}
	r.write(func(ctx context.Context, ops *gitops.Ops) error {
		if !r.ask("Fetch remote", "Fetch the branches of "+row.Name+"?") {
			return nil
		}
		_, err := ops.Fetch(ctx, row.Name)
		return err
	})

	return nil
}

func (r *Remotes) pushCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := r.selected()
	if !ok {
		return nil
	}
	r.write(func(ctx context.Context, ops *gitops.Ops) error {
		if !r.ask("Push branch", "Push the current branch to "+row.Name+"?") {
			return nil
		}
		_, err := ops.Push(ctx, row.Name, headRef)
		return err
	})

	return nil
}

func (r *Remotes) pruneCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := r.selected()
	if !ok {
		return nil
	}
	r.write(func(ctx context.Context, ops *gitops.Ops) error {
		_, err := ops.Prune(ctx, row.Name)
		return err
	})

	return nil
}

// selected returns the remote row under the cursor.
func (r *Remotes) selected() (dao.RemoteRow, bool) {
	row, ok := r.byName[r.GetTable().GetSelectedItem()]

	return row, ok
}

func (r *Remotes) load() {
	rows, err := r.readRows()
	if err != nil {
		r.App().Flash().Err(err)
		return
	}
	events, err := remoteEvents(rows)
	if err != nil {
		r.App().Flash().Err(err)
		return
	}
	r.keepRows(events, rows)
	r.model.Update(r.tableData(events))
	r.draw()
}

// keepRows remembers the loaded rows under the identity the renderer printed, which is what the key handlers resolve.
func (r *Remotes) keepRows(events *model1.RowEvents, rows []dao.RemoteRow) {
	r.byName = make(map[string]dao.RemoteRow, len(rows))
	for i, row := range rows {
		event, ok := events.At(i)
		if !ok {
			continue
		}
		r.byName[event.Row.ID] = row
	}
}

func (r *Remotes) draw() {
	table, data := r.GetTable(), r.model.Peek()
	table.UpdateUI(table.Update(data, false), data)
}

func (r *Remotes) readRows() ([]dao.RemoteRow, error) {
	path, err := r.worktree()
	if err != nil {
		return nil, err
	}
	accessor, err := dao.AccessorFor(nil, remotesCmd)
	if err != nil {
		return nil, fmt.Errorf("remotes accessor: %w", err)
	}
	oo, err := accessor.List(context.Background(), path)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", path, err)
	}

	rows := make([]dao.RemoteRow, 0, len(oo))
	for _, o := range oo {
		row, ok := o.(dao.RemoteRow)
		if !ok {
			return nil, fmt.Errorf("expected dao.RemoteRow, but got %T", o)
		}
		rows = append(rows, row)
	}

	return rows, nil
}

func (r *Remotes) tableData(events *model1.RowEvents) *model1.TableData {
	header := remoteHeader()
	data := model1.NewTableDataWithRows(remotesCmd, header, events)
	data.SetHeader(r.path, header)

	return data
}

func remoteHeader() model1.Header {
	return append(render.Remote{}.Header(""), model1.HeaderColumn{Name: colOrdinal, Attrs: model1.Attrs{Hide: true}})
}

func remoteEvents(rows []dao.RemoteRow) (*model1.RowEvents, error) {
	oo := make([]resource.Object, 0, len(rows))
	for _, row := range rows {
		oo = append(oo, render.RemoteRes{
			Name:     row.Name,
			FetchURL: row.FetchURL,
			PushURL:  row.PushURL,
			Branches: row.Branches,
		})
	}
	rendered := make(model1.Rows, len(oo))
	if err := model1.Hydrate("", oo, rendered, &render.Remote{}); err != nil {
		return nil, fmt.Errorf("render remotes: %w", err)
	}
	ee := make([]model1.RowEvent, 0, len(rendered))
	for i, row := range rendered {
		row.Fields = append(row.Fields, fmt.Sprintf("%08d", i))
		ee = append(ee, model1.NewRowEvent(model1.EventAdd, row))
	}

	return model1.NewRowEventsWithEvts(ee...), nil
}
