// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"

	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/gitops"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/render"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/ui"
)

const branchesCmd resource.GVR = "git/branches"

// Task ranks order this view's menu and help column: working a branch out of the list, creating one, renaming it,
// pointing it at an upstream, then merging into it. Delete carries no rank because the danger cluster ends every listing.
const (
	branchesRankCheckout = iota + 1
	branchesRankRead
	branchesRankCreate
	branchesRankMove
	branchesRankRename
	branchesRankUpstream
	branchesRankSync
	branchesRankMerge
)

// Branches represents the local and remote branches of one worktree.
type Branches struct {
	ResourceViewer
	writeSeam

	model    *model.Table
	path     string
	loadPath string
	rows     []dao.BranchRow
	byName   map[string]dao.BranchRow
}

// NewBranches returns a new branches view.
func NewBranches(gvr resource.GVR) ResourceViewer {
	b := Branches{
		ResourceViewer: NewBrowser(gvr),
		model:          model.NewTable(gvr),
		byName:         make(map[string]dao.BranchRow, 16),
	}
	b.AddBindKeysFn(b.bindKeys)

	return &b
}

// Init initializes the view.
func (b *Branches) Init(ctx context.Context) error {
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

	return nil
}

// Start loads the branches of the worktree.
func (b *Branches) Start() {
	b.ResourceViewer.Start()
	b.load()
}

// bindKeys wires the branch actions.
func (b *Branches) bindKeys(aa *ui.KeyActions) {
	// Space checks the branch out here instead of marking it: checkout is this view's primary action. Enter shows the
	// whole row, which is where the clipped subject and the upstream walk stay readable.
	aa.Delete(ui.KeySpace, tcell.KeyEnter)
	aa.Bulk(ui.KeyMap{
		ui.KeySpace:    keyActionTask(branchesRankCheckout, "Checkout", b.checkoutCmd),
		tcell.KeyEnter: keyActionTask(branchesRankRead, "Expand (full row)", b.expandCmd),
		ui.KeyN:        keyActionTask(branchesRankCreate, "New Branch", b.createCmd),
		ui.KeyShiftN:   keyActionTask(branchesRankMove, "Move Commits To New Branch", b.moveUnpushedCmd),
		ui.KeyU:        keyActionTask(branchesRankUpstream, "Set Upstream", b.upstreamCmd),
		ui.KeyP:        keyActionTask(branchesRankSync, "Pull", b.pullUpstreamCmd),
		ui.KeyShiftP:   keyActionTask(branchesRankSync, "Push", b.pushUpstreamCmd),
		ui.KeyShiftD:   keyActionDanger("Delete", b.deleteCmd),
		ui.KeyShiftM:   keyActionTask(branchesRankMerge, "Merge Into Current", b.mergeCmd),
		ui.KeyShiftR:   keyActionTask(branchesRankRename, "Rename", b.renameCmd),
	})
}

// expandCmd opens the selected branch in full: every field the row clips, upstream walk included.
func (b *Branches) expandCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := b.selected()
	if !ok {
		return nil
	}
	showRowText(b.App(), branchesCmd, row.Name, branchText(&row))

	return nil
}

// branchText lays out one branch row as the popup reads it, with the ahead/behind walk of its upstream.
func branchText(row *dao.BranchRow) []string {
	head := ""
	if row.Head {
		head = " (HEAD)"
	}
	lines := []string{
		"branch   " + row.Name + head,
		"section  " + string(row.Section),
		"commit   " + row.OID,
	}
	if row.Upstream == "" {
		lines = append(lines, "upstream (none)")
	} else {
		lines = append(lines,
			"upstream "+row.Upstream,
			fmt.Sprintf("ahead %d", row.Ahead),
			fmt.Sprintf("behind %d", row.Behind),
		)
	}

	return append(lines, "", row.Subject)
}

// mergeCmd offers the merge modes and merges the selected branch into the checked-out one.
func (b *Branches) mergeCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := b.selected()
	if !ok {
		return nil
	}
	menu := mergeMenu()
	b.chooseThen("Merge "+row.Name, mergeLabels(menu), func(index int, picked bool) {
		if !picked {
			return
		}
		b.write(func(ctx context.Context, ops *gitops.Ops) error {
			state, err := ops.Merge(ctx, row.Name, menu[index].mode)
			if err != nil {
				return err
			}
			b.reportOpState(gitops.StateMerge, state)

			return nil
		})
	})

	return nil
}

// checkoutCmd switches to the selected branch. A remote row goes through the same DWIM checkout the drill view uses,
// so a tracking branch is one keystroke away from either surface.
func (b *Branches) checkoutCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := b.selected()
	if !ok {
		return nil
	}
	if row.Section == dao.BranchSectionRemote {
		checkoutRemote(&b.writeSeam, row.Name)

		return nil
	}
	b.write(func(ctx context.Context, ops *gitops.Ops) error {
		_, err := ops.Checkout(ctx, row.Name)
		return err
	})

	return nil
}

