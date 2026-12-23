// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/bmcszk/g1t/internal"
	"github.com/bmcszk/g1t/internal/config"
	cfgdata "github.com/bmcszk/g1t/internal/config/data"
	"github.com/bmcszk/g1t/internal/icons"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/render"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/slogs"
)

const (
	maxTruncate = 50

	// columnGap is the separating cell the draw keeps between two columns.
	columnGap = 1
)

type (
	// ColorerFunc represents a row colorer.
	ColorerFunc func(ns string, evt model1.RowEvent) tcell.Color

	// DecorateFunc represents a row decorator.
	DecorateFunc func(*model1.TableData)

	// FieldColorerFunc colors one rendered field, or returns ColorDefault to keep the row color.
	FieldColorerFunc func(model1.Row, int) tcell.Color

	// SelectedRowFunc a table selection callback.
	SelectedRowFunc func(r int)
)

// Table represents tabular data.
type Table struct {
	*SelectTable
	gvr            resource.GVR
	titleGVR       resource.GVR
	sortCol        model1.SortColumn
	selectedColIdx int
	manualSort     bool
	Path           string
	Extras         string
	actions        *KeyActions
	cmdBuff        *model.FishBuff
	styles         *config.Styles
	viewSetting    *config.ViewSetting
	colorerFn      model1.ColorerFunc
	fieldColorerFn FieldColorerFunc
	decorateFn     DecorateFunc
	wide           bool
	toast          bool
	hasMetrics     bool
	ctx            context.Context
	mx             sync.RWMutex
	readOnly       bool
	noIcon         bool
	fullGVR        bool
	ellipsis       config.Color
	builtWidth     int
	clip           clipPlan
}

// NewTable returns a new table view.
func NewTable(gvr resource.GVR) *Table {
	return &Table{
		SelectTable: &SelectTable{
			Table: tview.NewTable(),
			model: model.NewTable(gvr),
			marks: make(map[string]struct{}),
		},
		ctx:     context.Background(),
		gvr:     gvr,
		actions: NewKeyActions(),
		cmdBuff: model.NewFishBuff('/', model.FilterBuffer),
		sortCol: model1.SortColumn{ASC: true},
	}
}

// SetFullGVR toggles full GVR title display.
func (t *Table) SetFullGVR(b bool) {
	t.mx.Lock()
	defer t.mx.Unlock()

	t.fullGVR = b
}

// SetTitleGVR overrides the gvr the title prints; the view addresses stay t.gvr.
func (t *Table) SetTitleGVR(gvr string) {
	t.mx.Lock()
	defer t.mx.Unlock()

	t.titleGVR = resource.GVR(gvr)
}

// SetNoIcon toggles no icon mode.
func (t *Table) SetNoIcon(b bool) {
	t.mx.Lock()
	defer t.mx.Unlock()

	t.noIcon = b
}

// SetReadOnly toggles read-only mode.
func (t *Table) SetReadOnly(ro bool) {
	t.mx.Lock()
	defer t.mx.Unlock()

	t.readOnly = ro
}

func (t *Table) setSortCol(sc model1.SortColumn) {
	t.mx.Lock()
	defer t.mx.Unlock()

	t.sortCol = sc
}

func (t *Table) toggleSortCol() {
	t.mx.Lock()
	defer t.mx.Unlock()

	t.sortCol.ASC = !t.sortCol.ASC
}

func (t *Table) getSortCol() model1.SortColumn {
	t.mx.RLock()
	defer t.mx.RUnlock()

	return t.sortCol
}

func (t *Table) setMSort(b bool) {
	t.mx.Lock()
	defer t.mx.Unlock()

	t.manualSort = b
}

func (t *Table) getMSort() bool {
	t.mx.RLock()
	defer t.mx.RUnlock()

	return t.manualSort
}

func (t *Table) getSelectedColIdx() int {
	t.mx.RLock()
	defer t.mx.RUnlock()

	return t.selectedColIdx
}

