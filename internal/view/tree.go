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

const (
	treeCmd resource.GVR = "git/tree"

	treeKindDir = "tree"
)

// Tree represents one directory of a revision; enter browses a subdirectory or opens a file.
type Tree struct {
	ResourceViewer

	model    *model.Table
	path     string
	loadPath string
	rev      string
	dir      string
	byPath   map[string]dao.TreeRow
}

// NewTree returns a new tree view.
func NewTree(gvr resource.GVR) ResourceViewer {
	t := Tree{
		ResourceViewer: NewBrowser(gvr),
		model:          model.NewTable(gvr),
		byPath:         make(map[string]dao.TreeRow, 32),
	}
	t.AddBindKeysFn(t.bindKeys)

	return &t
}

// SetInstance points the view at a revision at its root, or at one directory inside it.
func (t *Tree) SetInstance(instance string) {
	rev, dir := splitRevDir(instance)
	t.rev, t.dir = treeRev(rev), dir
}

// Init initializes the view.
func (t *Tree) Init(ctx context.Context) error {
	if err := t.ResourceViewer.Init(ctx); err != nil {
		return err
	}
	t.loadPath = t.App().RepoPath()
	t.path = t.loadPath
	t.rev = treeRev(t.rev)
	t.GetTable().SetModel(t.model)
	t.GetTable().SetEnvFn(t.treeEnv)
	t.GetTable().SetSortCol(colOrdinal, true)
	t.GetTable().SetEnterFn(t.enter)

	return nil
}

// Start loads the directory.
func (t *Tree) Start() {
	t.ResourceViewer.Start()
	t.load()
}

func (t *Tree) bindKeys(aa *ui.KeyActions) {
	aa.Bulk(ui.KeyMap{
		tcell.KeyEnter: ui.NewKeyAction("Open (full path)", t.enterCmd, true),
	})
}

func (t *Tree) enterCmd(evt *tcell.EventKey) *tcell.EventKey {
	if t.GetTable().CmdBuff().IsActive() {
		return evt
	}
	t.enter(t.App(), t.GetTable().GetModel(), treeCmd, t.GetTable().GetSelectedItem())

	return nil
}

// enter browses a directory or opens a file at the same revision.
func (t *Tree) enter(_ *App, _ ui.Tabular, _ resource.GVR, id string) {
	row, ok := t.byPath[id]
	if !ok {
		return
	}
	if row.Kind == treeKindDir {
		openTree(t.App(), t.rev, row.Path)

		return
	}
	openBlob(t.App(), t.rev, row.Path)
}

func (t *Tree) load() {
	rows, err := t.readRows()
	if err != nil {
		t.App().Flash().Err(err)
		return
	}
	data, err := gitTableData(treeCmd, t.path, ordinalHeader(render.Tree{}.Header("")), treePayloads(rows), &render.Tree{})
	if err != nil {
		t.App().Flash().Err(err)
		return
	}
	t.byPath = indexRows(rows, func(row dao.TreeRow) string { return row.Path })
	t.GetTable().Extras = treeLabel(t.rev, t.dir)
	paint(t.GetTable(), t.model, data)
}

func (t *Tree) readRows() ([]dao.TreeRow, error) {
	path, err := worktreeOf(t.App(), &t.path, t.loadPath)
	if err != nil {
		return nil, err
	}
	return readRows[dao.TreeRow](context.Background(), dao.NewGitTree(t.rev, t.dir), path)
}

func treePayloads(rows []dao.TreeRow) []resource.Object {
	oo := make([]resource.Object, 0, len(rows))
	for _, row := range rows {
		oo = append(oo, render.TreeRes{Name: row.Name, Path: row.Path, Kind: row.Kind, Size: row.Size})
	}

	return oo
}

func treeRev(rev string) string {
	if rev == "" {
		return headRef
	}

	return rev
}

func treeLabel(rev, dir string) string {
	if dir == "" {
		return rev
	}

	return rev + ":" + dir
}
