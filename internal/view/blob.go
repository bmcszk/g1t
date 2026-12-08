// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"strconv"

	"github.com/gdamore/tcell/v2"

	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/render"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/ui"
)

const (
	blobCmd resource.GVR = "git/blob"

	// blobLineCol is LINE, the gutter a wrapped continuation leaves empty; blobTextCol is TEXT, the column a widened
	// line runs past the viewport in.
	blobLineCol = 0
	blobTextCol = 1

	blobWrapOpt = "wrap"
)

// Blob represents one text file at one revision, one line per row; enter opens its blame.
type Blob struct {
	ResourceViewer

	model    *model.Table
	path     string
	loadPath string
	rev      string
	file     string
	toggle   model.ViewerToggleOpts

	rows        []dao.BlobRow
	paintedWrap int
}

// NewBlob returns a new blob view.
func NewBlob(gvr resource.GVR) ResourceViewer {
	b := Blob{
		ResourceViewer: NewBrowser(gvr),
		model:          model.NewTable(gvr),
		toggle:         model.ViewerToggleOpts{},
	}
	b.AddBindKeysFn(b.bindKeys)

	return &b
}

// SetInstance points the view at one file at one revision.
func (b *Blob) SetInstance(instance string) {
	rev, file := splitInstance(instance)
	b.rev, b.file = treeRev(rev), file
}

// Init initializes the view.
func (b *Blob) Init(ctx context.Context) error {
	if err := b.ResourceViewer.Init(ctx); err != nil {
		return err
	}
	b.loadPath = b.App().RepoPath()
	b.path = b.loadPath
	b.rev = treeRev(b.rev)
	b.GetTable().SetModel(b.model)
	b.GetTable().SetTitleGVR("git/file")
	b.GetTable().SetSortCol(colOrdinal, true)
	b.GetTable().SetEnterFn(b.enter)

	return nil
}

// Start loads the file.
func (b *Blob) Start() {
	b.ResourceViewer.Start()
	b.load()
}

func (b *Blob) bindKeys(aa *ui.KeyActions) {
	aa.Bulk(ui.KeyMap{
		tcell.KeyEnter: ui.NewKeyAction("Blame", b.enterCmd, true),
		ui.KeyX:        ui.NewKeyAction("Expand (full line)", b.expandCmd, true),
		ui.KeyL:        ui.NewKeyAction("Wrap Lines", b.wrapCmd, true),
	})
}

// wrapCmd turns the wrap on and off and repaints the loaded lines at the width the table has.
func (b *Blob) wrapCmd(*tcell.EventKey) *tcell.EventKey {
	b.toggle[blobWrapOpt] = !b.toggle[blobWrapOpt]
	b.repaint()

	return nil
}

// wrap reports whether the view paints one table row per physical row of a line instead of clipping it.
func (b *Blob) wrap() bool {
	return b.toggle[blobWrapOpt]
}

// wrapWidth is the cells the TEXT column holds in a drawn row, or zero when the wrap is off: read off the table on every
// paint, so a resize wraps at the width the draw really has.
func (b *Blob) wrapWidth() int {
	if !b.wrap() {
		return 0
	}

	return b.GetTable().TextWidth(blobLineCol)
}

// Draw repaints the lines when the width the wrap painted for changed under it: the rows of the old width would be cut
// at the new one. Without a wrap the draw's own clip reflows, so nothing is repainted.
func (b *Blob) Draw(screen tcell.Screen) {
	if b.wrapStale() {
		b.repaint()
	}
	b.ResourceViewer.Draw(screen)
}

// wrapStale reports whether the wrapped rows were painted for another width than the one this draw has.
func (b *Blob) wrapStale() bool {
	width := b.wrapWidth()

	return width > 0 && width != b.paintedWrap
}

// expandCmd opens the focused line in full, wrapped, so a line the viewport cuts stays readable. The text comes from the
// loaded line, not from the cell: a wrap paints a piece of a line per row, and the popup holds the whole of it.
func (b *Blob) expandCmd(*tcell.EventKey) *tcell.EventKey {
	row := b.GetTable().GetSelectedRowIndex()
	if row <= 0 {
		return nil
	}
	line, _ := b.GetTable().GetRowID(row)
	showRowText(b.App(), blobCmd, "line "+line, []string{b.lineText(line)})

	return nil
}

// lineText is the whole text of the line the given row identity names, which is what a wrap keeps in one place.
func (b *Blob) lineText(id string) string {
	for _, row := range b.rows {
		if strconv.Itoa(row.LineNo) == id {
			return row.Text
		}
	}

	return ""
}

func (b *Blob) enterCmd(evt *tcell.EventKey) *tcell.EventKey {
	if b.GetTable().CmdBuff().IsActive() {
		return evt
	}
	b.enter(b.App(), b.GetTable().GetModel(), blobCmd, b.GetTable().GetSelectedItem())

	return nil
}

// enter opens the blame of the file the view shows.
func (b *Blob) enter(a *App, _ ui.Tabular, _ resource.GVR, _ string) {
	if b.file == "" {
		a.Flash().Info("A blob view needs a path")
		return
	}
	openBlame(a, b.rev, b.file)
}

func (b *Blob) load() {
	if b.file == "" {
		b.App().Flash().Info("A blob view needs a path")
		return
	}
	rows, err := b.readRows()
	if err != nil {
		b.App().Flash().Err(err)
		return
	}
	b.rows = rows
	b.repaint()
}

// repaint lays the loaded lines out at the width the table has now, so a toggle or a resize reflows without another read.
func (b *Blob) repaint() {
	data, err := gitTableData(blobCmd, b.path, ordinalHeader(render.Blob{}.Header("")), b.payloads(), &render.Blob{})
	if err != nil {
		b.App().Flash().Err(err)
		return
	}
	b.GetTable().Extras = titleExtras(titleRev, b.rev, b.file, "")
	b.paintedWrap = b.wrapWidth()
	paint(b.GetTable(), b.model, data)
}

func (b *Blob) readRows() ([]dao.BlobRow, error) {
	path, err := worktreeOf(b.App(), &b.path, b.loadPath)
	if err != nil {
		return nil, err
	}
	return readRows[dao.BlobRow](context.Background(), dao.NewGitBlob(b.rev, b.file), path)
}

// payloads renders the loaded lines, each one as the physical rows the current width wraps it into. A continuation row
// keeps the identity of the line it continues and leaves the gutter empty: the line number belongs to the first one.
func (b *Blob) payloads() []resource.Object {
	lines := make([]string, len(b.rows))
	for i, row := range b.rows {
		lines[i] = row.Text
	}
	wrapped := render.WrapRows(lines, b.wrapWidth(), render.WrapIndent)
	payloads := make([]resource.Object, 0, len(b.rows))
	for i, row := range b.rows {
		payloads = append(payloads, render.BlobRes{LineNo: row.LineNo, Text: wrapped[i][0]})
		for _, piece := range wrapped[i][1:] {
			payloads = append(payloads, render.BlobRes{LineNo: row.LineNo, Text: piece, Cont: true})
		}
	}

	return payloads
}
