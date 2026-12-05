// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"fmt"
	"os"

	"github.com/gdamore/tcell/v2"

	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/git"
	"github.com/bmcszk/g1t/internal/gitops"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/render"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/ui"
)

const (
	commitCmd resource.GVR = "git/commits"

	// sequenceEditorCmd is this binary's re-entry mode: git runs it as GIT_SEQUENCE_EDITOR with the todo path added.
	sequenceEditorCmd = "sequence-editor"

	commitCap = 300

	shortRevision = 7

	// colOrdinal is the hidden log-order column: the table sorts rows, and any real column would scramble the graph.
	colOrdinal = "ORDINAL"
)

// Commits represents the repository history view; it is the g1t home view.
type Commits struct {
	ResourceViewer
	writeSeam

	model          *model.Table
	path           string
	loadPath       string
	stopped        bool
	sequenceEditor string
}

// NewCommits returns a new commits view.
func NewCommits(gvr resource.GVR) ResourceViewer {
	c := Commits{
		ResourceViewer: NewBrowser(gvr),
		model:          model.NewTable(gvr),
	}
	c.AddBindKeysFn(c.bindKeys)

	return &c
}

// Init initializes the view.
func (c *Commits) Init(ctx context.Context) error {
	if err := c.ResourceViewer.Init(ctx); err != nil {
		return err
	}
	c.loadPath = c.App().RepoPath()
	c.path = c.loadPath
	c.GetTable().SetModel(c.model)
	c.GetTable().SetSortCol(colOrdinal, true)
	c.app = c.App()
	c.worktree = func() (string, error) { return worktreeOf(c.App(), &c.path, c.loadPath) }
	c.reload = c.load
	c.deps = c.dialogs()

	return nil
}

// Start loads the history unless loading was stopped.
func (c *Commits) Start() {
	c.ResourceViewer.Start()
	if !c.stopped {
		c.load()
	}
}

func (c *Commits) bindKeys(aa *ui.KeyActions) {
	aa.Bulk(ui.KeyMap{
		ui.KeyZ:        ui.NewKeyAction("Stop Loading", c.stopLoadCmd, true),
		ui.KeyT:        ui.NewKeyAction("View Tree", c.treeCmd, true),
		ui.KeyE:        ui.NewKeyAction("Rebase From Here", c.rebaseCmd, true),
		ui.KeyI:        ui.NewKeyAction("Rebase From Here", c.rebaseCmd, true),
		ui.KeyShiftS:   ui.NewKeyAction("Autosquash From Here", c.autosquashCmd, true),
		tcell.KeyEnter: ui.NewKeyAction("View Commit", c.enterCmd, true),
	})
}

func (c *Commits) rebaseCmd(*tcell.EventKey) *tcell.EventKey {
	c.rebase(gitops.RebaseOptions{})

	return nil
}

func (c *Commits) autosquashCmd(*tcell.EventKey) *tcell.EventKey {
	c.rebase(gitops.RebaseOptions{Autosquash: true})

	return nil
}

// rebase replays the commits above the selected one; the selected commit is the first todo step.
func (c *Commits) rebase(opts gitops.RebaseOptions) {
	base, ok := c.rebaseBase()
	if !ok {
		return
	}
	opts.SequenceEditor = c.sequenceEditorCommand()
	verb := "Rebasing"
	if opts.Autosquash {
		verb = "Autosquashing"
	}
	c.App().Flash().Infof("%s from %s...", verb, shortSHA(base))
	c.write(func(ctx context.Context, ops *gitops.Ops) error {
		state, err := ops.RebaseStart(ctx, base, opts)
		if err != nil {
			return err
		}
		c.reportState(state)

		return nil
	})
}

// reportState sends the user where the stopped operation can be finished: the status view, which owns the menu.
func (c *Commits) reportState(state gitops.OpState) {
	if state.Kind == gitops.StateIdle {
		c.App().Flash().Info("Rebase finished")

		return
	}
	c.onLoop(func() {
		c.App().Flash().Warnf("%s stopped: %s", state.Kind, state.Step)
		c.App().gotoResource(statusShortCmd, "", false, true)
	})
}

// shortSHA trims a revision to the length git prints in its own messages.
func shortSHA(sha string) string {
	if len(sha) <= shortRevision {
		return sha
	}

	return sha[:shortRevision]
}

// rebaseBase is the commit before the selected one; the root commit has no history under it to replay.
func (c *Commits) rebaseBase() (string, bool) {
	sha := c.GetTable().GetSelectedItem()
	if sha == "" {
		return "", false
	}
	base := sha + "^"
	if !c.hasCommit(base) {
		c.App().Flash().Warn("That commit has no parent: nothing to rebase onto")

		return "", false
	}

	return base, true
}

func (c *Commits) hasCommit(rev string) bool {
	path, err := c.worktree()
	if err != nil {
		return false
	}
	_, err = git.Repo{Path: path}.Command("rev-parse", "-q", "--verify", rev).Output(context.Background())

	return err == nil
}

