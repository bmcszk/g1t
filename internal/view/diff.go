// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"

	"github.com/bmcszk/g1t/internal/git"
	"github.com/bmcszk/g1t/internal/gitpipe"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/render"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/ui"
)

const (
	diffCmd resource.GVR = "git/diff"

	diffChunk          = 500
	diffDefaultContext = 3

	diffStagedOpt = "staged"

	diffKindMessage = "message"
	diffKindStat    = "stat"

	diffFileHdrText = "diff --git "
)

var diffContextSteps = []int{-1, 1, 3, 5, 10, 20}

// Diff represents one commit's patch or one path's worktree patch, one patch line per row.
type Diff struct {
	ResourceViewer

	model    *model.Table
	path     string
	loadPath string

	rev    string
	file   string
	opts   gitpipe.DiffOpts
	toggle model.ViewerToggleOpts

	rows  []render.DiffRes
	hunks []string
}

// NewDiff returns a new diff view.
func NewDiff(gvr resource.GVR) ResourceViewer {
	d := Diff{
		ResourceViewer: NewBrowser(gvr),
		model:          model.NewTable(gvr),
		opts:           gitpipe.DiffOpts{Context: diffDefaultContext},
		toggle:         model.ViewerToggleOpts{},
	}
	d.AddBindKeysFn(d.bindKeys)

	return &d
}

// Init initializes the view.
func (d *Diff) Init(ctx context.Context) error {
	if err := d.ResourceViewer.Init(ctx); err != nil {
		return err
	}
	d.loadPath = d.App().Config.ActiveNamespace()
	d.path = d.loadPath
	d.GetTable().SetModel(d.model)
	d.GetTable().SetSortCol(colOrdinal, true)

	return nil
}

// Start loads the patch.
func (d *Diff) Start() {
	d.ResourceViewer.Start()
	d.load()
}

// bindKeys wires the hunk walk and the diff knobs; enter, space, and v stay free for the line staging slice.
func (d *Diff) bindKeys(aa *ui.KeyActions) {
	aa.Delete(tcell.KeyEnter, ui.KeySpace, ui.KeyV)
	aa.Bulk(ui.KeyMap{
		tcell.KeyLeft:      ui.NewKeyAction("Prev Hunk", d.prevHunkCmd, true),
		tcell.KeyRight:     ui.NewKeyAction("Next Hunk", d.nextHunkCmd, true),
		ui.KeyLeftBracket:  ui.NewKeyAction("Less Context", d.lessContextCmd, true),
		ui.KeyRightBracket: ui.NewKeyAction("More Context", d.moreContextCmd, true),
		ui.KeyW:            ui.NewKeyAction("Word Diff", d.wordDiffCmd, true),
		ui.KeyShiftW:       ui.NewKeyAction("Ignore Whitespace", d.ignoreSpaceCmd, true),
		ui.KeyT:            ui.NewKeyAction("Staged/Unstaged", d.stagedCmd, true),
	})
}

func (d *Diff) prevHunkCmd(*tcell.EventKey) *tcell.EventKey {
	d.selectHunk(-1)

	return nil
}

func (d *Diff) nextHunkCmd(*tcell.EventKey) *tcell.EventKey {
	d.selectHunk(1)

	return nil
}

func (d *Diff) lessContextCmd(*tcell.EventKey) *tcell.EventKey {
	d.opts.Context = stepContext(d.opts.Context, -1)
	d.load()

	return nil
}

func (d *Diff) moreContextCmd(*tcell.EventKey) *tcell.EventKey {
	d.opts.Context = stepContext(d.opts.Context, 1)
	d.load()

	return nil
}

func (d *Diff) wordDiffCmd(*tcell.EventKey) *tcell.EventKey {
	d.opts.WordDiff = !d.opts.WordDiff
	d.load()

	return nil
}

func (d *Diff) ignoreSpaceCmd(*tcell.EventKey) *tcell.EventKey {
	d.opts.IgnoreWS = !d.opts.IgnoreWS
	d.load()

	return nil
}

func (d *Diff) stagedCmd(*tcell.EventKey) *tcell.EventKey {
	if d.file == "" {
		d.App().Flash().Info("Only a worktree diff has a staged side")
		return nil
	}
	d.toggle[diffStagedOpt] = !d.toggle[diffStagedOpt]
	d.load()

	return nil
}

// selectHunk moves the cursor to the nearest hunk header step rows away; the edges hold instead of wrapping.
func (d *Diff) selectHunk(step int) {
	cursor := d.GetTable().GetSelectedRowIndex()
	target, found := -1, false
	for _, row := range d.hunkRows() {
		if step > 0 && row > cursor {
			target, found = row, true
			break
		}
		if step < 0 && row < cursor {
			target, found = row, true
		}
	}
	if !found {
		return
	}
	d.GetTable().Select(target, 0)
}

