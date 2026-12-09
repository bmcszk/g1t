// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/gdamore/tcell/v2"

	"github.com/bmcszk/g1t/internal/git"
	"github.com/bmcszk/g1t/internal/gitops"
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
	diffChunkMax       = 4000
	diffDefaultContext = 3

	diffStagedOpt = "staged"
	diffSideOpt   = "side"
	diffWrapOpt   = "wrap"

	// diffOldCol and diffNewCol are the number gutters the unified layout keeps left of the patch text.
	diffOldCol = 0
	diffNewCol = 1
	// diffUnifiedSeparators is the cells the three column unified layout spends between its columns.
	diffUnifiedSeparators = 2

	// diffSideTextCol and diffSideNewTextCol are the text columns of the two halves the side-by-side layout draws; the
	// column before each of them holds that half's own file's line numbers.
	diffSideTextCol    = 1
	diffSideNewTextCol = 3
	// diffSideOldNoCol and diffSideNewNoCol are the columns holding the two halves' line numbers.
	diffSideOldNoCol = 0
	diffSideNewNoCol = 2
	// diffSideSeparators is the cells the four column layout spends between its columns.
	diffSideSeparators = 3

	diffKindMessage = "message"
	diffKindStat    = "stat"

	diffFileHdrText = "diff --git "
)

// Task ranks order this view's menu and help column: the hunk walk, the context knob, then the staging family, then the
// display toggles. Prev and Next keep separate ranks because description order would print them backwards.
const (
	diffRankPrevHunk = iota + 1
	diffRankNextHunk
	diffRankContext
	diffRankStage
	diffRankHunkMode
	diffRankRangeSelect
	diffRankStaged
	diffRankDisplay
)

var diffContextSteps = []int{-1, 1, 3, 5, 10, 20}

// Diff represents one commit's patch or one path's worktree patch, one patch line per row. A row is also the unit of
// staging: space stages the picked rows, and SelectedLines is the contract the patch transformer consumes.
type Diff struct {
	ResourceViewer
	writeSeam

	model    *model.Table
	path     string
	loadPath string

	rev      string
	file     string
	opts     gitpipe.DiffOpts
	toggle   model.ViewerToggleOpts
	chunk    int
	lineMode bool

	rows    []render.DiffRes
	sides   []render.SideRes
	lines   []gitpipe.DiffLine
	hunks   []string
	pending []render.DiffRes
	gen     int

	pendingSides []render.SideRes
	sideKinds    map[string]render.SideKinds
	anchor       *rowAnchor
	paintedWrap  int
	paintedSide  sidePlan
}

// diffRequest is one immutable load: the event loop owns the view state, and the loader goroutine only reads this.
type diffRequest struct {
	rev    string
	file   string
	opts   gitpipe.DiffOpts
	staged bool
}

// diffLoad is one load's painted content: the unified rows the staging selection resolves against, the same patch laid
// out side by side, the kind each half of a paired row holds, and the patch lines themselves.
type diffLoad struct {
	rows  []render.DiffRes
	sides []render.SideRes
	kinds map[string]render.SideKinds
	lines []gitpipe.DiffLine
}

// rowAnchor is the cursor's place in the patch: which hunk of it the cursor stands in, and how many rows into that hunk
// it sits. A toggle renumbers every row and a word diff collapses a change's two rows into one, so a row index means
// nothing across one; the hunk and the distance into it are what every layout and both word modes keep.
type rowAnchor struct {
	hunk   int
	offset int
}

// NewDiff returns a new diff view.
func NewDiff(gvr resource.GVR) ResourceViewer {
	return newDiffView(gvr)
}

func newDiffView(gvr resource.GVR) *Diff {
	d := Diff{
		ResourceViewer: NewBrowser(gvr),
		model:          model.NewTable(gvr),
		opts:           gitpipe.DiffOpts{Context: diffDefaultContext},
		toggle:         model.ViewerToggleOpts{},
		chunk:          diffChunk,
	}
	d.AddBindKeysFn(d.bindKeys)

	return &d
}

// Init initializes the view.
func (d *Diff) Init(ctx context.Context) error {
	if err := d.ResourceViewer.Init(ctx); err != nil {
		return err
	}
	d.loadPath = d.App().RepoPath()
	d.path = d.loadPath
	d.app = d.App()
	d.worktree = func() (string, error) { return worktreeOf(d.App(), &d.path, d.loadPath) }
	d.reload = d.load
	d.deps = d.dialogs()
	d.GetTable().SetModel(d.model)
	d.GetTable().SetSortCol(colOrdinal, true)

	return nil
}

// Start loads the patch.
func (d *Diff) Start() {
	d.ResourceViewer.Start()
	d.load()
}