// sequenceEditorCommand names the program git runs as its sequence editor: this very binary, in its re-entry mode,
// writing to the file git handed over.
func (c *Commits) sequenceEditorCommand() string {
	if c.sequenceEditor != "" {
		return c.sequenceEditor
	}
	self, err := os.Executable()
	if err != nil {
		c.App().Flash().Err(err)

		return ""
	}

	return fmt.Sprintf("%s %s", self, sequenceEditorCmd)
}

func (c *Commits) enterCmd(*tcell.EventKey) *tcell.EventKey {
	c.enter()

	return nil
}

// enter hands the selected commit to the diff seam; without a seam there is nothing to open yet.
func (c *Commits) enter() {
	sha := c.GetTable().GetSelectedItem()
	if sha == "" {
		return
	}
	if c.GetTable().enterFn == nil {
		c.App().Flash().Warn("No commit view is wired up yet")
		return
	}
	c.GetTable().enterFn(c.App(), c.GetTable().GetModel(), commitCmd, sha)
}

func (c *Commits) treeCmd(*tcell.EventKey) *tcell.EventKey {
	sha := c.GetTable().GetSelectedItem()
	if sha == "" {
		return nil
	}
	openTree(c.App(), sha, "")

	return nil
}

// stopLoadCmd pauses or resumes loading, the way tig's z stops background loading.
func (c *Commits) stopLoadCmd(*tcell.EventKey) *tcell.EventKey {
	c.stopped = !c.stopped
	if c.stopped {
		c.App().Flash().Info("History loading stopped. Press `z` to resume...")
		return nil
	}
	c.App().Flash().Info("History loading resumed...")
	c.load()

	return nil
}

func (c *Commits) load() {
	rows, err := c.readPage()
	if err != nil {
		c.App().Flash().Err(err)
		return
	}
	page := commitPage(rows)
	events, err := commitEvents(page)
	if err != nil {
		c.App().Flash().Err(err)
		return
	}
	c.GetTable().SetColorerFn(render.NewCommit(page).ColorerFunc())
	c.model.Update(c.tableData(events))
	c.draw()
}

// draw applies the loaded page to the table; Start runs on the event loop, so the draw stays synchronous here.
func (c *Commits) draw() {
	table, data := c.GetTable(), c.model.Peek()
	table.UpdateUI(table.Update(data, false), data)
}

func (c *Commits) readPage() ([]dao.CommitRow, error) {
	path, err := worktreeOf(c.App(), &c.path, c.loadPath)
	if err != nil {
		return nil, err
	}
	oo, err := dao.NewGitCommits(nil, commitCap).List(context.Background(), path)
	if err != nil {
		return nil, fmt.Errorf("load %s: %w", path, err)
	}

	rows := make([]dao.CommitRow, 0, len(oo))
	for _, o := range oo {
		row, ok := o.(dao.CommitRow)
		if !ok {
			return nil, fmt.Errorf("expected dao.CommitRow, but got %T", o)
		}
		rows = append(rows, row)
	}

	return rows, nil
}

func (c *Commits) tableData(events *model1.RowEvents) *model1.TableData {
	header := commitHeader()
	data := model1.NewTableDataWithRows(commitCmd, header, events)
	data.SetHeader(c.path, header)

	return data
}

// commitHeader appends a hidden log-order column: the table sorts rows, and sorting a visible column would
// reorder the page away from `git log` and break the graph lanes drawn from it.
func commitHeader() model1.Header {
	return append(render.NewCommit(nil).Header(""), model1.HeaderColumn{Name: colOrdinal, Attrs: model1.Attrs{Hide: true}})
}

func commitPage(rows []dao.CommitRow) []render.CommitRes {
	page := make([]render.CommitRes, 0, len(rows))
	for _, row := range rows {
		page = append(page, render.CommitRes{
			SHA:     row.SHA,
			Parents: row.Parents,
			Refs:    row.Refs,
			Author:  row.Author,
			Date:    row.Date,
			Subject: row.Subject,
		})
	}

	return page
}

func commitEvents(page []render.CommitRes) (*model1.RowEvents, error) {
	oo := make([]resource.Object, 0, len(page))
	for _, res := range page {
		oo = append(oo, res)
	}
	rendered := make(model1.Rows, len(oo))
	if err := model1.Hydrate("", oo, rendered, render.NewCommit(page)); err != nil {
		return nil, fmt.Errorf("render commits: %w", err)
	}
	ee := make([]model1.RowEvent, 0, len(rendered))
	for i, row := range rendered {
		row.Fields = append(row.Fields, fmt.Sprintf("%08d", i))
		ee = append(ee, model1.NewRowEvent(model1.EventAdd, row))
	}

	return model1.NewRowEventsWithEvts(ee...), nil
}
