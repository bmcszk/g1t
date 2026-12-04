// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"

	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/git"
	"github.com/bmcszk/g1t/internal/gitops"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/render"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/ui"
	"github.com/bmcszk/g1t/internal/ui/dialog"
)

const (
	statusCmd resource.GVR = "git/status"

	statusDirtyMarker = "●"
)

// Status represents one worktree's staged, unstaged, and untracked changes.
type Status struct {
	ResourceViewer

	model    *model.Table
	path     string
	loadPath string
	rows     map[string]dao.StatusRow
	deps     gitops.Deps
	ops      *gitops.Ops
}

// NewStatus returns a new status view.
func NewStatus(gvr resource.GVR) ResourceViewer {
	s := Status{
		ResourceViewer: NewBrowser(gvr),
		model:          model.NewTable(gvr),
		rows:           make(map[string]dao.StatusRow, 16),
	}
	s.AddBindKeysFn(s.bindKeys)

	return &s
}

// Init initializes the view.
func (s *Status) Init(ctx context.Context) error {
	if err := s.ResourceViewer.Init(ctx); err != nil {
		return err
	}
	s.loadPath = s.App().Config.ActiveNamespace()
	s.path = s.loadPath
	s.deps = s.dialogs()
	s.GetTable().SetModel(s.model)
	s.GetTable().SetSortCol(colOrdinal, true)

	return nil
}

// Start loads the changes of the worktree.
func (s *Status) Start() {
	s.ResourceViewer.Start()
	s.load()
}

func (s *Status) bindKeys(aa *ui.KeyActions) {
	// Space stages the selected path here instead of marking it: staging is this view's primary action.
	aa.Delete(ui.KeySpace)
	aa.Bulk(ui.KeyMap{
		ui.KeySpace:  ui.NewKeyAction("Stage/Unstage", s.toggleStageCmd, true),
		ui.KeyU:      ui.NewKeyAction("Stage/Unstage", s.toggleStageCmd, true),
		ui.KeyA:      ui.NewKeyAction("Stage All", s.stageAllCmd, true),
		ui.KeyD:      ui.NewKeyAction("Discard", s.discardCmd, true),
		ui.KeyC:      ui.NewKeyAction("Commit", s.commitCmd, true),
		ui.KeyShiftA: ui.NewKeyAction("Amend", s.amendCmd, true),
		ui.KeyS:      ui.NewKeyAction("Stash", s.stashCmd, true),
	})
}

func (s *Status) toggleStageCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := s.selected()
	if !ok {
		return nil
	}
	if row.Section == dao.StatusSectionStaged {
		s.write(func(ctx context.Context, ops *gitops.Ops) error {
			_, err := ops.Unstage(ctx, row.Path)
			return err
		})
		return nil
	}
	s.stage(row.Path)

	return nil
}

func (s *Status) stageAllCmd(*tcell.EventKey) *tcell.EventKey {
	paths := s.unstagedPaths()
	if len(paths) == 0 {
		s.App().Flash().Info("Nothing to stage")
		return nil
	}
	s.stage(paths...)

	return nil
}

func (s *Status) discardCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := s.selected()
	if !ok {
		return nil
	}
	s.write(func(ctx context.Context, ops *gitops.Ops) error {
		return discard(ctx, ops, row)
	})

	return nil
}

func (s *Status) commitCmd(*tcell.EventKey) *tcell.EventKey {
	s.commit(func(ctx context.Context, ops *gitops.Ops) (gitops.OpRecord, error) {
		return ops.Commit(ctx, "")
	})

	return nil
}

func (s *Status) amendCmd(*tcell.EventKey) *tcell.EventKey {
	s.commit(func(ctx context.Context, ops *gitops.Ops) (gitops.OpRecord, error) {
		return ops.Amend(ctx, "")
	})

	return nil
}

func (s *Status) stashCmd(*tcell.EventKey) *tcell.EventKey {
	s.write(func(ctx context.Context, ops *gitops.Ops) error {
		_, err := ops.StashPush(ctx, "")
		return err
	})

	return nil
}

func (s *Status) stage(paths ...string) {
	s.write(func(ctx context.Context, ops *gitops.Ops) error {
		_, err := ops.Stage(ctx, paths...)
		return err
	})
}

