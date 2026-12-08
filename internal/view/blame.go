// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"fmt"
	"strconv"

	"github.com/gdamore/tcell/v2"

	"github.com/bmcszk/g1t/internal/git"
	"github.com/bmcszk/g1t/internal/gitpipe"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/render"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/ui"
)

const blameCmd resource.GVR = "git/blame"

// Blame represents one file's annotated lines at one revision; enter opens the commit behind the selected line.
type Blame struct {
	ResourceViewer
	writeSeam

	model    *model.Table
	path     string
	loadPath string
	rev      string
	file     string
	shas     map[string]string
}

// NewBlame returns a new blame view.
func NewBlame(gvr resource.GVR) ResourceViewer {
	b := Blame{
		ResourceViewer: NewBrowser(gvr),
		model:          model.NewTable(gvr),
		shas:           make(map[string]string, 64),
	}
	b.AddBindKeysFn(b.bindKeys)

	return &b
}

// SetInstance points the view at one file at one revision.
func (b *Blame) SetInstance(instance string) {
	rev, file := splitInstance(instance)
	b.rev, b.file = rev, file
}

// Init initializes the view.
func (b *Blame) Init(ctx context.Context) error {
	if err := b.ResourceViewer.Init(ctx); err != nil {
		return err
	}
	b.loadPath = b.App().RepoPath()
	b.path = b.loadPath
	b.app = b.App()
	b.worktree = func() (string, error) { return worktreeOf(b.App(), &b.path, b.loadPath) }
	b.reload = b.load
	b.deps = b.dialogs()
	b.GetTable().SetModel(b.model)
	b.GetTable().SetSortCol(colOrdinal, true)
	b.GetTable().SetEnterFn(b.enter)

	return nil
}

// Start loads the annotated file, asking for a path first when the view was opened bare.
func (b *Blame) Start() {
	b.ResourceViewer.Start()
	b.load()
}

func (b *Blame) bindKeys(aa *ui.KeyActions) {
	aa.Bulk(ui.KeyMap{
		tcell.KeyEnter: ui.NewKeyAction("View Commit", b.commitCmd, true),
	})
}

func (b *Blame) commitCmd(evt *tcell.EventKey) *tcell.EventKey {
	if b.GetTable().CmdBuff().IsActive() {
		return evt
	}
	b.enter(b.App(), b.GetTable().GetModel(), blameCmd, b.GetTable().GetSelectedItem())

	return nil
}

// enter opens the patch of the commit that last touched the selected line.
func (b *Blame) enter(a *App, _ ui.Tabular, _ resource.GVR, id string) {
	sha, ok := b.shas[id]
	if !ok {
		return
	}
	openDiff(a, sha, "", false)
}

func (b *Blame) load() {
	if b.file == "" {
		name, typed := b.askName("Blame file", "path")
		if !typed {
			return
		}
		b.file = name
	}
	rows, err := b.readRows()
	if err != nil {
		b.App().Flash().Err(err)
		return
	}
	data, err := gitTableData(blameCmd, b.path, ordinalHeader(render.Blame{}.Header("")), blamePayloads(rows), &render.Blame{})
	if err != nil {
		b.App().Flash().Err(err)
		return
	}
	b.shas = make(map[string]string, len(rows))
	for _, row := range rows {
		b.shas[strconv.Itoa(row.LineNo)] = row.SHA
	}
	b.GetTable().Extras = titleExtras(titleRev, b.rev, b.file, "")
	paint(b.GetTable(), b.model, data)
}

func (b *Blame) readRows() ([]gitpipe.BlameRow, error) {
	path, err := b.worktree()
	if err != nil {
		return nil, err
	}
	rows, err := gitpipe.Blame(context.Background(), git.Repo{Path: path}, b.rev, b.file)
	if err != nil {
		return nil, fmt.Errorf("blame %s: %w", b.file, err)
	}

	return rows, nil
}

func blamePayloads(rows []gitpipe.BlameRow) []resource.Object {
	oo := make([]resource.Object, 0, len(rows))
	for _, row := range rows {
		oo = append(oo, render.BlameRes{
			LineNo: row.LineNo,
			SHA:    row.SHA,
			Author: row.Author,
			Date:   row.Date,
			Text:   row.Text,
		})
	}

	return oo
}
