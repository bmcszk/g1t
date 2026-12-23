// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"fmt"
	"os"

	"github.com/gdamore/tcell/v2"

	"github.com/bmcszk/g1t/internal/config"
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

	// minCommitViewport is the narrowest drawable width a layout plans against; below it the component still sits on
	// tview's default unlaid rect, which carries no viewport decision.
	minCommitViewport = 20

	// commitDrawGutter is the border cells tview reserves inside the table's inner rect when it lays columns out.
	commitDrawGutter = 2

	// Commit column names the layout planner keys on, matching render's default header.
	colCommit  = "COMMIT"
	colSubject = "SUBJECT"
	colGraph   = "GRAPH"
	colRefs    = "REFS"
	colAuthor  = "AUTHOR"
	colDate    = "DATE"
)

// Task ranks order this view's menu and help column: what reads the history leads, then the copy pair, then the
// upstream sync pair, then the load control. The rebase family carries no rank of its own because the danger cluster
// ends every listing.
const (
	commitsRankRead = iota + 1
	commitsRankCopy
	commitsRankPaste
	commitsRankSync
	commitsRankLoad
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
	renderer       *render.Commit
	page           []render.CommitRes
	byID           map[string]render.CommitRes
	raw            map[string]model1.Fields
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
	c.GetTable().SetEnvFn(c.commitsEnv)
	c.GetTable().SetSortCol(colOrdinal, true)
	c.GetTable().SetDecorateFn(c.planCommitColumns)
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
		ui.KeyZ:        keyActionTask(commitsRankLoad, "Stop Loading", c.stopLoadCmd),
		ui.KeyT:        keyActionTask(commitsRankRead, "View Tree", c.treeCmd),
		ui.KeyShiftC:   keyActionTask(commitsRankCopy, "Copy For Cherry-pick", c.cherryCopyCmd),
		ui.KeyShiftV:   keyActionTask(commitsRankPaste, "Cherry-pick Paste", c.cherryPasteCmd),
		ui.KeyP:        keyActionTask(commitsRankSync, "Pull", c.pullUpstreamCmd),
		ui.KeyShiftP:   keyActionTask(commitsRankSync, "Push", c.pushUpstreamCmd),
		ui.KeyShiftD:   keyActionDanger("Rebase From Here", c.rebaseCmd),
		ui.KeyShiftF:   keyActionDanger("Autosquash From Here", c.autosquashCmd),
		ui.KeyShiftG:   keyActionDanger("Revert", c.revertCmd),
		ui.KeyShiftH:   keyActionDanger("Reset", c.resetMenuCmd),
		tcell.KeyEnter: keyActionTask(commitsRankRead, "View Commit (full message)", c.enterCmd),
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
		c.reportOpState(gitops.StateRebase, state)

		return nil
	})
}

// cherryCopyCmd copies the selection; the paste replays it in ancestry order.
func (c *Commits) cherryCopyCmd(*tcell.EventKey) *tcell.EventKey {
	shas := c.GetTable().GetSelectedItems()
	if len(shas) == 0 {
		c.App().Flash().Warn("No commit selected")
		return nil
	}
	c.App().SetCherryClip(shas)
	c.App().Flash().Infof("%d commits copied for cherry-pick...", len(shas))

	return nil
}

// cherryPasteCmd replays the copied commits onto the checked-out branch.
func (c *Commits) cherryPasteCmd(*tcell.EventKey) *tcell.EventKey {
	shas := c.App().CherryClip()
	if len(shas) == 0 {
		c.App().Flash().Warn("No commits copied: press Shift-C on the commits to copy them")
		return nil
	}
	c.App().Flash().Infof("Cherry-picking %d commits...", len(shas))
	c.write(func(ctx context.Context, ops *gitops.Ops) error {
		state, err := ops.CherryPick(ctx, shas)
		if err != nil {
			return err
		}
		c.reportOpState(gitops.StateCherryPick, state)

		return nil
	})

	return nil
}

// revertCmd applies the reverse patch of the selection, which is a single commit or every marked one.
func (c *Commits) revertCmd(*tcell.EventKey) *tcell.EventKey {
	shas := c.GetTable().GetSelectedItems()
	if len(shas) == 0 {
		c.App().Flash().Warn("No commit selected")
		return nil
	}
	c.write(func(ctx context.Context, ops *gitops.Ops) error {
		state, err := ops.Revert(ctx, shas)
		if err != nil {
			return err
		}
		c.reportOpState(gitops.StateRevert, state)

		return nil
	})

	return nil
}

// resetMenuCmd offers the reset modes; the selected commit is the revision every commit entry moves HEAD to.
func (c *Commits) resetMenuCmd(*tcell.EventKey) *tcell.EventKey {
	sha := c.GetTable().GetSelectedItem()
	if sha == "" {
		c.App().Flash().Warn("No commit selected")
		return nil
	}
	c.chooseThen("Reset to "+shortSHA(sha), resetOptions(), func(index int, picked bool) {
		if !picked {
			return
		}
		rev, mode := resetChoice(sha, index)
		c.write(func(ctx context.Context, ops *gitops.Ops) error {
			_, err := ops.Reset(ctx, rev, mode)

			return err
		})
	})

	return nil
}