// initSelectedColumn initializes the selected column index based on current sort column.
func (t *Table) initSelectedColumn() {
	data := t.GetFilteredData()
	if data == nil || data.HeaderCount() == 0 {
		return
	}

	sc := t.getSortCol()
	if sc.Name == "" {
		t.mx.Lock()
		t.selectedColIdx = 0
		t.mx.Unlock()
		return
	}

	// Find the visual column index for the current sort column
	header := data.Header()
	visibleCol := 0
	for _, h := range header {
		if t.shouldExcludeColumn(h) {
			continue
		}
		if h.Name == sc.Name {
			t.mx.Lock()
			t.selectedColIdx = visibleCol
			t.mx.Unlock()
			return
		}
		visibleCol++
	}

	// If sort column not found in visible columns, default to 0
	t.mx.Lock()
	t.selectedColIdx = 0
	t.mx.Unlock()
}

// moveSelectedColumn moves the column selection by delta (-1 for left, +1 for right).
func (t *Table) moveSelectedColumn(delta int) {
	data := t.GetFilteredData()
	if data == nil || data.HeaderCount() == 0 {
		return
	}

	// Count visible columns
	visibleCount := 0
	for _, h := range data.Header() {
		if !t.shouldExcludeColumn(h) {
			visibleCount++
		}
	}

	if visibleCount == 0 {
		return
	}

	t.mx.Lock()
	t.selectedColIdx += delta
	// Wrap around
	if t.selectedColIdx >= visibleCount {
		t.selectedColIdx = 0
	} else if t.selectedColIdx < 0 {
		t.selectedColIdx = visibleCount - 1
	}
	t.mx.Unlock()

	t.refreshHeaders(data)
}

// SelectNextColumn moves the column selection to the right.
func (t *Table) SelectNextColumn() {
	t.moveSelectedColumn(1)
}

// SelectPrevColumn moves the column selection to the left.
func (t *Table) SelectPrevColumn() {
	t.moveSelectedColumn(-1)
}

// SortSelectedColumn sorts by the currently selected column.
func (t *Table) SortSelectedColumn() {
	data := t.GetFilteredData()
	if data == nil || data.HeaderCount() == 0 {
		return
	}

	idx := t.getSelectedColIdx()
	if idx < 0 {
		return
	}

	// Map visual column index to actual header column name
	// (accounting for hidden columns)
	header := data.Header()
	visibleCol := 0
	var colName string
	for _, h := range header {
		if t.shouldExcludeColumn(h) {
			continue
		}
		if visibleCol == idx {
			colName = h.Name
			break
		}
		visibleCol++
	}

	if colName == "" {
		return
	}

	sc := t.getSortCol()

	// Toggle direction if same column, otherwise default to ascending
	asc := true
	if sc.Name == colName {
		asc = !sc.ASC
	}

	t.SetSortCol(colName, asc)
	t.setMSort(true)
	t.Refresh()
}

// SetViewSetting sets custom view config is present.
func (t *Table) SetViewSetting(vs *config.ViewSetting) bool {
	t.mx.Lock()
	defer t.mx.Unlock()

	if !t.viewSetting.Equals(vs) {
		t.viewSetting = vs
		slog.Debug("Updating custom view setting", slogs.GVR, t.gvr, slogs.ViewSetting, vs)
		t.model.SetViewSetting(t.ctx, vs)
		return true
	}

	return false
}

// GetViewSetting return current view settings if any.
func (t *Table) GetViewSetting() *config.ViewSetting {
	t.mx.RLock()
	defer t.mx.RUnlock()

	return t.viewSetting
}

func (t *Table) GetContext() context.Context {
	return t.ctx
}

func (t *Table) SetContext(ctx context.Context) {
	t.ctx = ctx
}

// Init initializes the component.
func (t *Table) Init(ctx context.Context) {
	t.SetFixed(1, 0)
	t.SetBorder(true)
	t.SetBorderAttributes(tcell.AttrBold)
	t.SetBorderPadding(0, 0, 1, 1)
	t.SetSelectable(true, false)
	t.SetSelectionChangedFunc(t.selectionChanged)
	t.SetBackgroundColor(tcell.ColorDefault)
	t.Select(1, 0)
	t.styles = mustExtractStyles(ctx)
	t.StylesChanged(t.styles)
}

// GVR returns a resource descriptor.
func (t *Table) GVR() resource.GVR { return t.gvr }

