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
	tagsCmd resource.GVR = "git/tags"

	originRemote = "origin"

	tagLightweight = "lightweight"
	tagAnnotated   = "annotated"
)

// Tags represents the tags of one worktree.
type Tags struct {
	ResourceViewer
	writeSeam

	model    *model.Table
	path     string
	loadPath string
	byName   map[string]dao.TagRow
}

// NewTags returns a new tags view.
func NewTags(gvr resource.GVR) ResourceViewer {
	t := Tags{
		ResourceViewer: NewBrowser(gvr),
		model:          model.NewTable(gvr),
		byName:         make(map[string]dao.TagRow, 16),
	}
	t.AddBindKeysFn(t.bindKeys)

	return &t
}

// Init initializes the view.
func (t *Tags) Init(ctx context.Context) error {
	if err := t.ResourceViewer.Init(ctx); err != nil {
		return err
	}
	t.loadPath = t.App().RepoPath()
	t.path = t.loadPath
	t.app = t.App()
	t.worktree = func() (string, error) { return worktreeOf(t.App(), &t.path, t.loadPath) }
	t.reload = t.load
	t.deps = t.dialogs()
	t.GetTable().SetModel(t.model)
	t.GetTable().SetSortCol(colOrdinal, true)

	return nil
}

// Start loads the tags of the worktree.
func (t *Tags) Start() {
	t.ResourceViewer.Start()
	t.load()
}

func (t *Tags) bindKeys(aa *ui.KeyActions) {
	// Space checks the tag out here instead of marking it: checkout is this view's primary action. Enter shows the
	// whole row, which is where a clipped subject stays readable.
	aa.Delete(ui.KeySpace, tcell.KeyEnter)
	aa.Bulk(ui.KeyMap{
		ui.KeySpace:    ui.NewKeyAction("Checkout", t.checkoutCmd, true),
		tcell.KeyEnter: ui.NewKeyAction("Expand (full row)", t.expandCmd, true),
		ui.KeyN:        ui.NewKeyAction("New Tag", t.createCmd, true),
		ui.KeyP:        ui.NewKeyAction("Push", t.pushCmd, true),
		ui.KeyShiftD:   keyActionDanger("Delete", t.deleteCmd),
	})
}

// expandCmd opens the selected tag in full.
func (t *Tags) expandCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := t.selected()
	if !ok {
		return nil
	}
	showRowText(t.App(), tagsCmd, row.Name, []string{
		"tag      " + row.Name,
		"kind     " + tagKindOf(row),
		"commit   " + row.OID,
		"",
		row.Subject,
	})

	return nil
}

// tagKindOf names the tag kind the way the row's TYPE column does.
func tagKindOf(row dao.TagRow) string {
	if row.Annotated {
		return tagAnnotated
	}

	return tagLightweight
}

func (t *Tags) checkoutCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := t.selected()
	if !ok {
		return nil
	}
	t.write(func(ctx context.Context, ops *gitops.Ops) error {
		_, err := ops.Checkout(ctx, row.Name)
		return err
	})

	return nil
}

func (t *Tags) createCmd(*tcell.EventKey) *tcell.EventKey {
	t.write(func(ctx context.Context, ops *gitops.Ops) error {
		name, typed := t.askName("New tag", "name")
		if !typed {
			return nil
		}
		choice, picked := t.choose("Create tag", []string{tagLightweight, tagAnnotated})
		if !picked {
			return nil
		}
		_, err := ops.CreateTag(ctx, name, tagMessage(choice, name))

		return err
	})

	return nil
}

func (t *Tags) deleteCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := t.selected()
	if !ok {
		return nil
	}
	t.write(func(ctx context.Context, ops *gitops.Ops) error {
		_, err := ops.DeleteTag(ctx, row.Name)
		return err
	})

	return nil
}

func (t *Tags) pushCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := t.selected()
	if !ok {
		return nil
	}
	t.write(func(ctx context.Context, ops *gitops.Ops) error {
		_, err := ops.PushTag(ctx, originRemote, row.Name)
		return err
	})

	return nil
}

// tagMessage gives an annotated tag a message; the tag name stands in until the message prompt lands.
func tagMessage(choice int, name string) string {
	if choice == 1 {
		return name
	}

	return ""
}

// selected returns the tag row under the cursor.
func (t *Tags) selected() (dao.TagRow, bool) {
	row, ok := t.byName[t.GetTable().GetSelectedItem()]

	return row, ok
}

func (t *Tags) load() {
	rows, err := t.readRows()
	if err != nil {
		t.App().Flash().Err(err)
		return
	}
	events, err := tagEvents(rows)
	if err != nil {
		t.App().Flash().Err(err)
		return
	}
	t.keepRows(events, rows)
	t.GetTable().Extras = titleExtras(titleRepo, "", t.path, "")
	t.model.Update(t.tableData(events))
	t.draw()
}

// keepRows remembers the loaded rows under the identity the renderer printed, which is what the key handlers resolve.
func (t *Tags) keepRows(events *model1.RowEvents, rows []dao.TagRow) {
	t.byName = make(map[string]dao.TagRow, len(rows))
	for i, row := range rows {
		event, ok := events.At(i)
		if !ok {
			continue
		}
		t.byName[event.Row.ID] = row
	}
}

func (t *Tags) draw() {
	table, data := t.GetTable(), t.model.Peek()
	table.UpdateUI(table.Update(data, false), data)
}

func (t *Tags) readRows() ([]dao.TagRow, error) {
	path, err := t.worktree()
	if err != nil {
		return nil, err
	}
	accessor, err := dao.AccessorFor(nil, tagsCmd)
	if err != nil {
		return nil, fmt.Errorf("tags accessor: %w", err)
	}
	oo, err := accessor.List(context.Background(), path)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", path, err)
	}

	rows := make([]dao.TagRow, 0, len(oo))
	for _, o := range oo {
		row, ok := o.(dao.TagRow)
		if !ok {
			return nil, fmt.Errorf("expected dao.TagRow, but got %T", o)
		}
		rows = append(rows, row)
	}

	return rows, nil
}

func (t *Tags) tableData(events *model1.RowEvents) *model1.TableData {
	header := tagHeader()
	data := model1.NewTableDataWithRows(tagsCmd, header, events)
	data.SetHeader(t.path, header)

	return data
}

func tagHeader() model1.Header {
	return append(render.Tag{}.Header(""), model1.HeaderColumn{Name: colOrdinal, Attrs: model1.Attrs{Hide: true}})
}

func tagEvents(rows []dao.TagRow) (*model1.RowEvents, error) {
	oo := make([]resource.Object, 0, len(rows))
	for _, row := range rows {
		oo = append(oo, render.TagRes{Name: row.Name, Subject: row.Subject, Annotated: row.Annotated})
	}
	rendered := make(model1.Rows, len(oo))
	if err := model1.Hydrate("", oo, rendered, &render.Tag{}); err != nil {
		return nil, fmt.Errorf("render tags: %w", err)
	}
	ee := make([]model1.RowEvent, 0, len(rendered))
	for i, row := range rendered {
		row.Fields = append(row.Fields, fmt.Sprintf("%08d", i))
		ee = append(ee, model1.NewRowEvent(model1.EventAdd, row))
	}

	return model1.NewRowEventsWithEvts(ee...), nil
}