// upstreamRef is the reset menu's upstream entry: git resolves it to the tracked remote branch, which one fetch moves.
const upstreamRef = "@{u}"

// resetOptions names the reset menu, which never offers a clean: resetting must not delete untracked work.
func resetOptions() []string {
	return []string{"soft", "mixed", "hard", "hard to " + upstreamRef}
}

// resetChoice maps a menu index onto the revision and mode; the last entry resets to the upstream, not to the commit.
func resetChoice(sha string, index int) (string, gitops.ResetMode) {
	switch index {
	case 0:
		return sha, gitops.ResetSoft
	case 1:
		return sha, gitops.ResetMixed
	case 2:
		return sha, gitops.ResetHard
	default:
		return upstreamRef, gitops.ResetHard
	}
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
	if gitJump(c.GetTable()) {
		return nil
	}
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
	lanes := c.App().Styles.Views().Graph.Lanes
	renderer := commitRenderer(page, lanes, c.GetTable().GetViewSetting())
	events, err := commitEvents(page, renderer)
	if err != nil {
		c.App().Flash().Err(err)
		return
	}
	c.renderer = renderer
	c.page = page
	c.byID = indexCommitPage(page)
	c.raw = rawFields(events)
	c.GetTable().SetColorerFn(renderer.ColorerFunc())
	c.GetTable().Extras = titleExtras(titleRepo, "", c.path, "")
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
	header := commitHeader(c.GetTable().GetViewSetting())
	data := model1.NewTableDataWithRows(commitCmd, header, events)
	data.SetHeader(c.path, header)

	return data
}

// commitHeader appends a hidden log-order column: the table sorts rows, and sorting a visible column would
// reorder the page away from `git log` and break the graph lanes drawn from it.
func commitHeader(vs *config.ViewSetting) model1.Header {
	r := render.NewCommit(nil)
	r.SetViewSetting(vs)

	return append(r.Header(""), model1.HeaderColumn{Name: colOrdinal, Attrs: model1.Attrs{Hide: true}})
}

// commitRenderer builds the page renderer with the skin's lane palette behind the graph column and the view's custom
// columns in front of it.
func commitRenderer(page []render.CommitRes, lanes config.Colors, vs *config.ViewSetting) *render.Commit {
	c := render.NewCommit(page)
	c.SetLanePalette(laneHexes(lanes))
	c.SetViewSetting(vs)

	return c
}