// ViewSettingsChanged notifies listener the view configuration changed.
func (t *Table) ViewSettingsChanged(vs *config.ViewSetting) {
	if t.SetViewSetting(vs) {
		if vs == nil {
			if !t.getMSort() && !t.sortCol.IsSet() {
				t.setSortCol(model1.SortColumn{})
			}
		} else {
			t.setMSort(false)
		}
		t.Refresh()
	}
}

// StylesChanged notifies the skin changed.
func (t *Table) StylesChanged(s *config.Styles) {
	t.SetBackgroundColor(s.Table().BgColor.Color())
	t.SetBorderColor(s.Frame().Border.FgColor.Color())
	FocusBorder(t, t, s.Frame().Border.FocusColor.Color())
	t.SetSelectedStyle(
		tcell.StyleDefault.Foreground(t.styles.Table().CursorFgColor.Color()).
			Background(t.styles.Table().CursorBgColor.Color()).Attributes(tcell.AttrBold))
	t.selFgColor = s.Table().CursorFgColor.Color()
	t.selBgColor = s.Table().CursorBgColor.Color()
	t.Refresh()
}

// ResetToast resets toast flag.
func (t *Table) ResetToast() {
	t.toast = false
	t.Refresh()
}

// ToggleToast toggles to show toast resources.
func (t *Table) ToggleToast() {
	t.toast = !t.toast
	t.Refresh()
}

// ToggleWide toggles wide col display.
func (t *Table) ToggleWide() {
	t.wide = !t.wide
	t.Refresh()
}

// Actions returns active menu bindings.
func (t *Table) Actions() *KeyActions {
	return t.actions
}

// Styles returns styling configurator.
func (t *Table) Styles() *config.Styles {
	return t.styles
}

// FilterInput filters user commands.
func (t *Table) FilterInput(r rune) bool {
	if !t.cmdBuff.IsActive() {
		return false
	}
	t.cmdBuff.Add(r)
	t.ClearSelection()
	t.doUpdate(t.filtered(t.GetModel().Peek()))
	t.UpdateTitle()
	t.SelectFirstRow()

	return true
}

// Filter filters out table data.
func (t *Table) Filter(string) {
	t.ClearSelection()
	t.doUpdate(t.filtered(t.GetModel().Peek()))
	t.UpdateTitle()
	t.SelectFirstRow()
}

// Hints returns the view hints.
func (t *Table) Hints() model.MenuHints {
	return t.actions.Hints()
}

// ExtraHints returns additional hints.
func (*Table) ExtraHints() map[string]string {
	return nil
}

// GetFilteredData fetch filtered tabular data.
func (t *Table) GetFilteredData() *model1.TableData {
	return t.filtered(t.GetModel().Peek())
}

// SetDecorateFn specifies the default row decorator.
func (t *Table) SetDecorateFn(f DecorateFunc) {
	t.decorateFn = f
}

// SetColorerFn specifies the default colorer.
func (t *Table) SetColorerFn(f model1.ColorerFunc) {
	t.colorerFn = f
}

// SetFieldColorer specifies the per-field colorer, which paints a single column over the row color.
func (t *Table) SetFieldColorer(f FieldColorerFunc) {
	t.fieldColorerFn = f
}

// FieldColor returns the color the field colorer picked for a column, or ColorDefault when the row color stands.
func (t *Table) FieldColor(row model1.Row, col int) tcell.Color {
	if t.fieldColorerFn == nil {
		return tcell.ColorDefault
	}

	return t.fieldColorerFn(row, col)
}

// SetEllipsisColor sets the color a clipped row ends its marker in, which the skin and the view config supply.
func (t *Table) SetEllipsisColor(c config.Color) {
	t.mx.Lock()
	defer t.mx.Unlock()

	t.ellipsis = c
}

// SetSortCol sets in sort column index and order.
func (t *Table) SetSortCol(name string, asc bool) {
	t.setSortCol(model1.SortColumn{Name: name, ASC: asc})
}

// Clear drops the cells and the cut they carried: the next draw sizes the columns of the rows it holds instead of
// trusting the shape the cells it replaced were cut for.
func (t *Table) Clear() {
	t.clip.reset()
	t.SelectTable.Clear()
}

