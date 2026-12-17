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
	"github.com/bmcszk/g1t/internal/icons"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/render"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/ui"
)

const (
	statusCmd resource.GVR = "git/status"

	// conflictPreview caps one picker row, which the selection dialog draws on a single line.
	conflictPreview = 40
)

// Task ranks order this view's menu and help column: the staging family first, then the writes that follow it, then the
// conflict and op entries, and the read key last. Discard and Amend carry no rank because the danger cluster ends every
// listing.
const (
	statusRankStage = iota + 1
	statusRankStageAll
	statusRankCommit
	statusRankSync
	statusRankStash
	statusRankResolve
	statusRankOpMenu
	statusRankRead
)

// Status represents one worktree's staged, unstaged, and untracked changes.
type Status struct {
	ResourceViewer
	writeSeam

	model    *model.Table
	path     string
	loadPath string
	rows     map[string]dao.StatusRow
	state    gitops.OpState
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
	s.loadPath = s.App().RepoPath()
	s.path = s.loadPath
	s.app = s.App()
	s.worktree = func() (string, error) { return worktreeOf(s.App(), &s.path, s.loadPath) }
	s.reload = s.load
	s.deps = s.dialogs()
	s.GetTable().SetModel(s.model)
	s.GetTable().SetEnvFn(s.statusEnv)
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
		ui.KeySpace:    keyActionTask(statusRankStage, "Stage/Unstage", s.toggleStageCmd),
		ui.KeyU:        keyActionTask(statusRankStage, "Stage/Unstage", s.toggleStageCmd),
		ui.KeyA:        keyActionTask(statusRankStageAll, "Stage All", s.stageAllCmd),
		ui.KeyC:        keyActionTask(statusRankCommit, "Commit", s.commitCmd),
		ui.KeyP:        keyActionTask(statusRankSync, "Pull", s.pullUpstreamCmd),
		ui.KeyShiftP:   keyActionTask(statusRankSync, "Push", s.pushUpstreamCmd),
		ui.KeyS:        keyActionTask(statusRankStash, "Stash", s.stashCmd),
		ui.KeyM:        keyActionTask(statusRankOpMenu, "Merge/Rebase Menu", s.opMenuCmd),
		ui.KeyR:        keyActionTask(statusRankResolve, "Resolve Conflicts", s.resolveCmd),
		ui.KeyShiftD:   keyActionDanger("Discard", s.discardCmd),
		ui.KeyShiftE:   keyActionDanger("Amend", s.amendCmd),
		ui.KeyShiftR:   keyActionTask(statusRankResolve, "Undo Resolution", s.undoResolveCmd),
		tcell.KeyEnter: keyActionTask(statusRankRead, "View Diff (full path)", s.diffCmd),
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

// diffCmd opens the patch of the selected path, on the side its row sits on.
func (s *Status) diffCmd(*tcell.EventKey) *tcell.EventKey {
	if gitJump(s.GetTable()) {
		return nil
	}
	row, ok := s.selected()
	if !ok {
		return nil
	}
	openDiff(s.App(), "", row.Path, row.Section == dao.StatusSectionStaged)

	return nil
}

// opMenuCmd offers the steps the operation in progress accepts, and runs the one the user picks.
func (s *Status) opMenuCmd(*tcell.EventKey) *tcell.EventKey {
	kind := s.state.Kind
	if kind == gitops.StateIdle {
		s.App().Flash().Warn("No merge, rebase, or cherry-pick in progress")

		return nil
	}
	s.chooseThen(string(kind)+" in progress", gitops.Labels(kind), func(index int, picked bool) {
		s.runStep(gitops.Steps(kind)[index], picked)
	})

	return nil
}

// runStep runs the picked menu command through the write seam, which reloads the view once git returned.
func (s *Status) runStep(step gitops.OpStep, picked bool) {
	if !picked {
		return
	}
	s.write(func(ctx context.Context, ops *gitops.Ops) error {
		return ops.RunStep(ctx, step)
	})
}

// resolveCmd asks one side per marker block of the selected path and stages the result.
func (s *Status) resolveCmd(*tcell.EventKey) *tcell.EventKey {
	path, ok := s.selectedPath()
	if !ok {
		return nil
	}
	blocks, err := s.conflictBlocks(path)
	if err != nil {
		s.App().Flash().Err(err)
		return nil
	}
	s.pickBlock(path, blocks, nil)

	return nil
}

// pickBlock asks for one block at a time, because each answer belongs to the block the user is looking at.
func (s *Status) pickBlock(path string, blocks []gitops.ConflictBlock, sides []gitops.ConflictSide) {
	if len(sides) == len(blocks) {
		s.applyResolution(path, sides)
		return
	}
	block := blocks[len(sides)]
	title := fmt.Sprintf("%s block %d/%d", path, len(sides)+1, len(blocks))
	s.chooseThen(title, sideOptions(block), func(index int, picked bool) {
		if !picked {
			return
		}
		s.pickBlock(path, blocks, append(sides, sideChoice(index)))
	})
}

func (s *Status) applyResolution(path string, sides []gitops.ConflictSide) {
	s.write(func(ctx context.Context, ops *gitops.Ops) error {
		return ops.ResolveConflict(ctx, path, sides)
	})
}

// undoResolveCmd puts git's marker blocks back, which is how a wrong pick is taken back.
func (s *Status) undoResolveCmd(*tcell.EventKey) *tcell.EventKey {
	path, ok := s.selectedPath()
	if !ok {
		return nil
	}
	s.write(func(ctx context.Context, ops *gitops.Ops) error {
		return ops.UndoResolveConflict(ctx, path)
	})

	return nil
}

func (s *Status) conflictBlocks(path string) ([]gitops.ConflictBlock, error) {
	ops, err := s.writeOps()
	if err != nil {
		return nil, err
	}

	return ops.ConflictBlocks(context.Background(), path)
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

// sideOptions lists the picker's rows for one block, each with a preview of the text it brings in.
func sideOptions(block gitops.ConflictBlock) []string {
	ours, theirs := previewLines(block.Ours), previewLines(block.Theirs)

	return []string{"ours: " + ours, "theirs: " + theirs, "both: " + ours + " + " + theirs}
}

// sideChoice maps a picker row onto its side, in the order sideOptions lists them.
func sideChoice(index int) gitops.ConflictSide {
	switch index {
	case 1:
		return gitops.SideTheirs
	case 2:
		return gitops.SideBoth
	default:
		return gitops.SideOurs
	}
}

// previewLines collapses one side onto a short single line, which is all a picker row can draw.
func previewLines(lines []string) string {
	text := strings.TrimSpace(strings.Join(lines, " "))
	if text == "" {
		return "(empty)"
	}
	if runes := []rune(text); len(runes) > conflictPreview {
		return string(runes[:conflictPreview]) + "…"
	}

	return text
}

// selectedPath is the path of the row under the cursor, which is what the resolver works on.
func (s *Status) selectedPath() (string, bool) {
	row, ok := s.selected()

	return row.Path, ok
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
	s.loadState()
	s.GetTable().Extras = s.header(dao.DirtyCount(rows))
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
	path, err := worktreeOf(s.App(), &s.path, s.loadPath)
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

// loadState reads the operation the worktree stands in, which the header banner and the menu both answer from.
func (s *Status) loadState() {
	path, err := s.worktree()
	if err != nil {
		return
	}
	state, open, err := gitops.New(git.Repo{Path: path}, s.deps).InProgress(context.Background())
	if err != nil || !open {
		s.state = gitops.OpState{}

		return
	}
	s.state = state
}

// header names the operation in progress with the steps that finish it, then the worktree and its change count. The
// banner leads because the title is cut at the right edge, and the operation is the part the user must not miss.
func (s *Status) header(dirty int) string {
	noIcons := s.App().Config.G1t.IsNoIcons()
	if s.state.Kind == gitops.StateIdle {
		return dirtyHeader(s.path, dirty, noIcons)
	}

	return fmt.Sprintf("%s %s %s: %s", icons.Glyph(icons.Warn, noIcons), strings.ToUpper(string(s.state.Kind)),
		strings.Join(gitops.Labels(s.state.Kind), " / "), dirtyHeader(s.path, dirty, noIcons))
}

// dirtyHeader marks the worktree path with the number of changed paths while the tree is dirty.
func dirtyHeader(path string, dirty int, noIcons bool) string {
	name := titleExtras(titleRepo, "", path, "")
	if dirty == 0 {
		return name
	}

	return fmt.Sprintf("%s %s%d", name, icons.Glyph(icons.Dirty, noIcons), dirty)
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
