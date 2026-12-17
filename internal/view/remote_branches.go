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
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/ui"
)

const remoteBranchesCmd resource.GVR = "git/remote-branches"

// Task ranks order this view's menu and help column: checking a branch out and reading it lead, then the remote's
// refresh and upstream pair, then the sync keys.
const (
	remoteBranchesRankCheckout = iota + 1
	remoteBranchesRankRead
	remoteBranchesRankFetch
	remoteBranchesRankUpstream
	remoteBranchesRankSync
)

// RemoteBranches represents the branches one remote carries, each with the divergence of the local branch tracking it.
type RemoteBranches struct {
	ResourceViewer
	writeSeam

	model    *model.Table
	path     string
	loadPath string
	remote   string
	byName   map[string]dao.BranchRow
}

// NewRemoteBranches returns a new remote branches view.
func NewRemoteBranches(gvr resource.GVR) ResourceViewer {
	r := RemoteBranches{
		ResourceViewer: NewBrowser(gvr),
		model:          model.NewTable(gvr),
		byName:         make(map[string]dao.BranchRow, 16),
	}
	r.AddBindKeysFn(r.bindKeys)

	return &r
}

// SetInstance points the view at one remote.
func (r *RemoteBranches) SetInstance(instance string) {
	r.remote = instance
}

// Init initializes the view.
func (r *RemoteBranches) Init(ctx context.Context) error {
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

// Start loads the branches of the remote.
func (r *RemoteBranches) Start() {
	r.ResourceViewer.Start()
	r.load()
}

// bindKeys wires the remote branch actions. Space checks the branch out into a local tracking branch instead of marking
// it, which is what lazygit's remote tab does and the reason a reader opens this view. Enter and x both open the whole
// row, which keeps the x the other clipping views use.
func (r *RemoteBranches) bindKeys(aa *ui.KeyActions) {
	aa.Delete(ui.KeySpace, tcell.KeyEnter)
	aa.Bulk(ui.KeyMap{
		ui.KeySpace:    keyActionTask(remoteBranchesRankCheckout, "Checkout", r.checkoutCmd),
		tcell.KeyEnter: keyActionTask(remoteBranchesRankRead, "Expand (full row)", r.expandCmd),
		ui.KeyX:        keyActionTask(remoteBranchesRankRead, "Expand (full row)", r.expandCmd),
		ui.KeyF:        keyActionTask(remoteBranchesRankFetch, "Fetch", r.fetchCmd),
		ui.KeyU:        keyActionTask(remoteBranchesRankUpstream, "Set Upstream", r.upstreamCmd),
		ui.KeyP:        keyActionTask(remoteBranchesRankSync, "Pull", r.pullUpstreamCmd),
		ui.KeyShiftP:   keyActionTask(remoteBranchesRankSync, "Push", r.pushUpstreamCmd),
		ui.KeyShiftD:   keyActionDanger("Prune", r.pruneCmd),
	})
}

// expandCmd opens the selected branch in full: the commit, the local twin that tracks it, and its divergence.
func (r *RemoteBranches) expandCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := r.selected()
	if !ok {
		return nil
	}
	showRowText(r.App(), remoteBranchesCmd, row.Name, drillBranchText(r.remote, &row))

	return nil
}

// drillBranchText lays out one remote branch row as the popup reads it.
func drillBranchText(remote string, row *dao.BranchRow) []string {
	twin := "local twin  (none)"
	if row.Upstream != "" {
		twin = fmt.Sprintf("local twin  %s (ahead %d, behind %d)", row.Upstream, row.Ahead, row.Behind)
	}
	lines := []string{
		"branch      " + remote + "/" + row.Name,
		"commit      " + row.OID,
		twin,
	}
	if row.Head {
		lines = append(lines, "checked out by the local twin")
	}

	return append(lines, "", row.Subject)
}

func (r *RemoteBranches) checkoutCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := r.selected()
	if !ok {
		return nil
	}
	checkoutRemote(&r.writeSeam, r.remote+"/"+row.Name)

	return nil
}

func (r *RemoteBranches) fetchCmd(*tcell.EventKey) *tcell.EventKey {
	fetchRemote(&r.writeSeam, r.remote)

	return nil
}

func (r *RemoteBranches) pruneCmd(*tcell.EventKey) *tcell.EventKey {
	pruneRemote(&r.writeSeam, r.remote)

	return nil
}

// upstreamCmd points the checked-out branch at the selected remote branch, which is how a branch that already exists
// locally starts tracking.
func (r *RemoteBranches) upstreamCmd(*tcell.EventKey) *tcell.EventKey {
	row, ok := r.selected()
	if !ok {
		return nil
	}
	current := headBranch(r.App())
	if current == "" {
		r.App().Flash().Warn("Detached HEAD: check a branch out first")
		return nil
	}
	r.write(func(ctx context.Context, ops *gitops.Ops) error {
		_, err := ops.SetUpstream(ctx, current, r.remote+"/"+row.Name)
		return err
	})

	return nil
}

// selected returns the branch row under the cursor.
func (r *RemoteBranches) selected() (dao.BranchRow, bool) {
	row, ok := r.byName[r.GetTable().GetSelectedItem()]

	return row, ok
}

func (r *RemoteBranches) load() {
	rows, err := r.readRows()
	if err != nil {
		r.App().Flash().Err(err)
		return
	}
	events, err := branchEvents(rows)
	if err != nil {
		r.App().Flash().Err(err)
		return
	}
	r.byName = indexRows(rows, func(row dao.BranchRow) string { return row.Name })
	r.GetTable().Extras = titleExtras(titleRepo, "", r.remote, "")
	paint(r.GetTable(), r.model, branchTable(remoteBranchesCmd, r.path, events))
}

func (r *RemoteBranches) readRows() ([]dao.BranchRow, error) {
	path, err := r.worktree()
	if err != nil {
		return nil, err
	}

	return readRows[dao.BranchRow](context.Background(), dao.NewGitRemoteBranches(r.remote), path)
}

func branchTable(gvr resource.GVR, ns string, events *model1.RowEvents) *model1.TableData {
	header := branchHeader()
	data := model1.NewTableDataWithRows(gvr, header, events)
	data.SetHeader(ns, header)

	return data
}