// Update table content.
func (t *Table) Update(data *model1.TableData, hasMetrics bool) *model1.TableData {
	if t.decorateFn != nil {
		t.decorateFn(data)
	}
	t.hasMetrics = hasMetrics

	return t.doUpdate(t.filtered(data))
}

func (t *Table) GetNamespace() string {
	if t.GetModel() != nil {
		return t.GetModel().GetNamespace()
	}

	return cfgdata.NamespaceAll
}

func (t *Table) doUpdate(data *model1.TableData) *model1.TableData {
	if dns := data.GetNamespace(); dns == cfgdata.NamespaceAll || dns == cfgdata.BlankNamespace {
		if _, bound := t.actions.Get(KeyShiftP); !bound {
			t.actions.Add(
				KeyShiftP,
				NewKeyAction("Sort Namespace", t.SortColCmd("NAMESPACE", true), false),
			)
		}
	} else if a, bound := t.actions.Get(KeyShiftP); bound && a.Description == "Sort Namespace" {
		t.actions.Delete(KeyShiftP)
	}

	oldSortCol := t.getSortCol()
	t.setSortCol(data.ComputeSortCol(t.GetViewSetting(), t.getSortCol(), t.getMSort()))

	// Initialize selected column index to match the current sort column
	// This ensures the highlight starts at the sorted column
	newSortCol := t.getSortCol()
	if oldSortCol.Name != newSortCol.Name {
		t.initSelectedColumn()
	}

	return data
}

func (t *Table) shouldExcludeColumn(h model1.HeaderColumn) bool {
	return (h.Hide || (!t.wide && h.Wide)) ||
		(h.Name == "NAMESPACE" && !t.GetModel().ClusterWide()) ||
		(h.MX && !t.hasMetrics)
}

func (t *Table) UpdateUI(cdata, data *model1.TableData) {
	t.Clear()
	t.refreshHeaders(cdata)
	cdata.Sort(t.getSortCol())

	pads := make(MaxyPad, cdata.HeaderCount())
	ComputeMaxColumns(pads, t.getSortCol().Name, cdata)
	cdata.RowsRange(func(row int, re model1.RowEvent) bool {
		ore, ok := data.FindRow(re.Row.ID)
		if !ok {
			slog.Error("Unable to find original row event", slogs.RowID, re.Row.ID)
			return true
		}
		t.buildRow(row+1, &re, &ore, cdata.Header(), pads)

		return true
	})

	t.updateSelection(true)
	t.UpdateTitle()
}

// Draw repaints the table, re-cutting the clipped column first when the viewport changed: only the draw knows how wide
// the row finally is, and g1t owns the marker a cut row ends with.
func (t *Table) Draw(screen tcell.Screen) {
	t.refit()
	t.clipColumns()
	t.Table.Draw(screen)
}

// viewportChanged reports whether the cells were built for another width than the one this draw gets.
func (t *Table) viewportChanged() bool {
	width := t.InnerWidth()
	if width <= 0 || width == t.builtWidth {
		return false
	}
	t.builtWidth = width

	return true
}

// refit rebuilds the cells for the width of this draw when the viewport is not the one they were built for.
func (t *Table) refit() {
	if !t.viewportChanged() || t.GetModel() == nil || t.GetModel().Peek().HeaderCount() == 0 {
		return
	}
	data := t.GetModel().Peek()
	t.UpdateUI(t.Update(data, t.hasMetrics), data)
}

// clipColumns ends the column the viewport cuts with g1t's own marker; left to tview, the mark inherits the cell style
// and reads as content instead of as an edge. Every cell of that column is sized to the room the draw keeps for it, so a
// value the room holds whole is never marked and tview finds nothing left to cut.
func (t *Table) clipColumns() {
	if !t.clip.stale(t.InnerWidth(), t.GetRowCount()) {
		return
	}
	edge, left := edgeColumn(t.columnWidths(), t.InnerWidth())
	if edge < 0 || left <= 0 {
		return
	}
	mark := t.ellipsisMark()
	for row := range t.GetRowCount() {
		cell := t.GetCell(row, edge)
		if cell == nil {
			continue
		}
		cell.SetText(clipText(cell.Text, left, mark))
	}
}