// laneHexes converts a skin's lane colors to the tview tags the graph column carries.
func laneHexes(lanes config.Colors) []string {
	hexes := make([]string, 0, len(lanes))
	for _, lane := range lanes {
		hexes = append(hexes, lane.String())
	}

	return hexes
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

func commitEvents(page []render.CommitRes, renderer *render.Commit) (*model1.RowEvents, error) {
	oo := make([]resource.Object, 0, len(page))
	for _, res := range page {
		oo = append(oo, res)
	}
	rendered := make(model1.Rows, len(oo))
	if err := model1.Hydrate("", oo, rendered, renderer); err != nil {
		return nil, fmt.Errorf("render commits: %w", err)
	}
	ee := make([]model1.RowEvent, 0, len(rendered))
	for i, row := range rendered {
		row.Fields = append(row.Fields, fmt.Sprintf("%08d", i))
		ee = append(ee, model1.NewRowEvent(model1.EventAdd, row))
	}

	return model1.NewRowEventsWithEvts(ee...), nil
}

// indexCommitPage maps each commit identity to its payload for the refit render.
func indexCommitPage(page []render.CommitRes) map[string]render.CommitRes {
	byID := make(map[string]render.CommitRes, len(page))
	for _, res := range page {
		byID[res.SHA] = res
	}

	return byID
}

// rawFields snapshots the untruncated rendered row fields, which every refit plans from.
func rawFields(events *model1.RowEvents) map[string]model1.Fields {
	raw := make(map[string]model1.Fields, events.Len())
	events.Range(func(_ int, re model1.RowEvent) bool {
		raw[re.Row.ID] = append(model1.Fields(nil), re.Row.Fields...)

		return true
	})

	return raw
}

// planCommitColumns plans commits columns from the viewport width and projects each row to that plan so tview never
// silently drops a column or the inline ref labels at the end of the subject cell.
func (c *Commits) planCommitColumns(data *model1.TableData) {
	if c.renderer == nil || len(c.raw) == 0 {
		return
	}
	width := c.GetTable().InnerWidth() - commitDrawGutter
	if width < minCommitViewport {
		return
	}
	header := data.Header()
	plan := c.commitPlan(header, width)
	if plan.subjectWidth <= 0 {
		c.restoreRawRows(data, header)
		return
	}
	c.renderer.SetSubjectWidth(plan.subjectWidth, c.GetTable().EllipsisMark())
	rows := make(model1.Rows, 0, data.RowCount())
	for i := range data.RowCount() {
		re, ok := data.RowAt(i)
		if !ok {
			continue
		}
		fields, ok := c.plannedFields(re.Row, header, plan)
		if !ok {
			continue
		}
		rows = append(rows, model1.Row{ID: re.Row.ID, Age: re.Row.Age, Fields: fields})
	}
	data.ReplaceRows(rows)
}

func (c *Commits) restoreRawRows(data *model1.TableData, header model1.Header) {
	c.renderer.SetSubjectWidth(0, "")
	rows := make(model1.Rows, 0, data.RowCount())
	for i := range data.RowCount() {
		re, ok := data.RowAt(i)
		if !ok {
			continue
		}
		raw, ok := c.raw[re.Row.ID]
		if !ok || len(raw) < len(header) {
			continue
		}
		rows = append(rows, model1.Row{ID: re.Row.ID, Age: re.Row.Age, Fields: append(model1.Fields(nil), raw...)})
	}
	data.ReplaceRows(rows)
}

type commitColumnPlan struct {
	widths       map[string]int
	subjectWidth int
}

func (c *Commits) commitPlan(header model1.Header, viewport int) commitColumnPlan {
	plan := commitColumnPlan{widths: map[string]int{}}
	visible := visibleCommitColumns(header)
	if len(visible) == 0 {
		return plan
	}
	fixed, gaps := 0, len(visible)-1
	hasSubject := false
	for _, i := range visible {
		name := header[i].Name
		if name == colSubject {
			hasSubject = true
			continue
		}
		width := c.columnDesiredWidth(header, i, name)
		plan.widths[name] = width
		fixed += width
	}
	if !hasSubject {
		return plan
	}
	subjectHeader := render.VisibleWidth(header[headerIndexOf(header, colSubject)].Name)
	if viewport-fixed-gaps < subjectHeader {
		return plan
	}
	plan.subjectWidth = viewport - fixed - gaps
	minimum := c.subjectReserve()
	plan.subjectWidth = tightenColumns(header, plan, plan.subjectWidth, minimum)

	return plan
}

func headerIndexOf(header model1.Header, name string) int {
	for i, h := range header {
		if h.Name == name {
			return i
		}
	}

	return 0
}

func visibleCommitColumns(header model1.Header) []int {
	cols := make([]int, 0, len(header))
	for i, h := range header {
		if h.Hide {
			continue
		}
		cols = append(cols, i)
	}

	return cols
}

func (c *Commits) columnDesiredWidth(header model1.Header, col int, name string) int {
	width := render.VisibleWidth(header[col].Name)
	for _, fields := range c.raw {
		if col < len(fields) {
			width = max(width, render.VisibleWidth(fields[col]))
		}
	}

	return min(width, commitColumnCap(name))
}

func commitColumnCap(name string) int {
	switch name {
	case colGraph:
		return 9
	case colCommit:
		return 12
	case colAuthor:
		return 12
	case colDate:
		return 16
	case colRefs:
		return 20
	default:
		return 16
	}
}

func (c *Commits) subjectReserve() int {
	labels := 0
	for _, res := range c.page {
		labels = max(labels, c.renderer.LabelWidth(res.Refs))
	}
	if labels == 0 {
		return 0
	}

	return labels + 3
}

func tightenColumns(header model1.Header, plan commitColumnPlan, width, minimum int) int {
	for _, name := range []string{colAuthor, colRefs} {
		if width >= minimum {
			break
		}
		idx, ok := header.IndexOf(name, true)
		if !ok {
			continue
		}
		floor := render.VisibleWidth(header[idx].Name)
		for plan.widths[name] > floor && width < minimum {
			plan.widths[name]--
			width++
		}
	}

	return width
}

func (c *Commits) plannedFields(row model1.Row, header model1.Header, plan commitColumnPlan) (model1.Fields, bool) {
	raw, ok := c.raw[row.ID]
	if !ok {
		return nil, false
	}
	res, ok := c.byID[row.ID]
	if !ok {
		return nil, false
	}
	fields, ok := c.renderFields(&res, raw, len(header))
	if !ok {
		return nil, false
	}

	return clipPlannedFields(fields, header, plan, c.GetTable().EllipsisMark()), true
}

func (c *Commits) renderFields(res *render.CommitRes, raw model1.Fields, size int) (model1.Fields, bool) {
	tmp := model1.NewRow(0)
	if err := c.renderer.Render(*res, "", &tmp); err != nil {
		return nil, false
	}
	fields := append(model1.Fields(nil), tmp.Fields...)
	if len(fields) < size {
		fields = append(fields, raw[len(fields):]...)
	}

	return fields, true
}

func clipPlannedFields(fields model1.Fields, header model1.Header, plan commitColumnPlan, marker string) model1.Fields {
	for i, h := range header {
		if h.Hide || i >= len(fields) {
			continue
		}
		width := plan.widths[h.Name]
		if h.Name == colSubject {
			width = plan.subjectWidth
		}
		if width > 0 {
			fields[i] = render.TruncateMarked(fields[i], width, marker)
		}
	}

	return fields
}