// hunkRows are the table rows holding a hunk header, in file order.
func (d *Diff) hunkRows() []int {
	hunks := make(map[string]struct{}, len(d.hunks))
	for _, id := range d.hunks {
		hunks[id] = struct{}{}
	}
	rows := make([]int, 0, len(hunks))
	for row := 1; row < d.GetTable().GetRowCount(); row++ {
		if id, ok := d.GetTable().GetCell(row, 0).GetReference().(string); ok {
			if _, isHunk := hunks[id]; isHunk {
				rows = append(rows, row)
			}
		}
	}

	return rows
}

// showCommit points the view at one commit's patch.
func (d *Diff) showCommit(rev string) {
	d.show(rev, "", false)
}

// showFile points the view at one path's worktree patch, on the side the status row came from.
func (d *Diff) showFile(path string, staged bool) {
	d.show("", path, staged)
}

func (d *Diff) show(rev, file string, staged bool) {
	d.rev, d.file = rev, file
	d.toggle[diffStagedOpt] = staged
}

// enterCommitDiff opens the patch of the commit the enter key landed on.
func enterCommitDiff(a *App, _ ui.Tabular, _ resource.GVR, rev string) {
	openDiff(a, rev, "", false)
}

// openDiff pushes one diff view onto the stack: a commit's patch or one path's worktree patch.
func openDiff(a *App, rev, file string, staged bool) {
	d, ok := NewDiff(diffCmd).(*Diff)
	if !ok {
		return
	}
	d.show(rev, file, staged)
	if err := a.inject(d, false); err != nil {
		a.Flash().Err(err)
	}
}

// load re-reads the patch off the event loop and paints it in chunks, so a big diff never freezes the view.
func (d *Diff) load() {
	d.rows, d.hunks = nil, nil
	if !d.App().IsRunning() {
		d.read()
		return
	}
	go d.read()
}

func (d *Diff) read() {
	rows, err := d.readRows()
	if err != nil {
		onEventLoop(d.App(), func() { d.App().Flash().Err(err) })
		return
	}
	if len(rows) == 0 {
		onEventLoop(d.App(), func() {
			d.appendRows(nil)
			d.App().Flash().Infof("No diff for %s", d.subject())
		})
		return
	}
	d.paint(rows)
}

// paint puts the first chunk of rows on screen at once and appends the rest one chunk per draw.
func (d *Diff) paint(rows []render.DiffRes) {
	for start := 0; start < len(rows); start += diffChunk {
		chunk := rows[start:min(start+diffChunk, len(rows))]
		onEventLoop(d.App(), func() { d.appendRows(chunk) })
	}
}

func (d *Diff) appendRows(chunk []render.DiffRes) {
	d.rows = append(d.rows, chunk...)
	d.hunks = append(d.hunks, hunkIDs(chunk)...)
	d.draw()
}

func (d *Diff) draw() {
	data, err := d.tableData()
	if err != nil {
		d.App().Flash().Err(err)
		return
	}
	table := d.GetTable()
	table.SetColorerFn(render.NewDiff(diffKinds(d.rows)).ColorerFunc())
	table.Extras = d.subject()
	table.UpdateUI(table.Update(data, false), data)
}

func (d *Diff) subject() string {
	if d.file != "" {
		return fmt.Sprintf("%s (%s)", d.file, d.side())
	}

	if len(d.rev) <= 7 {
		return d.rev
	}

	return d.rev[:7]
}

func (d *Diff) side() string {
	if d.toggle[diffStagedOpt] {
		return "staged"
	}

	return "unstaged"
}

func (d *Diff) tableData() (*model1.TableData, error) {
	oo := make([]resource.Object, 0, len(d.rows))
	for _, res := range d.rows {
		oo = append(oo, res)
	}
	rendered := make(model1.Rows, len(oo))
	if err := model1.Hydrate("", oo, rendered, render.NewDiff(nil)); err != nil {
		return nil, fmt.Errorf("render diff: %w", err)
	}
	ee := make([]model1.RowEvent, 0, len(rendered))
	for i, row := range rendered {
		row.Fields = append(row.Fields, fmt.Sprintf("%08d", i))
		ee = append(ee, model1.NewRowEvent(model1.EventAdd, row))
	}
	header := diffHeader()
	data := model1.NewTableDataWithRows(diffCmd, header, model1.NewRowEventsWithEvts(ee...))
	data.SetHeader(d.path, header)

	return data, nil
}

// diffHeader appends a hidden load-order column: the table sorts rows, and any visible sort would scramble the patch.
func diffHeader() model1.Header {
	return append(render.NewDiff(nil).Header(""), model1.HeaderColumn{Name: colOrdinal, Attrs: model1.Attrs{Hide: true}})
}

func (d *Diff) readRows() ([]render.DiffRes, error) {
	if d.rev != "" {
		return d.commitRows(context.Background())
	}

	return d.fileRows(context.Background())
}