// clipText sizes one cell of the cut column to the cells the viewport keeps. The trailing padding a left-aligned column
// carries is not content: a value the room still holds keeps its whole text and no marker, and only a wider value is cut
// and ends with the marker.
func clipText(text string, width int, mark string) string {
	content := strings.TrimRight(text, " ")
	if render.VisibleWidth(content) <= width {
		return Pad(content, width)
	}

	return render.TruncateMarked(content, width, mark)
}

// columnWidths reports the widest cell of each column, which is the width the draw gives that column.
func (t *Table) columnWidths() MaxyPad {
	widths := make(MaxyPad, t.GetColumnCount())
	for row := range t.GetRowCount() {
		for col := range widths {
			cell := t.GetCell(row, col)
			if cell == nil {
				continue
			}
			if width := render.VisibleWidth(cell.Text); width > widths[col] {
				widths[col] = width
			}
		}
	}

	return widths
}

// InnerWidth reports the cells a drawn row has, which is the room a layout of fixed columns plans against.
func (t *Table) InnerWidth() int {
	_, _, width, _ := t.GetInnerRect()

	return width
}

// ClipText cuts one cell's text to the cells a layout gives it, ending a cut with the marker the table paints for a row
// the viewport cuts, so a column sized by its own layout says that its text continues instead of stopping bare.
func (t *Table) ClipText(text string, width int) string {
	return clipText(text, width, t.ellipsisMark())
}

// TextWidth reports the widest content one column of a drawn row shows uncut, given the columns to its left: the drawn
// row's width less each of those columns and the cell that separates them, less the padding cell every cell carries.
// A cell sized against it survives the draw whole, so its text is never clipped.
func (t *Table) TextWidth(gutter ...int) int {
	widths := t.columnWidths()
	row := t.InnerWidth()
	for _, col := range gutter {
		if col < 0 || col >= len(widths) {
			continue
		}
		row -= widths[col] + columnGap
	}

	return row - columnGap
}

// edgeColumn names the column the viewport cuts and the cells it still shows: the draw gives every column its widest
// cell and one separating cell until the width runs out.
func edgeColumn(widths MaxyPad, netWidth int) (col, left int) {
	var used int
	for col, width := range widths {
		if used >= netWidth {
			return col, 0
		}
		if used+width > netWidth {
			return col, netWidth - used
		}
		used += width + columnGap
	}

	return -1, 0
}

// EllipsisMark returns the marker a clipped row ends with, tagged so it renders in its own color.
func (t *Table) EllipsisMark() string {
	return t.ellipsisMark()
}

// ellipsisMark returns the marker a clipped row ends with, tagged so it renders in its own color.
func (t *Table) ellipsisMark() string {
	return "[" + t.ellipsisColor().String() + "::]" + string(tview.SemigraphicsHorizontalEllipsis)
}

// ellipsisColor picks the marker color: the configured ui.ellipsisColor, else the skin's title counter color.
func (t *Table) ellipsisColor() config.Color {
	if t.ellipsis != "" {
		return t.ellipsis
	}

	return t.styles.Frame().Title.CounterColor
}

func (t *Table) buildRow(r int, re, ore *model1.RowEvent, h model1.Header, pads MaxyPad) {
	color := model1.DefaultColorer
	if t.colorerFn != nil {
		color = t.colorerFn
	}

	marked := t.IsMarked(re.Row.ID)
	ns := t.GetModel().GetNamespace()
	var col int
	for c, field := range re.Row.Fields {
		if !t.columnShown(h, c) {
			continue
		}
		text := cellText(re, ore, h, c, field, pads)
		cell := t.newCell(text, h[c].Align, t.fieldColorOf(re, c, color(ns, h, re)), marked)
		if col == 0 {
			cell.SetReference(re.Row.ID)
		}
		t.SetCell(r, col, cell)
		col++
	}
}

// columnShown reports whether field c has a header column the current mode shows; an overflowing field is logged.
func (t *Table) columnShown(h model1.Header, c int) bool {
	if c >= len(h) {
		slog.Error("Field/header overflow detected. Check your mappings!",
			slogs.GVR, t.GVR(),
			slogs.Cell, c,
			slogs.HeaderSize, len(h),
		)

		return false
	}

	return !t.shouldExcludeColumn(h[c])
}