func (s *Status) commit(run func(context.Context, *gitops.Ops) (gitops.OpRecord, error)) {
	s.write(func(ctx context.Context, ops *gitops.Ops) error {
		if _, err := run(ctx, ops); err != nil {
			return err
		}
		s.previewCommit(ctx)

		return nil
	})
}

// discard drops the worktree copy of an unstaged path, empties the index for a staged one, and deletes an untracked
// path only after the user typed its name back.
func discard(ctx context.Context, ops *gitops.Ops, row dao.StatusRow) error {
	switch row.Section {
	case dao.StatusSectionStaged:
		_, err := ops.Unstage(ctx, row.Path)
		return err
	case dao.StatusSectionUntracked:
		_, err := ops.DiscardUntracked(ctx, row.Path)
		return err
	default:
		_, err := ops.DiscardUnstaged(ctx, row.Path)
		return err
	}
}

// previewCommit shows the subject that just landed in the prompt buffer, so the commit stays readable after the
// editor closed.
func (s *Status) previewCommit(ctx context.Context) {
	out, err := git.Repo{Path: s.path}.Command("log", "-1", "--format=%s").Output(ctx)
	if err != nil {
		return
	}
	subject := strings.TrimSpace(string(out))
	s.onLoop(func() {
		s.App().CmdBuff().SetText(subject, "", true)
		s.App().CmdBuff().SetActive(true)
	})
}

// selected returns the row under the cursor; a path that sits in two sections yields two rows.
func (s *Status) selected() (dao.StatusRow, bool) {
	row, ok := s.rows[s.GetTable().GetSelectedItem()]

	return row, ok
}

// unstagedPaths names every change that staging would pick up, which is what stage-all hands to git.
func (s *Status) unstagedPaths() []string {
	paths := make([]string, 0, len(s.rows))
	for _, row := range s.rows {
		if row.Section != dao.StatusSectionStaged {
			paths = append(paths, row.Path)
		}
	}

	return paths
}

// write runs one write op off the event loop: the confirm, ack, and editor dialogs an op asks for are answered on the
// loop, so blocking there would freeze the view. Before the app runs, as in a test, the op runs inline.
func (s *Status) write(work func(context.Context, *gitops.Ops) error) {
	if !s.App().IsRunning() {
		s.runWrite(work)
		return
	}
	go s.runWrite(work)
}

func (s *Status) runWrite(work func(context.Context, *gitops.Ops) error) {
	err := s.apply(work)
	s.onLoop(s.load)
	if err != nil {
		s.App().Flash().Err(err)
	}
}

func (s *Status) apply(work func(context.Context, *gitops.Ops) error) error {
	ops, err := s.writeOps()
	if err != nil {
		return err
	}

	return work(context.Background(), ops)
}

// onLoop runs f on the event loop while the app runs, and inline before it, which is how the tests drive the view.
func (s *Status) onLoop(f func()) {
	if !s.App().IsRunning() {
		f()
		return
	}
	s.App().QueueUpdateDraw(f)
}

func (s *Status) load() {
	rows, err := s.readRows()
	if err != nil {
		s.App().Flash().Err(err)
		return
	}
	events, err := statusEvents(rows)
	if err != nil {
		s.App().Flash().Err(err)
		return
	}
	s.keepRows(events, rows)
	s.GetTable().Extras = dirtyHeader(s.path, dao.DirtyCount(rows))
	s.model.Update(s.tableData(events))
	s.draw()
}

// keepRows remembers the loaded rows under the identity the renderer printed, which is what the key handlers resolve.
func (s *Status) keepRows(events *model1.RowEvents, rows []dao.StatusRow) {
	s.rows = make(map[string]dao.StatusRow, len(rows))
	for i, row := range rows {
		event, ok := events.At(i)
		if !ok {
			continue
		}
		s.rows[event.Row.ID] = row
	}
}

func (s *Status) draw() {
	table, data := s.GetTable(), s.model.Peek()
	table.UpdateUI(table.Update(data, false), data)
}