// moveUnpushedCmd moves the checked-out branch's unpushed commits to a new branch, stacked on it or replayed onto main.
func (b *Branches) moveUnpushedCmd(*tcell.EventKey) *tcell.EventKey {
	current, ok := b.checkedOut()
	if !ok {
		b.App().Flash().Warn("Detached HEAD: check a branch out first")

		return nil
	}
	if current.Upstream == "" || current.Ahead == 0 {
		b.App().Flash().Warn("No unpushed commits to move")

		return nil
	}
	b.write(func(ctx context.Context, ops *gitops.Ops) error {
		index, picked := b.choose("Move commits to new branch", moveBaseOptions(current.Name))
		if !picked {
			return nil
		}
		name, typed := b.askName("New branch name", "name")
		if !typed {
			return nil
		}
		if _, err := ops.MoveUnpushedToBranch(ctx, name, moveBaseChoice(index)); err != nil {
			return err
		}
		b.onLoop(func() {
			b.app.Flash().Infof("Moved %d commits to %s", current.Ahead, name)
		})

		return nil
	})

	return nil
}

// checkedOut returns the local branch row the worktree stands on.
func (b *Branches) checkedOut() (dao.BranchRow, bool) {
	for _, row := range b.rows {
		if row.Section == dao.BranchSectionLocal && row.Head {
			return row, true
		}
	}

	return dao.BranchRow{}, false
}

func moveBaseOptions(current string) []string {
	return []string{
		"New branch stacked on current branch (" + current + ")",
		"New branch from main",
	}
}

func moveBaseChoice(index int) gitops.MoveBase {
	if index == 1 {
		return gitops.MoveBaseMain
	}

	return gitops.MoveBaseStacked
}

func (b *Branches) createCmd(*tcell.EventKey) *tcell.EventKey {
	b.write(func(ctx context.Context, ops *gitops.Ops) error {
		name, typed := b.askName("New branch", "name")
		if !typed {
			return nil
		}
		_, err := ops.CreateBranch(ctx, name, "")

		return err
	})

	return nil
}

func (b *Branches) deleteCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := b.selected()
	if !ok {
		return nil
	}
	switch row.Section {
	case dao.BranchSectionLocal:
		b.write(func(ctx context.Context, ops *gitops.Ops) error {
			_, err := ops.DeleteBranch(ctx, row.Name, false)
			return err
		})
	case dao.BranchSectionRemote:
		remote, branch, found := strings.Cut(row.Name, "/")
		if !found {
			b.App().Flash().Errf("%s: no remote named", row.Name)
			return nil
		}
		b.write(func(ctx context.Context, ops *gitops.Ops) error {
			_, err := ops.DeleteRemoteBranch(ctx, remote, branch)
			return err
		})
	default:
		b.App().Flash().Infof("%s is not a branch", row.Name)
	}

	return nil
}

func (b *Branches) renameCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := b.selected()
	if !ok {
		return nil
	}
	if row.Section != dao.BranchSectionLocal {
		b.App().Flash().Infof("%s is not a local branch; rename a local one", row.Name)
		return nil
	}
	b.write(func(ctx context.Context, ops *gitops.Ops) error {
		name, typed := b.askName("Rename branch", "new name")
		if !typed {
			return nil
		}
		_, err := ops.RenameBranch(ctx, row.Name, name)

		return err
	})

	return nil
}

func (b *Branches) upstreamCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := b.selected()
	if !ok {
		return nil
	}
	if row.Section != dao.BranchSectionLocal {
		b.App().Flash().Infof("%s is not a local branch; set the upstream of a local one", row.Name)
		return nil
	}
	options := b.remoteBranches()
	if len(options) == 0 {
		b.App().Flash().Warn("No remote branches to track")
		return nil
	}
	b.write(func(ctx context.Context, ops *gitops.Ops) error {
		index, picked := b.choose("Set upstream", options)
		if !picked {
			return nil
		}
		_, err := ops.SetUpstream(ctx, row.Name, options[index])

		return err
	})

	return nil
}

// mergeEntry is one row of the merge menu: the label the user picks and the mode it runs.
type mergeEntry struct {
	label string
	mode  gitops.MergeMode
}

// mergeMenu is the merge menu, fast-forward behavior included, which is why --ff-only sits next to --no-ff.
func mergeMenu() []mergeEntry {
	return []mergeEntry{
		{label: "merge", mode: gitops.MergeDefault},
		{label: "merge --squash", mode: gitops.MergeSquash},
		{label: "merge --no-ff", mode: gitops.MergeNoFF},
		{label: "merge --ff-only", mode: gitops.MergeFFOnly},
	}
}