// bindKeys wires the hunk walk, the staging keys, and the diff knobs; enter stays free for the line-edit slice. The
// four staging bindings only hint where the patch has a worktree side, so a commit diff does not offer them.
func (d *Diff) bindKeys(aa *ui.KeyActions) {
	aa.Delete(tcell.KeyEnter, ui.KeySpace, ui.KeyV)
	aa.Bulk(ui.KeyMap{
		tcell.KeyLeft:      keyActionTask(diffRankPrevHunk, "Prev Hunk", d.prevHunkCmd),
		tcell.KeyRight:     keyActionTask(diffRankNextHunk, "Next Hunk", d.nextHunkCmd),
		ui.KeySpace:        keyActionTaskWhen(diffRankStage, "Stage/Unstage", d.stageCmd, d.stageable),
		ui.KeyV:            keyActionTaskWhen(diffRankRangeSelect, "Range Select", d.spanMarkCmd, d.stageable),
		ui.KeyA:            keyActionTaskWhen(diffRankHunkMode, "Hunk/Line Mode", d.toggleLineModeCmd, d.stageable),
		ui.KeyLeftBracket:  keyActionTask(diffRankContext, "Less Context", d.lessContextCmd),
		ui.KeyRightBracket: keyActionTask(diffRankContext, "More Context", d.moreContextCmd),
		ui.KeyW:            keyActionTask(diffRankDisplay, "Word Diff", d.wordDiffCmd),
		ui.KeyShiftW:       keyActionTask(diffRankDisplay, "Ignore Whitespace", d.ignoreSpaceCmd),
		ui.KeyT:            keyActionTaskWhen(diffRankStaged, "Staged/Unstaged", d.stagedCmd, d.stageable),
		ui.KeyS:            keyActionTask(diffRankDisplay, "Side-by-side", d.sideCmd),
		ui.KeyX:            keyActionTask(diffRankDisplay, "Expand (full line)", d.expandCmd),
		ui.KeyL:            keyActionTask(diffRankDisplay, "Wrap Lines", d.wrapCmd),
	})
}

// expandCmd opens the focused patch line in full, wrapped, so a line the viewport cuts stays readable. The line comes
// from the loaded patch, not from the drawn cell, which the clip may already have cut.
func (d *Diff) expandCmd(*tcell.EventKey) *tcell.EventKey {
	row := d.GetTable().GetSelectedRowIndex()
	id, ok := d.GetTable().GetRowID(row)
	if row <= 0 || !ok {
		return nil
	}
	for _, res := range d.rows {
		if res.ID == id {
			showRowText(d.App(), diffCmd, fmt.Sprintf("line %d", row), []string{res.Text})

			return nil
		}
	}

	return nil
}

// stageable reports whether this patch has a worktree side, which is what the staging keys write to.
func (d *Diff) stageable() bool {
	return d.file != ""
}

// spanMarkCmd extends the marks from the cursor to the nearest mark, which is what v does in lazygit.
func (d *Diff) spanMarkCmd(*tcell.EventKey) *tcell.EventKey {
	d.GetTable().SpanMark()
	d.GetTable().Refresh()

	return nil
}

// toggleLineModeCmd flips between picking whole hunks and picking single changed lines.
func (d *Diff) toggleLineModeCmd(*tcell.EventKey) *tcell.EventKey {
	d.lineMode = !d.lineMode
	mode := "Hunk"
	if d.lineMode {
		mode = "Line"
	}
	d.App().Flash().Infof("%s mode", mode)

	return nil
}

// SelectedLines returns the patch lines the user picked: the marked rows, or the row under the cursor when nothing is
// marked. A hunk and the lines it holds yield the same references, because a hunk always carries every line of itself.
func (d *Diff) SelectedLines() []gitpipe.DiffLineRef {
	picked := d.pickedRows()
	stream := d.streamRefs()
	if len(picked) == 0 || len(stream) == 0 {
		return nil
	}
	hunks := d.pickedHunks(picked)

	refs := make([]gitpipe.DiffLineRef, 0, len(stream))
	for _, line := range stream {
		if !line.changed || !d.covers(line, picked, hunks) {
			continue
		}
		refs = append(refs, line.ref)
	}

	return refs
}

// covers reports whether the selection includes one changed line: its own row or the line it pairs with in line mode,
// its whole hunk in hunk mode.
func (d *Diff) covers(line diffStreamLine, picked map[int]struct{}, hunks map[string]struct{}) bool {
	if !d.lineMode {
		_, ok := hunks[line.hunkKey]

		return ok
	}
	if _, ok := picked[line.row]; ok {
		return true
	}
	_, paired := picked[line.pairRow]

	return paired
}

// pickedRows names the table rows the selection covers: every marked row, or the row under the cursor when none is.
func (d *Diff) pickedRows() map[int]struct{} {
	ids := make(map[string]struct{}, len(d.rows))
	for _, id := range d.GetTable().MarkedItems() {
		ids[id] = struct{}{}
	}
	if len(ids) == 0 {
		if id, ok := d.GetTable().GetRowID(d.GetTable().GetSelectedRowIndex()); ok {
			ids[id] = struct{}{}
		}
	}
	picked := make(map[int]struct{}, len(ids))
	for i, row := range d.rows {
		if _, ok := ids[row.ID]; ok {
			picked[i] = struct{}{}
		}
	}

	return picked
}