func (s *Status) readRows() ([]dao.StatusRow, error) {
	path, err := worktreeOf(&s.path, s.loadPath)
	if err != nil {
		return nil, err
	}
	accessor, err := dao.AccessorFor(nil, statusCmd)
	if err != nil {
		return nil, fmt.Errorf("status accessor: %w", err)
	}
	oo, err := accessor.List(context.Background(), path)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", path, err)
	}

	rows := make([]dao.StatusRow, 0, len(oo))
	for _, o := range oo {
		row, ok := o.(dao.StatusRow)
		if !ok {
			return nil, fmt.Errorf("expected dao.StatusRow, but got %T", o)
		}
		rows = append(rows, row)
	}

	return rows, nil
}

func (s *Status) tableData(events *model1.RowEvents) *model1.TableData {
	header := statusHeader()
	data := model1.NewTableDataWithRows(statusCmd, header, events)
	data.SetHeader(s.path, header)

	return data
}

// statusHeader appends a hidden loader-order column: the table sorts rows, and sorting a visible column would break
// the staged, unstaged, untracked grouping the loader hands over.
func statusHeader() model1.Header {
	return append(render.Status{}.Header(""), model1.HeaderColumn{Name: colOrdinal, Attrs: model1.Attrs{Hide: true}})
}

// dirtyHeader marks the worktree path with the number of changed paths while the tree is dirty.
func dirtyHeader(path string, dirty int) string {
	if dirty == 0 {
		return path
	}

	return fmt.Sprintf("%s %s%d", path, statusDirtyMarker, dirty)
}

func statusEvents(rows []dao.StatusRow) (*model1.RowEvents, error) {
	oo := make([]resource.Object, 0, len(rows))
	for _, row := range rows {
		oo = append(oo, render.StatusRes{Path: row.Path, Section: string(row.Section), Code: row.Code})
	}
	rendered := make(model1.Rows, len(oo))
	if err := model1.Hydrate("", oo, rendered, render.Status{}); err != nil {
		return nil, fmt.Errorf("render status: %w", err)
	}
	ee := make([]model1.RowEvent, 0, len(rendered))
	for i, row := range rendered {
		row.Fields = append(row.Fields, fmt.Sprintf("%08d", i))
		ee = append(ee, model1.NewRowEvent(model1.EventAdd, row))
	}

	return model1.NewRowEventsWithEvts(ee...), nil
}

// dialogs wires the write layer's questions to the tview dialogs; tests replace the deps with fakes.
func (s *Status) dialogs() gitops.Deps {
	return gitops.Deps{
		Confirm: s.confirm,
		Ack:     s.acknowledge,
		Editor:  s.edit,
	}
}

func (s *Status) writeOps() (*gitops.Ops, error) {
	if s.ops != nil {
		return s.ops, nil
	}
	path, err := worktreeOf(&s.path, s.loadPath)
	if err != nil {
		return nil, err
	}
	s.ops = gitops.New(git.Repo{Path: path}, s.deps)

	return s.ops, nil
}

// confirm asks on the event loop, because the write op that waits for the answer runs off it.
func (s *Status) confirm(title, body string) bool {
	answer := make(chan bool, 1)
	s.App().QueueUpdateDraw(func() {
		d := s.App().Styles.Dialog()
		dialog.ShowConfirm(&d, s.App().Content.Pages, title, body, reply(answer, true), reply(answer, false))
	})

	return <-answer
}

// acknowledge asks for the phrase to be typed back before a sharp-edged operation runs.
func (s *Status) acknowledge(title, body, phrase string) bool {
	answer := make(chan bool, 1)
	s.App().QueueUpdateDraw(func() {
		dialog.ShowConfirmAck(s.App().App, s.App().Content.Pages, phrase, true, title, body, reply(answer, true), reply(answer, false))
	})

	return <-answer
}

// reply records the first answer only: the dialogs call their accept and cancel callbacks together.
func reply(answer chan<- bool, value bool) func() {
	return func() {
		select {
		case answer <- value:
		default:
		}
	}
}

// edit hands the terminal to the editor git resolved and comes back once the user closed it.
func (s *Status) edit(path string) error {
	ops, err := s.writeOps()
	if err != nil {
		return err
	}
	editor, err := ops.DefaultEditor(context.Background())
	if err != nil {
		return err
	}
	var editErr error
	s.App().Halt()
	defer s.App().Resume()
	s.App().Suspend(func() { editErr = editor(path) })

	return editErr
}