func mergeLabels(menu []mergeEntry) []string {
	labels := make([]string, 0, len(menu))
	for _, entry := range menu {
		labels = append(labels, entry.label)
	}

	return labels
}

// remoteBranches names every remote branch in loader order, which is what the upstream picker offers.
func (b *Branches) remoteBranches() []string {
	names := make([]string, 0, len(b.rows))
	for _, row := range b.rows {
		if row.Section == dao.BranchSectionRemote {
			names = append(names, row.Name)
		}
	}

	return names
}

// selected returns the branch row under the cursor.
func (b *Branches) selected() (dao.BranchRow, bool) {
	row, ok := b.byName[b.GetTable().GetSelectedItem()]

	return row, ok
}

func (b *Branches) load() {
	rows, err := b.readRows()
	if err != nil {
		b.App().Flash().Err(err)
		return
	}
	dirty, err := dirtyCount(b.path)
	if err != nil {
		b.App().Flash().Err(err)
		return
	}
	events, err := branchEvents(rows)
	if err != nil {
		b.App().Flash().Err(err)
		return
	}
	b.keepRows(events, rows)
	b.GetTable().Extras = dirtyHeader(b.path, dirty, b.App().Config.G1t.IsNoIcons())
	b.model.Update(b.tableData(events))
	b.draw()
}

// keepRows remembers the loaded rows under the identity the renderer printed, which is what the key handlers resolve.
func (b *Branches) keepRows(events *model1.RowEvents, rows []dao.BranchRow) {
	b.rows = rows
	b.byName = make(map[string]dao.BranchRow, len(rows))
	for i, row := range rows {
		event, ok := events.At(i)
		if !ok {
			continue
		}
		b.byName[event.Row.ID] = row
	}
}

func (b *Branches) draw() {
	table, data := b.GetTable(), b.model.Peek()
	table.UpdateUI(table.Update(data, false), data)
}

func (b *Branches) readRows() ([]dao.BranchRow, error) {
	path, err := b.worktree()
	if err != nil {
		return nil, err
	}

	return loadBranchRows(context.Background(), path)
}

// loadBranchRows reads the branch rows of one worktree through the branches accessor.
func loadBranchRows(ctx context.Context, path string) ([]dao.BranchRow, error) {
	accessor, err := dao.AccessorFor(nil, branchesCmd)
	if err != nil {
		return nil, fmt.Errorf("branches accessor: %w", err)
	}
	oo, err := accessor.List(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", path, err)
	}

	rows := make([]dao.BranchRow, 0, len(oo))
	for _, o := range oo {
		row, ok := o.(dao.BranchRow)
		if !ok {
			return nil, fmt.Errorf("expected dao.BranchRow, but got %T", o)
		}
		rows = append(rows, row)
	}

	return rows, nil
}

func (b *Branches) tableData(events *model1.RowEvents) *model1.TableData {
	return branchTable(branchesCmd, b.path, events)
}

func branchHeader() model1.Header {
	return append(render.Branch{}.Header(""), model1.HeaderColumn{Name: colOrdinal, Attrs: model1.Attrs{Hide: true}})
}

// dirtyCount reports how many paths differ from HEAD, which is the number the header marker shows.
func dirtyCount(path string) (int, error) {
	accessor, err := dao.AccessorFor(nil, statusCmd)
	if err != nil {
		return 0, fmt.Errorf("status accessor: %w", err)
	}
	oo, err := accessor.List(context.Background(), path)
	if err != nil {
		return 0, fmt.Errorf("load %s: %w", path, err)
	}

	rows := make([]dao.StatusRow, 0, len(oo))
	for _, o := range oo {
		row, ok := o.(dao.StatusRow)
		if !ok {
			return 0, fmt.Errorf("expected dao.StatusRow, but got %T", o)
		}
		rows = append(rows, row)
	}

	return dao.DirtyCount(rows), nil
}

func branchEvents(rows []dao.BranchRow) (*model1.RowEvents, error) {
	oo := make([]resource.Object, 0, len(rows))
	for _, row := range rows {
		oo = append(oo, render.BranchRes{
			Section:  string(row.Section),
			Name:     row.Name,
			Upstream: row.Upstream,
			Ahead:    row.Ahead,
			Behind:   row.Behind,
			Head:     row.Head,
			Subject:  row.Subject,
		})
	}
	rendered := make(model1.Rows, len(oo))
	if err := model1.Hydrate("", oo, rendered, &render.Branch{}); err != nil {
		return nil, fmt.Errorf("render branches: %w", err)
	}
	ee := make([]model1.RowEvent, 0, len(rendered))
	for i, row := range rendered {
		row.Fields = append(row.Fields, fmt.Sprintf("%08d", i))
		ee = append(ee, model1.NewRowEvent(model1.EventAdd, row))
	}

	return model1.NewRowEventsWithEvts(ee...), nil
}