// pickedHunks names the hunks the picked rows sit in, which is what hunk mode stages. A picked hunk header picks the
// hunk it opens, so a cursor parked on the header covers the same lines as one parked on a body row.
func (d *Diff) pickedHunks(picked map[int]struct{}) map[string]struct{} {
	keys := make(map[string]struct{}, len(picked))
	file, hunk := "", -1
	for row, res := range d.rows {
		switch {
		case res.Kind == gitpipe.DiffFileHdr.String() && strings.HasPrefix(res.Text, diffFileHdrText):
			file, hunk = blockPath(res.Text), -1
		case res.Kind == gitpipe.DiffHunkHdr.String():
			hunk++
		}
		if hunk < 0 {
			continue
		}
		if _, ok := picked[row]; ok {
			keys[fmt.Sprintf("%s#%d", file, hunk)] = struct{}{}
		}
	}

	return keys
}

// diffStreamLine is one patch line of the painted stream and the table row that shows it. pairRow is the row of the
// line this one replaces, so picking either half of a change picks the change.
type diffStreamLine struct {
	ref     gitpipe.DiffLineRef
	row     int
	pairRow int
	hunkKey string
	changed bool
	added   bool
}

// streamRefs numbers the painted patch the way the transformer reads it: per file, per hunk, from zero.
func (d *Diff) streamRefs() []diffStreamLine {
	stream := make([]diffStreamLine, 0, len(d.rows))
	file, hunk, line := "", -1, 0
	for row, res := range d.rows {
		switch {
		case res.Kind == gitpipe.DiffFileHdr.String() && strings.HasPrefix(res.Text, diffFileHdrText):
			file, hunk, line = blockPath(res.Text), -1, 0
			continue
		case res.Kind == gitpipe.DiffHunkHdr.String():
			hunk, line = hunk+1, 0
			continue
		case hunk < 0 || !isPatchChange(res.Kind):
			continue
		}
		stream = append(stream, diffStreamLine{
			ref:     gitpipe.DiffLineRef{File: file, HunkIdx: hunk, LineIdx: line},
			row:     row,
			pairRow: -1,
			hunkKey: fmt.Sprintf("%s#%d", file, hunk),
			changed: res.Kind != gitpipe.DiffContext.String(),
			added:   res.Kind == gitpipe.DiffAdd.String(),
		})
		line++
	}
	pairChanges(stream)

	return stream
}

// pairChanges links each deletion with the addition at its position inside the same run of changes, which is how git
// prints a rewrite: every deletion first, then every addition.
func pairChanges(stream []diffStreamLine) {
	for at := 0; at < len(stream); {
		if !stream[at].changed {
			at++
			continue
		}
		start := at
		var dels int
		at, dels = skipDeletions(stream, at)
		at = pairDeletions(stream, start, dels, at)
		if dels == 0 {
			at++
		}
	}
}

// skipDeletions walks the deletions that open the change run at the index and reports where the walk stopped, and how many.
func skipDeletions(stream []diffStreamLine, index int) (stop, dels int) {
	for index < len(stream) && stream[index].changed && !stream[index].added {
		index++
		dels++
	}

	return index, dels
}

// pairDeletions links each deletion of the run starting at start with the addition at its position.
func pairDeletions(stream []diffStreamLine, start, dels, at int) int {
	for adds := 0; adds < dels && at < len(stream) && stream[at].changed && stream[at].added; adds++ {
		stream[start+adds].pairRow, stream[at].pairRow = stream[at].row, stream[start+adds].row
		at++
	}

	return at
}

func isPatchChange(kind string) bool {
	switch kind {
	case gitpipe.DiffContext.String(), gitpipe.DiffAdd.String(), gitpipe.DiffDel.String():
		return true
	default:
		return false
	}
}

// stageCmd stages the picked rows, or takes them back out when the view shows the staged side.
func (d *Diff) stageCmd(*tcell.EventKey) *tcell.EventKey {
	if d.file == "" {
		d.App().Flash().Info("Only a worktree diff has a stageable side")
		return nil
	}
	refs := d.SelectedLines()
	if len(refs) == 0 {
		d.App().Flash().Info("No changed line to stage here")
		return nil
	}
	patch, err := d.selectionPatch(refs)
	if err != nil {
		d.App().Flash().Err(err)
		return nil
	}
	d.write(func(ctx context.Context, ops *gitops.Ops) error {
		if d.toggle[diffStagedOpt] {
			return unstageSelected(ctx, ops, patch)
		}
		if err := stageSelected(ctx, ops, patch); err != nil {
			return err
		}
		d.App().Flash().Infof("Staged %d line(s) of %s", len(refs), d.file)

		return nil
	})

	return nil
}

// selectionPatch builds the sub-patch out of the stream the view painted, so git judges whether the index still matches
// it and its stderr reaches the user unchanged.
func (d *Diff) selectionPatch(refs []gitpipe.DiffLineRef) (string, error) {
	return gitpipe.PatchFor(d.lines, refs)
}