// commitRows lays a commit out the way `git show --stat` does: the message, the diffstat, then the patch.
func (d *Diff) commitRows(ctx context.Context) ([]render.DiffRes, error) {
	repo, err := d.repo()
	if err != nil {
		return nil, err
	}
	show, err := gitpipe.ShowCommit(ctx, repo, d.rev)
	if err != nil {
		return nil, fmt.Errorf("show %s: %w", d.rev, err)
	}
	lines, err := gitpipe.DiffCommit(ctx, repo, d.rev, d.opts)
	if err != nil {
		return nil, fmt.Errorf("diff %s: %w", d.rev, err)
	}

	return append(showRows(&show), patchRows(lines)...), nil
}

func (d *Diff) fileRows(ctx context.Context) ([]render.DiffRes, error) {
	repo, err := d.repo()
	if err != nil {
		return nil, err
	}
	lines, err := d.worktreeLines(ctx, repo)
	if err != nil {
		return nil, err
	}

	return patchRows(blockOf(lines, d.file)), nil
}

// worktreeLines reads the whole worktree patch: gitpipe's staged and worktree sources take no path, so the view keeps
// the block it selected.
func (d *Diff) worktreeLines(ctx context.Context, repo git.Repo) ([]gitpipe.DiffLine, error) {
	if d.toggle[diffStagedOpt] {
		lines, err := gitpipe.DiffStaged(ctx, repo, d.opts)
		if err != nil {
			return nil, fmt.Errorf("staged diff: %w", err)
		}

		return lines, nil
	}
	lines, err := gitpipe.DiffWorktree(ctx, repo, d.opts)
	if err != nil {
		return nil, fmt.Errorf("worktree diff: %w", err)
	}

	return lines, nil
}

func (d *Diff) repo() (git.Repo, error) {
	path, err := worktreeOf(&d.path, d.loadPath)
	if err != nil {
		return git.Repo{}, err
	}

	return git.Repo{Path: path}, nil
}

// patchRows names each patch row after the file it belongs to and its diff-line ordinal inside that file's block.
func patchRows(lines []gitpipe.DiffLine) []render.DiffRes {
	rows := make([]render.DiffRes, 0, len(lines))
	file, lineNo := "", 0
	for _, line := range lines {
		if strings.HasPrefix(line.Text, diffFileHdrText) {
			file, lineNo = blockPath(line.Text), 0
		}
		lineNo++
		rows = append(rows, render.DiffRes{
			ID:   fmt.Sprintf("%s:%d", file, lineNo),
			Kind: line.Kind.String(),
			Old:  line.OldNo,
			New:  line.NewNo,
			Text: line.Raw(),
		})
	}

	return rows
}

// blockOf keeps the patch blocks that name one path.
func blockOf(lines []gitpipe.DiffLine, path string) []gitpipe.DiffLine {
	var kept []gitpipe.DiffLine
	keep := false
	for _, line := range lines {
		if strings.HasPrefix(line.Text, diffFileHdrText) {
			keep = blockPath(line.Text) == path
		}
		if keep {
			kept = append(kept, line)
		}
	}

	return kept
}

// blockPath reads the post-image path out of a `diff --git a/x b/x` header.
func blockPath(text string) string {
	_, after, ok := strings.Cut(strings.TrimPrefix(text, diffFileHdrText), " b/")
	if !ok {
		return strings.TrimPrefix(text, diffFileHdrText)
	}

	return after
}

// showRows renders the commit message, the diffstat rows, and their summary above the patch.
func showRows(show *gitpipe.Show) []render.DiffRes {
	rows := make([]render.DiffRes, 0, len(show.Message)+len(show.Stat)+1)
	for i, line := range show.Message {
		rows = append(rows, render.DiffRes{ID: fmt.Sprintf("message:%d", i+1), Kind: diffKindMessage, Text: line})
	}
	for _, stat := range show.Stat {
		rows = append(rows, render.DiffRes{ID: "stat:" + stat.Path, Kind: diffKindStat, Text: statText(stat)})
	}
	if len(show.Stat) > 0 {
		rows = append(rows, render.DiffRes{ID: "summary:1", Kind: diffKindStat, Text: summaryText(show.Summary)})
	}

	return rows
}

func statText(stat gitpipe.DiffStatRow) string {
	if stat.Binary {
		return stat.Path + " | binary"
	}

	return fmt.Sprintf("%s | +%d -%d", stat.Path, stat.Insertions, stat.Deletions)
}

func summaryText(summary gitpipe.StatSummary) string {
	return fmt.Sprintf("%d files changed, %d insertions(+), %d deletions(-)", summary.Files, summary.Insertions, summary.Deletions)
}

func hunkIDs(rows []render.DiffRes) []string {
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		if row.Kind == gitpipe.DiffHunkHdr.String() {
			ids = append(ids, row.ID)
		}
	}

	return ids
}

func diffKinds(rows []render.DiffRes) map[string]string {
	kinds := make(map[string]string, len(rows))
	for _, row := range rows {
		kinds[row.ID] = row.Kind
	}

	return kinds
}

// stepContext walks the context sizes one step, holding at both ends.
func stepContext(current, step int) int {
	index := 0
	for i, size := range diffContextSteps {
		if size == current {
			index = i
		}
	}

	return diffContextSteps[min(max(index+step, 0), len(diffContextSteps)-1)]
}