// cellText renders one field: the delta against the previous value, the column's decorator, then its padding.
func cellText(re, ore *model1.RowEvent, h model1.Header, c int, field string, pads MaxyPad) string {
	if !re.Deltas.IsBlank() && !h.IsTimeCol(c) {
		field += Deltas(previousField(re, ore, c), field)
	}
	if h[c].Decorator != nil {
		field = h[c].Decorator(field)
	}
	if h[c].Align == tview.AlignLeft {
		field = formatCell(field, pads[c])
	}

	return field
}

// previousField is the field's prior value: the row delta when it carries the column, else the previous row's.
func previousField(re, ore *model1.RowEvent, c int) string {
	if c < len(ore.Deltas) {
		if c < len(re.Deltas) {
			return re.Deltas[c]
		}

		return ore.Deltas[c]
	}

	return ""
}

// newCell wraps the text in a cell that fills the row; the marked row takes the mark color.
func (t *Table) newCell(text string, align int, textColor tcell.Color, marked bool) *tview.TableCell {
	cell := tview.NewTableCell(text)
	cell.SetExpansion(1)
	cell.SetAlign(align)
	cell.SetTextColor(textColor)
	if marked {
		cell.SetTextColor(t.styles.Table().MarkColor.Color())
	}

	return cell
}

func (t *Table) fieldColorOf(re *model1.RowEvent, col int, rowColor tcell.Color) tcell.Color {
	if fc := t.FieldColor(re.Row, col); fc != tcell.ColorDefault {
		return fc
	}

	return rowColor
}

// SortColCmd designates a sorted column.
func (t *Table) SortColCmd(name string, asc bool) func(evt *tcell.EventKey) *tcell.EventKey {
	return func(*tcell.EventKey) *tcell.EventKey {
		sc := t.getSortCol()
		sc.ASC = !sc.ASC
		if sc.Name != name {
			sc.ASC = asc
		}
		sc.Name = name
		t.setSortCol(sc)
		t.setMSort(true)

		// Sync selected column index with the new sort column
		t.initSelectedColumn()

		t.Refresh()
		return nil
	}
}

// SortInvertCmd reverses sorting order.
func (t *Table) SortInvertCmd(*tcell.EventKey) *tcell.EventKey {
	t.toggleSortCol()
	t.Refresh()

	return nil
}

// ClearMarks clear out marked items.
func (t *Table) ClearMarks() {
	t.SelectTable.ClearMarks()
	t.Refresh()
}

// Refresh update the table data.
func (t *Table) Refresh() {
	data := t.model.Peek()
	if data.HeaderCount() == 0 {
		return
	}
	cdata := t.Update(data, t.hasMetrics)
	t.UpdateUI(cdata, data)
}

// SelectedRowCell returns the undrawn value of one cell of the selected row, so a caller never reads back what the draw
// cut. The second result is false when nothing is selected or the column is not on the row.
func (t *Table) SelectedRowCell(col int) (string, bool) {
	id, ok := t.GetRowID(t.GetSelectedRowIndex())
	if !ok || id == "" {
		return "", false
	}
	data := t.model.Peek()
	if data == nil {
		return "", false
	}
	re, ok := data.FindRow(id)
	if !ok || col < 0 || col >= len(re.Row.Fields) {
		return "", false
	}

	return re.Row.Fields[col], true
}

// GetSelectedRow returns the entire selected row or nil if nothing selected.
func (t *Table) GetSelectedRow(path string) *model1.Row {
	data := t.model.Peek()
	re, ok := data.FindRow(path)
	if !ok {
		return nil
	}

	return &re.Row
}

// NameColIndex returns the index of the resource name column.
func (t *Table) NameColIndex() int {
	col := 0
	if t.GetModel().GetNamespace() == cfgdata.ClusterScope {
		return col
	}
	if t.GetModel().ClusterWide() {
		col++
	}

	return col
}

// AddHeaderCell configures a table cell header.
func (t *Table) AddHeaderCell(col int, h model1.HeaderColumn) {
	sc := t.getSortCol()
	sortCol := h.Name == sc.Name
	selectedCol := col == t.getSelectedColIdx()
	styles := t.styles.Table()
	c := tview.NewTableCell(columnIndicator(sortCol, selectedCol, sc.ASC, &styles, h.Name))
	c.SetExpansion(1)
	c.SetSelectable(false)
	c.SetAlign(h.Align)
	t.SetCell(0, col, c)
}