func stageSelected(ctx context.Context, ops *gitops.Ops, patch string) error {
	_, err := ops.StageSelection(ctx, patch)

	return err
}

func unstageSelected(ctx context.Context, ops *gitops.Ops, patch string) error {
	_, err := ops.UnstageSelection(ctx, patch)

	return err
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
	d.anchor = d.cursorAnchor()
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

// sideCmd flips the layout. The two display knobs compose: with the word diff on, the paired layout splits the same
// token row onto its two halves, so either order reaches the same state. A wrap needs the whole width for one text
// column, so it holds the layout unified.
func (d *Diff) sideCmd(*tcell.EventKey) *tcell.EventKey {
	if d.wrap() {
		d.App().Flash().Info("Wrap is unified-only; press l to unwrap")
		return nil
	}
	d.anchor = d.cursorAnchor()
	d.toggle[diffSideOpt] = !d.toggle[diffSideOpt]
	d.load()

	return nil
}

func (d *Diff) sideBySide() bool {
	return d.toggle[diffSideOpt]
}

// wrapCmd turns the wrap on and off. The wrap wins over a side-by-side layout, which has two half-width text columns and
// no room to wrap one line in, so a flipped view comes back to unified and the flash says why.
func (d *Diff) wrapCmd(*tcell.EventKey) *tcell.EventKey {
	d.toggle[diffWrapOpt] = !d.toggle[diffWrapOpt]
	if d.wrap() && d.sideBySide() {
		d.toggle[diffSideOpt] = false
		d.App().Flash().Info("Wrap is unified-only")
	}
	d.draw()

	return nil
}

// wrap reports whether the view paints one table row per physical row of a line instead of clipping it.
func (d *Diff) wrap() bool {
	return d.toggle[diffWrapOpt]
}

// wrapWidth is the cells the TEXT column holds in a drawn row, or zero when the wrap is off: planned against the width
// this draw has and the patch's own widest numbers, so a flip between layouts wraps for the columns it is about to build
// instead of for the ones it replaces.
func (d *Diff) wrapWidth() int {
	if !d.wrap() {
		return 0
	}

	return d.unifiedTextWidth()
}

// unifiedTextWidth is the cells the unified layout's TEXT column holds: the row less its two number gutters, the cells
// between the three columns, and the padding cell a text column carries.
func (d *Diff) unifiedTextWidth() int {
	widths := render.NewDiff(nil).Header("")
	oldNo, newNo := d.widestNumbers()
	gutters := numberGutterWidth(widths[diffOldCol].Name, oldNo) + numberGutterWidth(widths[diffNewCol].Name, newNo)

	return max(d.GetTable().InnerWidth()-gutters-diffUnifiedSeparators-1, 0)
}

// sidePlan is the cells each half of a side-by-side row gives its text column, which is what the plan cuts a half's
// patch line to and what the paint was made for.
type sidePlan struct {
	oldText int
	newText int
}

// sidePlanOf plans the two halves of a row of the given width for a patch whose widest line numbers are the given ones:
// the gutter a half's file needs comes off that half's own side, so two files that count in a different number of digits
// still split the row in half, and what the gutters leave goes to the text columns instead of being held back for a
// gutter the trimmed layout no longer draws.
func sidePlanOf(inner, oldNo, newNo int) sidePlan {
	header := render.NewDiffSide(nil).Header("")
	oldGutter := numberGutterWidth(header[diffSideOldNoCol].Name, oldNo)
	newGutter := numberGutterWidth(header[diffSideNewNoCol].Name, newNo)
	// The two text columns share what the row leaves after the number gutters, the cells between the four columns, and
	// the padding cell each text column carries; the right half takes the odd cell the row cannot split.
	room := max(inner-oldGutter-newGutter-diffSideSeparators-2, 0)
	newText := (room + oldGutter - newGutter + 2) / 2

	return sidePlan{oldText: room - newText, newText: newText}
}

// sidePlan plans this draw's halves against the width the table has and the patch's own widest numbers.
func (d *Diff) sidePlan() sidePlan {
	oldNo, newNo := d.widestNumbers()

	return sidePlanOf(d.GetTable().InnerWidth(), oldNo, newNo)
}

// widestNumbers is the widest old and new line number the patch holds, which is what a layout's number gutters must fit.
func (d *Diff) widestNumbers() (oldNo, newNo int) {
	for _, side := range d.sides {
		oldNo, newNo = max(oldNo, side.OldNo), max(newNo, side.NewNo)
	}

	return oldNo, newNo
}

// numberGutterWidth is the drawn width of one number column: its header, or its widest number plus the padding cell the
// table gives every cell.
func numberGutterWidth(name string, widest int) int {
	if widest == 0 {
		return len(name)
	}

	return max(len(name), len(strconv.Itoa(widest))+1)
}

// Draw repaints the patch when the width under the layout changed: the rows of the old width would be laid out or cut at
// the new one. Without either a wrap or a side-by-side layout the draw's own clip reflows, so nothing is repainted.
func (d *Diff) Draw(screen tcell.Screen) {
	if d.layoutStale() {
		d.draw()
	}
	d.ResourceViewer.Draw(screen)
}

// layoutStale reports whether the painted rows were laid out for another width than the one this draw has.
func (d *Diff) layoutStale() bool {
	if d.sideBySide() {
		return d.paintedSide != d.sidePlan()
	}

	return d.wrapStale()
}

// wrapStale reports whether the wrapped rows were painted for another width than the one this draw has.
func (d *Diff) wrapStale() bool {
	width := d.wrapWidth()

	return width > 0 && width != d.paintedWrap
}

// cursorAnchor names the patch position the cursor stands on, or nil when it stands above the first hunk, where no
// toggle moves it.
func (d *Diff) cursorAnchor() *rowAnchor {
	row := d.GetTable().GetSelectedRowIndex()
	places := d.rowPlaces()
	if row < 1 || row >= len(places) || places[row].hunk < 0 {
		return nil
	}
	anchor := places[row]

	return &anchor
}

// rowPlaces names where every row of the drawn table stands in the patch: its hunk ordinal, counted from the first hunk
// header of the patch, and how many rows it sits past that header. One walk, so the anchor a toggle captures and the row
// it puts the cursor back on are read the same way, and a row above the first hunk keeps -1. A wrapped continuation
// carries the identity of the row it continues, so it stands where that row stands.
func (d *Diff) rowPlaces() []rowAnchor {
	rows := d.GetTable().GetRowCount()
	places := make([]rowAnchor, rows)
	hunks := d.hunkSet()
	at, prev := rowAnchor{hunk: -1}, ""
	for row := 1; row < rows; row++ {
		id, ok := d.GetTable().GetRowID(row)
		if !ok || id == prev {
			places[row] = at
			continue
		}
		prev = id
		if _, isHunk := hunks[id]; isHunk {
			at = rowAnchor{hunk: at.hunk + 1}
		} else {
			at.offset++
		}
		places[row] = at
	}

	return places
}

// restoreCursor puts the cursor back on the row of the anchored hunk at the same distance from its header, or on the
// hunk's last row when this layout holds fewer rows: pairing and the word diff collapse rows without renaming what is
// left, so the hunk the cursor stood in always exists.
func (d *Diff) restoreCursor() {
	anchor := d.anchor
	d.anchor = nil
	if anchor == nil {
		return
	}
	target := 0
	for row, place := range d.rowPlaces() {
		if row == 0 || place.hunk != anchor.hunk {
			continue
		}
		target = row
		if place.offset >= anchor.offset {
			break
		}
	}
	if target > 0 {
		d.GetTable().Select(target, 0)
	}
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
	hunks := d.hunkSet()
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

// hunkSet names the rows that open a hunk, which is what the hunk walk and the cursor anchor both count.
func (d *Diff) hunkSet() map[string]struct{} {
	hunks := make(map[string]struct{}, len(d.hunks))
	for _, id := range d.hunks {
		hunks[id] = struct{}{}
	}

	return hunks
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
	d := newDiffView(diffCmd)
	d.show(rev, file, staged)
	if err := a.inject(d, false); err != nil {
		a.Flash().Err(err)
	}
}

// load re-reads the patch off the event loop and paints it in chunks, so a big diff never freezes the view.
func (d *Diff) load() {
	d.chunk = diffChunk
	d.rows, d.sides, d.hunks = nil, nil, nil
	d.pending, d.pendingSides, d.sideKinds = nil, nil, nil
	d.gen++
	req, gen := d.request(), d.gen
	if !d.App().IsRunning() {
		d.read(req, gen)
		return
	}
	go d.read(req, gen)
}

func (d *Diff) request() diffRequest {
	return diffRequest{rev: d.rev, file: d.file, opts: d.opts, staged: d.toggle[diffStagedOpt]}
}

func (d *Diff) read(req diffRequest, gen int) {
	if req.rev == "" && req.file == "" {
		d.report(gen, "No diff to show; pick a commit or a change")
		return
	}
	load, err := d.readRows(req)
	if err != nil {
		onEventLoop(d.App(), func() { d.App().Flash().Err(err) })
		return
	}
	if len(load.rows) == 0 {
		d.report(gen, "No diff for "+req.subject())
		return
	}
	d.paint(&load, gen)
}

// report clears the table for a load that produced nothing, dropping it if a newer load has since started.
func (d *Diff) report(gen int, msg string) {
	onEventLoop(d.App(), func() {
		if gen != d.gen {
			return
		}
		d.rows, d.sides, d.hunks = nil, nil, nil
		d.pending, d.pendingSides, d.sideKinds = nil, nil, nil
		d.draw()
		d.App().Flash().Info(msg)
	})
}

// paint hands the rows to the event loop one chunk at a time: each chunk queues the next only once it is painted, so a
// big patch costs the loop one chunk per draw instead of one giant paint.
func (d *Diff) paint(load *diffLoad, gen int) {
	onEventLoop(d.App(), func() {
		if gen != d.gen {
			return
		}
		d.pending, d.pendingSides, d.lines = load.rows, load.sides, load.lines
		d.sideKinds = load.kinds
		d.appendChunk(gen)
	})
}

// appendChunk paints one chunk of each layout and queues the next only once it is drawn, so the chunked paint smooths
// both layouts the same way. Each chunk doubles the one before, so the first frame arrives after the floor chunk and a
// big patch costs a handful of paints instead of one rebuild per chunk: every paint re-lays what it already holds.
func (d *Diff) appendChunk(gen int) {
	if gen != d.gen {
		return
	}
	rows, rest := takeChunk(d.pending, d.chunk)
	sides, sideRest := takeChunk(d.pendingSides, d.chunk)
	d.pending, d.pendingSides = rest, sideRest
	d.rows = append(d.rows, rows...)
	d.sides = append(d.sides, sides...)
	d.hunks = append(d.hunks, hunkIDs(rows)...)
	d.chunk = min(d.chunk*2, diffChunkMax)
	d.draw()
	if len(d.pending) > 0 || len(d.pendingSides) > 0 {
		onEventLoop(d.App(), func() { d.appendChunk(gen) })
		return
	}
	d.restoreCursor()
}

// takeChunk splits one paint chunk off the head of a pending list.
func takeChunk[T any](pending []T, size int) (chunk, rest []T) {
	n := min(size, len(pending))

	return pending[:n], pending[n:]
}

func (d *Diff) draw() {
	data, err := d.tableData()
	if err != nil {
		d.App().Flash().Err(err)
		return
	}
	table := d.GetTable()
	if d.sideBySide() {
		table.SetColorerFn(nil)
		table.SetFieldColorer(render.NewDiffSide(d.sideKinds).FieldColor)
	} else {
		table.SetColorerFn(render.NewDiff(diffKinds(d.rows)).ColorerFunc())
		table.SetFieldColorer(nil)
	}
	table.Extras = d.subject()
	d.paintedWrap = d.wrapWidth()
	d.paintedSide = d.sidePlan()
	table.UpdateUI(table.Update(data, false), data)
}

// subject names what this diff reads: the picked revision or path, and the worktree's own repo until one is picked.
func (d *Diff) subject() string {
	req := d.request()
	if req.rev == "" && req.file == "" {
		return titleExtras(titleRepo, "", d.path, "")
	}

	return req.subject()
}

func (r diffRequest) subject() string {
	if r.file == "" {
		return titleExtras(titleRev, shortSHA(r.rev), "", "")
	}

	return titleExtras(titleSide, "", r.file, r.side())
}

func (r diffRequest) side() string {
	if r.staged {
		return "staged"
	}

	return "unstaged"
}

func (d *Diff) tableData() (*model1.TableData, error) {
	if d.sideBySide() {
		return d.sideData()
	}

	return d.unifiedData()
}

// physicalRows lays every logical patch row out as the physical rows the current width wraps it into. A continuation row
// keeps the identity of the row it continues, so a mark, the cursor anchor and SelectedLines resolve the same logical
// line, and leaves the gutters empty: the line number belongs to the first physical row. A word diff is wrapped as the
// painted line and loses its spans there, so a piece cut inside a colored span paints in the row's own color: the tag
// that opened the span sits on the physical row above.
func (d *Diff) physicalRows(rows []render.DiffRes) []render.DiffRes {
	width := d.wrapWidth()
	if width <= 0 {
		return rows
	}
	texts := make([]string, len(rows))
	for i, row := range rows {
		texts[i] = row.CellText()
	}
	wrapped := render.WrapRows(texts, width, render.WrapIndent)
	physical := make([]render.DiffRes, 0, len(rows))
	for i, row := range rows {
		row.Text, row.Spans = wrapped[i][0], nil
		physical = append(physical, row)
		for _, piece := range wrapped[i][1:] {
			physical = append(physical, render.DiffRes{ID: row.ID, Kind: row.Kind, Text: piece})
		}
	}

	return physical
}

func (d *Diff) unifiedData() (*model1.TableData, error) {
	rows := objectsOf(d.physicalRows(d.rows))
	rendered := make(model1.Rows, len(rows))
	if err := model1.Hydrate("", rows, rendered, render.NewDiff(nil)); err != nil {
		return nil, fmt.Errorf("render diff: %w", err)
	}

	return d.dataOf(diffHeader(), rendered), nil
}

func (d *Diff) sideData() (*model1.TableData, error) {
	rows := objectsOf(d.clippedSides())
	rendered := make(model1.Rows, len(rows))
	if err := model1.Hydrate("", rows, rendered, render.NewDiffSide(nil)); err != nil {
		return nil, fmt.Errorf("render diff side by side: %w", err)
	}

	return d.dataOf(diffSideHeader(), rendered), nil
}

// clippedSides fits each half's text column to the width its half has, cutting a longer line with the table's own
// marker: the halves split the row, so the row's widest line must not decide the split. A word-diff half is cut as its
// own tokens paint it, so the cut counts the cells the draw prints and not the tags that color them.
func (d *Diff) clippedSides() []render.SideRes {
	plan := d.sidePlan()
	table := d.GetTable()
	sides := make([]render.SideRes, len(d.sides))
	for i, side := range d.sides {
		side.OldText, side.OldSpans = table.ClipText(side.OldCell(), plan.oldText), nil
		side.NewText, side.NewSpans = table.ClipText(side.NewCell(), plan.newText), nil
		sides[i] = side
	}

	return sides
}

// dataOf appends the hidden load-order column and builds the table data both layouts share: the table sorts rows, and any
// visible sort would scramble the patch.
func (d *Diff) dataOf(header model1.Header, rendered model1.Rows) *model1.TableData {
	ee := make([]model1.RowEvent, 0, len(rendered))
	for i, row := range rendered {
		row.Fields = append(row.Fields, fmt.Sprintf("%08d", i))
		ee = append(ee, model1.NewRowEvent(model1.EventAdd, row))
	}
	data := model1.NewTableDataWithRows(diffCmd, header, model1.NewRowEventsWithEvts(ee...))
	data.SetHeader(d.path, header)

	return data
}

func objectsOf[T any](rows []T) []resource.Object {
	oo := make([]resource.Object, 0, len(rows))
	for _, row := range rows {
		oo = append(oo, row)
	}

	return oo
}

func diffHeader() model1.Header {
	return append(render.NewDiff(nil).Header(""), model1.HeaderColumn{Name: colOrdinal, Attrs: model1.Attrs{Hide: true}})
}

func diffSideHeader() model1.Header {
	return append(render.NewDiffSide(nil).Header(""), model1.HeaderColumn{Name: colOrdinal, Attrs: model1.Attrs{Hide: true}})
}

// readRows returns the rows to paint together with the patch lines they came from, which is what a staging selection is
// resolved against so a stale painting fails loudly instead of staging lines the user cannot see. Both layouts come out
// of the same patch, so a flip never re-reads git.
func (d *Diff) readRows(req diffRequest) (diffLoad, error) {
	if req.rev != "" {
		return d.commitLoad(context.Background(), req)
	}
	repo, err := d.repo()
	if err != nil {
		return diffLoad{}, err
	}
	lines, err := worktreeLines(context.Background(), repo, req)
	if err != nil {
		return diffLoad{}, err
	}
	block := blockOf(lines, req.file)

	return newDiffLoad(nil, block), nil
}

// commitLoad lays a commit out the way `git show --stat` does: the message, the diffstat, then the patch. gitpipe's
// ShowCommit takes no DiffOpts, so the diffstat stays the plain one while the patch below follows the knobs.
func (d *Diff) commitLoad(ctx context.Context, req diffRequest) (diffLoad, error) {
	repo, err := d.repo()
	if err != nil {
		return diffLoad{}, err
	}
	show, err := gitpipe.ShowCommit(ctx, repo, req.rev)
	if err != nil {
		return diffLoad{}, fmt.Errorf("show %s: %w", req.rev, err)
	}
	lines, err := gitpipe.DiffCommit(ctx, repo, req.rev, req.opts)
	if err != nil {
		return diffLoad{}, fmt.Errorf("diff %s: %w", req.rev, err)
	}

	return newDiffLoad(showRows(&show), lines), nil
}

// newDiffLoad builds one load: the header rows the commit message and diffstat add, the patch rows, and the same patch
// paired for the side-by-side layout.
func newDiffLoad(above []render.DiffRes, lines []gitpipe.DiffLine) diffLoad {
	patch := patchRows(lines)
	sides, kinds := patchSides(lines, idsOf(patch))

	return diffLoad{
		rows:  append(above, patch...),
		sides: append(unifiedSides(above), sides...),
		kinds: kinds,
		lines: lines,
	}
}

// worktreeLines reads the whole worktree patch: gitpipe's staged and worktree sources take no path, so the view keeps
// the block it selected.
func worktreeLines(ctx context.Context, repo git.Repo, req diffRequest) ([]gitpipe.DiffLine, error) {
	if req.staged {
		lines, err := gitpipe.DiffStaged(ctx, repo, req.opts)
		if err != nil {
			return nil, fmt.Errorf("staged diff: %w", err)
		}

		return lines, nil
	}
	lines, err := gitpipe.DiffWorktree(ctx, repo, req.opts)
	if err != nil {
		return nil, fmt.Errorf("worktree diff: %w", err)
	}

	return lines, nil
}

func (d *Diff) repo() (git.Repo, error) {
	path, err := worktreeOf(d.App(), &d.path, d.loadPath)
	if err != nil {
		return git.Repo{}, err
	}

	return git.Repo{Path: path}, nil
}

// patchRows names each patch row after the file it belongs to and its diff-line ordinal inside that file's block. A
// word-diff line keeps its intra-line spans, which are what carries the add and del colors inside the row.
func patchRows(lines []gitpipe.DiffLine) []render.DiffRes {
	rows := make([]render.DiffRes, 0, len(lines))
	file, lineNo := "", 0
	for _, line := range lines {
		if line.Kind == gitpipe.DiffFileHdr {
			file, lineNo = blockPath(line.Text), 0
		}
		lineNo++
		rows = append(rows, render.DiffRes{
			ID:    fmt.Sprintf("%s:%d", file, lineNo),
			Kind:  line.Kind.String(),
			Old:   line.OldNo,
			New:   line.NewNo,
			Text:  line.Raw(),
			Spans: wordSpans(line.Tokens),
		})
	}

	return rows
}

// wordSpans maps a word diff's tokens onto the spans the diff renderer colors, each with the role its own text plays.
func wordSpans(tokens []gitpipe.WordToken) []render.DiffSpan {
	if tokens == nil {
		return nil
	}
	spans := make([]render.DiffSpan, 0, len(tokens))
	for _, token := range tokens {
		spans = append(spans, render.DiffSpan{Kind: token.Kind.String(), Text: token.Text})
	}

	return spans
}

// idsOf names each patch row the way the table does, so a paired row can take the identity of the line it starts at.
func idsOf(rows []render.DiffRes) []string {
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}

	return ids
}

// unifiedSides lays the rows above the patch (a commit message, a diffstat) in the unified text column, which is where a
// single-sided row reads in both layouts.
func unifiedSides(rows []render.DiffRes) []render.SideRes {
	sides := make([]render.SideRes, 0, len(rows))
	for _, row := range rows {
		sides = append(sides, render.SideRes{ID: row.ID, OldText: row.Text})
	}

	return sides
}

// patchSides lays one patch out side by side. Each pair keeps the row identity of the line it starts at, so a mark, the
// cursor anchor, and SelectedLines all resolve the same way in both layouts. A word-diff pair carries its tokens and
// takes one row in both layouts, so the numbering stays aligned with the unified stream.
func patchSides(lines []gitpipe.DiffLine, ids []string) (sides []render.SideRes, kinds map[string]render.SideKinds) {
	pairs := gitpipe.PairLines(lines)
	sides = make([]render.SideRes, 0, len(pairs))
	kinds = make(map[string]render.SideKinds, len(pairs))
	at := 0
	for _, pair := range pairs {
		if at >= len(ids) {
			break
		}
		id := ids[at]
		row, rowKinds := sideRow(id, lines[at], pair)
		sides, kinds[id] = append(sides, row), rowKinds
		at += pairLines(pair)
	}

	return sides, kinds
}

// pairLines counts the unified lines one pair holds, which is how the pairing stays aligned with the row identities.
func pairLines(pair gitpipe.Pair) int {
	if pair.Kind == gitpipe.DiffChange && pair.Tokens == nil {
		return 2
	}

	return 1
}

// sideRow lays one pair out with both line numbers, and records the kind each half holds so the field colorer can paint
// a rewrite red on the old side and green on the new one. A word-diff row has no two lines to pair, so it fills both
// halves from its own tokens: the old half keeps the context and the removals, the new half the context and the additions.
func sideRow(id string, line gitpipe.DiffLine, pair gitpipe.Pair) (render.SideRes, render.SideKinds) {
	if pair.Tokens != nil {
		oldText, oldSpans := tokenSide(pair.Tokens, gitpipe.DiffDel)
		newText, newSpans := tokenSide(pair.Tokens, gitpipe.DiffAdd)

		return render.SideRes{
			ID: id, OldNo: line.OldNo, NewNo: line.NewNo,
			OldText: oldText, OldSpans: oldSpans,
			NewText: newText, NewSpans: newSpans,
		}, render.SideKinds{}
	}
	row := render.SideRes{ID: id}
	kinds := render.SideKinds{}
	if pair.Old != nil {
		row.OldNo, row.OldText, kinds.Old = pair.Old.No, pair.Old.Text, pair.Old.Kind.String()
	}
	if pair.New != nil {
		row.NewNo, row.NewText, kinds.New = pair.New.No, pair.New.Text, pair.New.Kind.String()
	}

	return row, kinds
}

// tokenSide reads one side of a word-diff row: the tokens it owns and the context both sides share, each keeping the role
// that colors it. The other side's tokens are dropped, which is what splits the merged row onto two halves.
func tokenSide(tokens []gitpipe.WordToken, own gitpipe.DiffKind) (string, []render.DiffSpan) {
	var text strings.Builder
	spans := make([]render.DiffSpan, 0, len(tokens))
	for _, token := range tokens {
		if token.Kind != gitpipe.DiffContext && token.Kind != own {
			continue
		}
		text.WriteString(token.Text)
		spans = append(spans, render.DiffSpan{Kind: token.Kind.String(), Text: token.Text})
	}

	return text.String(), spans
}

// blockOf keeps the patch block that names one path. Only a `diff --git` row opens a block: the rows under it describe
// that block even when they carry no path of their own.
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
