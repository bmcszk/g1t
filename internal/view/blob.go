// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"

	"github.com/gdamore/tcell/v2"

	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/render"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/ui"
)

const blobCmd resource.GVR = "git/blob"

// Blob represents one text file at one revision, one line per row; enter opens its blame.
type Blob struct {
	ResourceViewer

	model    *model.Table
	path     string
	loadPath string
	rev      string
	file     string
}

// NewBlob returns a new blob view.
func NewBlob(gvr resource.GVR) ResourceViewer {
	b := Blob{
		ResourceViewer: NewBrowser(gvr),
		model:          model.NewTable(gvr),
	}
	b.AddBindKeysFn(b.bindKeys)

	return &b
}

// SetInstance points the view at one file at one revision.
func (b *Blob) SetInstance(instance string) {
	rev, file := splitInstance(instance)
	b.rev, b.file = treeRev(rev), file
}

// Init initializes the view.
func (b *Blob) Init(ctx context.Context) error {
	if err := b.ResourceViewer.Init(ctx); err != nil {
		return err
	}
	b.loadPath = b.App().Config.ActiveNamespace()
	b.path = b.loadPath
	b.rev = treeRev(b.rev)
	b.GetTable().SetModel(b.model)
	b.GetTable().SetSortCol(colOrdinal, true)
	b.GetTable().SetEnterFn(b.enter)

	return nil
}

// Start loads the file.
func (b *Blob) Start() {
	b.ResourceViewer.Start()
	b.load()
}

func (b *Blob) bindKeys(aa *ui.KeyActions) {
	aa.Bulk(ui.KeyMap{
		tcell.KeyEnter: ui.NewKeyAction("Blame", b.enterCmd, true),
	})
}

func (b *Blob) enterCmd(evt *tcell.EventKey) *tcell.EventKey {
	if b.GetTable().CmdBuff().IsActive() {
		return evt
	}
	b.enter(b.App(), b.GetTable().GetModel(), blobCmd, b.GetTable().GetSelectedItem())

	return nil
}

// enter opens the blame of the file the view shows.
func (b *Blob) enter(a *App, _ ui.Tabular, _ resource.GVR, _ string) {
	if b.file == "" {
		a.Flash().Info("A blob view needs a path")
		return
	}
	openBlame(a, b.rev, b.file)
}

func (b *Blob) load() {
	if b.file == "" {
		b.App().Flash().Info("A blob view needs a path")
		return
	}
	rows, err := b.readRows()
	if err != nil {
		b.App().Flash().Err(err)
		return
	}
	data, err := gitTableData(blobCmd, b.path, ordinalHeader(render.Blob{}.Header("")), blobPayloads(rows), &render.Blob{})
	if err != nil {
		b.App().Flash().Err(err)
		return
	}
	b.GetTable().Extras = treeLabel(b.rev, b.file)
	paint(b.GetTable(), b.model, data)
}

func (b *Blob) readRows() ([]dao.BlobRow, error) {
	path, err := worktreeOf(&b.path, b.loadPath)
	if err != nil {
		return nil, err
	}
	return readRows[dao.BlobRow](context.Background(), dao.NewGitBlob(b.rev, b.file), path)
}

func blobPayloads(rows []dao.BlobRow) []resource.Object {
	oo := make([]resource.Object, 0, len(rows))
	for _, row := range rows {
		oo = append(oo, render.BlobRes{LineNo: row.LineNo, Text: row.Text})
	}

	return oo
}