// refreshHeaders updates only the header row cells without rebuilding the entire table.
func (t *Table) refreshHeaders(data *model1.TableData) {
	if data == nil || data.HeaderCount() == 0 {
		return
	}
	fg := t.styles.Table().Header.FgColor.Color()
	bg := t.styles.Table().Header.BgColor.Color()
	var col int
	for _, h := range data.Header() {
		if t.shouldExcludeColumn(h) {
			continue
		}
		t.AddHeaderCell(col, h)
		c := t.GetCell(0, col)
		c.SetBackgroundColor(bg)
		c.SetTextColor(fg)
		col++
	}
}

func (t *Table) filtered(data *model1.TableData) *model1.TableData {
	return data.Filter(model1.FilterOpts{
		Toast:  t.toast,
		Filter: t.cmdBuff.GetText(),
	})
}

// CmdBuff returns the associated command buffer.
func (t *Table) CmdBuff() *model.FishBuff {
	return t.cmdBuff
}

// ShowDeleted marks row as deleted.
func (t *Table) ShowDeleted() {
	r, _ := t.GetSelection()
	cols := t.GetColumnCount()
	for x := range cols {
		t.GetCell(r, x).SetAttributes(tcell.AttrDim)
	}
}

// UpdateTitle refreshes the table title.
func (t *Table) UpdateTitle() {
	t.SetTitle(t.styleTitle())
}

func (t *Table) getTitleGVR() resource.GVR {
	t.mx.RLock()
	defer t.mx.RUnlock()

	if t.titleGVR == "" {
		return t.gvr
	}

	return t.titleGVR
}

func (t *Table) styleTitle() string {
	styles := t.styles.Frame()
	title := SkinTitle(t.titleText(), &styles)
	if buff := t.titleFilter(); buff != "" {
		return title + SkinTitle(fmt.Sprintf(SearchFmt, buff), &styles)
	}

	return title
}

// titleText names the view, its namespace scope and the shown row count.
func (t *Table) titleText() string {
	gvr := t.getTitleGVR()
	shown := render.AsThousands(t.rowCountShown())
	ns := t.titleNamespace()
	if ns == cfgdata.ClusterScope {
		return fmt.Sprintf(TitleFmt, gvr, shown)
	}

	return fmt.Sprintf(NSTitleFmt, gvr, ns, shown)
}

// rowCountShown is the title's row count: the data rows, without the header row.
func (t *Table) rowCountShown() int64 {
	rc := int64(t.GetRowCount())
	if rc > 0 {
		rc--
	}

	return rc
}

// titleNamespace is the namespace the title shows: the path or the extras override the model's namespace.
func (t *Table) titleNamespace() string {
	ns := t.GetModel().GetNamespace()
	if ns == cfgdata.BlankNamespace || ns == cfgdata.NamespaceAll || ns == cfgdata.ClusterScope {
		ns = cfgdata.NamespaceAll
	}
	if t.Path != "" {
		ns = t.Path
	}
	if t.Extras != "" {
		ns = t.Extras
	}

	return ns
}

// titleFilter is the truncated label selector or search text the command buffer or the model carries.
func (t *Table) titleFilter() string {
	buff := t.cmdBuff.GetText()
	if internal.IsLabelSelector(buff) {
		sel, err := ExtractLabelSelector(buff)
		if err != nil {
			return buff
		}

		return render.Truncate(string(sel), maxTruncate)
	}
	if l, ok := t.GetModel().GetLabelSelector().(model.LabelQuery); ok && l != "" {
		return render.Truncate(string(l), maxTruncate)
	}
	if buff != "" {
		return render.Truncate(buff, maxTruncate)
	}

	return ""
}

// ROIndicator returns an icon showing whether the session is in readonly mode or not.
func ROIndicator(ro, noIC bool) string {
	if ro {
		return icons.Glyph(icons.Lock, noIC)
	}

	return icons.Glyph(icons.Unlock, noIC)
}
