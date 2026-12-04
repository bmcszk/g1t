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
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/render"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/ui"
)

const (
	commitCmd resource.GVR = "git/commits"

	commitCap = 300

	// colOrdinal is the hidden log-order column: the table sorts rows, and any real column would scramble the graph.
	colOrdinal = "ORDINAL"
)

// Commits represents the repository history view; it is the g1t home view.
type Commits struct {
	ResourceViewer

	model    *model.Table
	path     string
	loadPath string
	stopped  bool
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
	c.loadPath = c.App().Config.ActiveNamespace()
	c.path = c.loadPath
	c.GetTable().SetModel(c.model)
	c.GetTable().SetSortCol(colOrdinal, true)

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
		tcell.KeyEnter: ui.NewKeyAction("View Commit", c.enterCmd, true),
	})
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
	path, err := c.worktree()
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

// worktree resolves the repo root once, so a view started in a subdirectory still reads the whole history.
func (c *Commits) worktree() (string, error) {
	if c.path != c.loadPath {
		return c.path, nil
	}
	wd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("commits worktree: %w", err)
	}
	repo, err := git.OpenWorktree(context.Background(), wd)
	if err != nil {
		return "", fmt.Errorf("commits worktree: %w", err)
	}
	c.path = repo.Path

	return c.path, nil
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
