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

const stashesCmd resource.GVR = "git/stashes"

// Stashes represents the stash entries of one worktree.
type Stashes struct {
	ResourceViewer
	writeSeam

	model    *model.Table
	path     string
	loadPath string
	byRef    map[string]dao.StashRow
}

// NewStashes returns a new stashes view.
func NewStashes(gvr resource.GVR) ResourceViewer {
	s := Stashes{
		ResourceViewer: NewBrowser(gvr),
		model:          model.NewTable(gvr),
		byRef:          make(map[string]dao.StashRow, 8),
	}
	s.AddBindKeysFn(s.bindKeys)

	return &s
}

// Init initializes the view.
func (s *Stashes) Init(ctx context.Context) error {
	if err := s.ResourceViewer.Init(ctx); err != nil {
		return err
	}
	s.loadPath = s.App().RepoPath()
	s.path = s.loadPath
	s.app = s.App()
	s.worktree = func() (string, error) { return worktreeOf(s.App(), &s.path, s.loadPath) }
	s.reload = s.load
	s.deps = s.dialogs()
	s.GetTable().SetModel(s.model)
	s.GetTable().SetSortCol(colOrdinal, true)

	return nil
}

// Start loads the stash entries of the worktree.
func (s *Stashes) Start() {
	s.ResourceViewer.Start()
	s.load()
}

func (s *Stashes) bindKeys(aa *ui.KeyActions) {
	// Space applies the selected entry here instead of marking it: apply is this view's primary action. Enter shows
	// the whole row, which is where a clipped message stays readable.
	aa.Delete(ui.KeySpace, tcell.KeyEnter)
	aa.Bulk(ui.KeyMap{
		ui.KeySpace:    ui.NewKeyAction("Apply", s.applyCmd, true),
		tcell.KeyEnter: ui.NewKeyAction("Expand (full row)", s.expandCmd, true),
		ui.KeyG:        ui.NewKeyAction("Pop", s.popCmd, true),
		ui.KeyN:        ui.NewKeyAction("Branch", s.branchCmd, true),
		ui.KeyShiftD:   keyActionDanger("Drop", s.dropCmd),
	})
}

// expandCmd opens the selected stash entry in full.
func (s *Stashes) expandCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := s.selected()
	if !ok {
		return nil
	}
	showRowText(s.App(), stashesCmd, row.Ref, []string{
		"entry    " + row.Ref,
		"commit   " + row.OID,
		"date     " + row.Date.Format(time.RFC3339),
		"",
		row.Message,
	})

	return nil
}

func (s *Stashes) applyCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := s.selected()
	if !ok {
		return nil
	}
	s.write(func(ctx context.Context, ops *gitops.Ops) error {
		if !s.ask("Apply stash entry", "Apply "+row.Ref+"?") {
			return nil
		}
		_, err := ops.StashApply(ctx, row.Ref)

		return err
	})

	return nil
}

func (s *Stashes) popCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := s.selected()
	if !ok {
		return nil
	}
	s.write(func(ctx context.Context, ops *gitops.Ops) error {
		if !s.ask("Pop stash entry", "Pop "+row.Ref+"?") {
			return nil
		}
		_, err := ops.StashPop(ctx, row.Ref)

		return err
	})

	return nil
}

func (s *Stashes) dropCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := s.selected()
	if !ok {
		return nil
	}
	s.write(func(ctx context.Context, ops *gitops.Ops) error {
		_, err := ops.StashDrop(ctx, row.Ref)

		return err
	})

	return nil
}

func (s *Stashes) branchCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := s.selected()
	if !ok {
		return nil
	}
	s.write(func(ctx context.Context, ops *gitops.Ops) error {
		name, typed := s.askName("Branch from stash", "name")
		if !typed {
			return nil
		}
		_, err := ops.StashBranch(ctx, name, row.Ref)

		return err
	})

	return nil
}

// selected returns the stash row under the cursor.
func (s *Stashes) selected() (dao.StashRow, bool) {
	row, ok := s.byRef[s.GetTable().GetSelectedItem()]

	return row, ok
}

func (s *Stashes) load() {
	rows, err := s.readRows()
	if err != nil {
		s.App().Flash().Err(err)
		return
	}
	data, err := gitTableData(stashesCmd, s.path, ordinalHeader(render.Stash{}.Header("")), stashPayloads(rows), &render.Stash{})
	if err != nil {
		s.App().Flash().Err(err)
		return
	}
	s.byRef = indexRows(rows, func(row dao.StashRow) string { return row.Ref })
	s.GetTable().Extras = titleExtras(titleRepo, "", s.path, "")
	paint(s.GetTable(), s.model, data)
}

func (s *Stashes) readRows() ([]dao.StashRow, error) {
	path, err := s.worktree()
	if err != nil {
		return nil, err
	}

	return readAccessorRows[dao.StashRow](context.Background(), stashesCmd, path)
}

func stashPayloads(rows []dao.StashRow) []resource.Object {
	oo := make([]resource.Object, 0, len(rows))
	for _, row := range rows {
		oo = append(oo, render.StashRes{Ref: row.Ref, Date: row.Date, Message: row.Message})
	}

	return oo
}
