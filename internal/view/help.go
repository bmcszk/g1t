// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/render"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/ui"
	"github.com/bmcszk/g1t/internal/view/cmd"
)

const (
	helpCmdName     = resource.GVR("help")
	helpTitle       = "Help"
	helpTitleFm     = " [%s::b]%s "
	everyTableTitle = "EVERY TABLE"
)

// The GENERAL column's task ranks. Hints sharing a rank read in description order, so a rank names one step: the three
// discovery keys lead, then leaving the view, then the chrome toggles, then the field pair, then undo before redo.
const (
	generalGroupDiscovery = iota + 1
	generalGroupLeaving
	generalGroupChrome
	generalGroupFields
	generalGroupUndo
	generalGroupRedo
)

// HelpFunc processes menu hints.
type HelpFunc func() model.MenuHints

// actor names the component owning the bound key actions.
type actor interface {
	Actions() *ui.KeyActions
}

// Help presents a help viewer.
type Help struct {
	*Table

	styles  *config.Styles
	hints   HelpFunc
	maxRows int
}

// helpSection is one titled pair of columns of the help view: the keys on the left, their descriptions on the right.
type helpSection struct {
	title string
	hints model.MenuHints
}

// NewHelp returns a new help viewer.
func NewHelp(app *App) *Help {
	h := Help{
		Table: NewTable(helpCmdName),
		hints: func() model.MenuHints { return nil },
	}
	if top := app.Content.Top(); top != nil {
		h.hints = top.Hints
	}

	return &h
}

func (*Help) SetCommand(*cmd.Interpreter)          {}
func (*Help) SetFilter(string, bool)               {}
func (*Help) SetLabelSelector(model.Matcher, bool) {}

// Init initializes the component.
func (h *Help) Init(ctx context.Context) error {
	if err := h.Table.Init(ctx); err != nil {
		return err
	}
	h.SetSelectable(false, false)
	h.SetBorder(true)
	h.SetBorderPadding(0, 0, 1, 1)
	h.bindKeys()
	h.build()
	h.app.Styles.AddListener(h)
	h.StylesChanged(h.app.Styles)

	return nil
}

// InCmdMode checks if prompt is active.
func (*Help) InCmdMode() bool {
	return false
}

// StylesChanged notifies skin changed.
func (h *Help) StylesChanged(s *config.Styles) {
	h.styles = s
	h.SetBackgroundColor(s.BgColor())
	h.resetTitle()
	h.updateStyle()
}

func (h *Help) bindKeys() {
	h.Actions().Delete(ui.KeySpace, ui.KeyCtrlSpace, ui.KeyCtrlS, ui.KeySlash)
	h.Actions().Bulk(ui.KeyMap{
		tcell.KeyEscape: ui.NewKeyAction("Back", h.app.PrevCmd, true),
		ui.KeyQ:         ui.NewKeyAction("Back", h.app.PrevCmd, false),
		ui.KeyHelp:      ui.NewKeyAction("Back", h.app.PrevCmd, false),
		tcell.KeyEnter:  ui.NewKeyAction("Back", h.app.PrevCmd, false),
	})
}

func (h *Help) build() {
	h.Clear()

	ss := h.sections()
	h.maxRows = sectionRows(ss)
	for i, s := range ss {
		keyWidth, descWidth := hintWidths(s.hints)
		h.addSection(i*2, s.title, s.hints, keyWidth, descWidth)
	}
}

// sectionRows is the hint count of the tallest section, which pads every column to the height of that one.
func sectionRows(ss []helpSection) int {
	var rows int
	for _, s := range ss {
		rows = max(rows, len(s.hints))
	}

	return rows
}

// hintWidths sizes one section's key and description columns to its own widest hint, so a long description in one
// column cannot push every later column off a narrow terminal. The extra key cell is the gap before the description;
// the table adds one more between the columns.
func hintWidths(hh model.MenuHints) (keyWidth, descWidth int) {
	for _, hint := range hh {
		keyWidth = max(keyWidth, len(ui.ToMnemonic(hint.Mnemonic)))
		descWidth = max(descWidth, len(hint.Display()))
	}

	return keyWidth + 1, descWidth
}

// sections lays the help out as columns in reading order: the keys of the view on top, then the keys every table
// answers, then the general and navigation keys, then the hotkeys this view binds. An empty section takes no column.
func (h *Help) sections() []helpSection {
	top := h.app.Content.Top()
	ss := make([]helpSection, 0, 5)
	for _, s := range []helpSection{
		{title: viewColumnTitle(top), hints: h.hints()},
		{title: everyTableTitle, hints: sharedTableHints(top)},
		{title: "GENERAL", hints: h.showGeneral()},
		{title: "NAVIGATION", hints: h.showNav()},
		{title: "HOTKEYS", hints: h.showHotKeys()},
	} {
		if len(s.hints) == 0 {
			continue
		}
		sort.Sort(s.hints)
		ss = append(ss, s)
	}

	return ss
}

func (*Help) showNav() model.MenuHints {
	return model.MenuHints{
		{
			Mnemonic:    "up",
			Description: "Up",
		},
		{
			Mnemonic:    "down",
			Description: "Down",
		},
		{
			Mnemonic:    "Ctrl-b",
			Description: "Page Up",
		},
		{
			Mnemonic:    "Ctrl-f",
			Description: "Page Down",
		},
		{
			Mnemonic:    "home",
			Description: "Goto Top",
		},
		{
			Mnemonic:    "end",
			Description: "Goto Bottom",
		},
		{
			Mnemonic:    "[",
			Description: "History Back",
		},
		{
			Mnemonic:    "]",
			Description: "History Forward",
		},
		{
			Mnemonic:    "-",
			Description: "Last View",
		},
	}
}

func (h *Help) showHotKeys() model.MenuHints {
	top, ok := h.app.Content.Top().(actor)
	if !ok {
		return nil
	}

	return top.Actions().HotKeyHints()
}

// showGeneral lists the keys that answer outside any one view, ranked so the three that open the command bar, the
// filter and this help lead the column.
func (*Help) showGeneral() model.MenuHints {
	return model.MenuHints{
		{
			Mnemonic:    ":cmd",
			Description: "Command mode",
			Group:       generalGroupDiscovery,
		},
		{
			Mnemonic:    "/term",
			Description: "Filter mode",
			Group:       generalGroupDiscovery,
		},
		{
			Mnemonic:    "?",
			Description: "Help",
			Group:       generalGroupDiscovery,
		},
		{
			Mnemonic:    "esc",
			Description: "Back/Clear",
			Group:       generalGroupLeaving,
		},
		{
			Mnemonic:    "q",
			Description: "Back",
			Group:       generalGroupLeaving,
		},
		{
			Mnemonic:    ":q",
			Description: "Quit",
			Group:       generalGroupLeaving,
		},
		{
			Mnemonic:    "Ctrl-a",
			Description: "Aliases",
			Group:       generalGroupChrome,
		},
		{
			Mnemonic:    "Ctrl-r",
			Description: "Redraw",
			Group:       generalGroupChrome,
		},
		{
			Mnemonic:    "Ctrl-u",
			Description: "Clear Filter",
			Group:       generalGroupChrome,
		},
		{
			Mnemonic:    "Ctrl-e",
			Description: "Toggle Header",
			Group:       generalGroupChrome,
		},
		{
			Mnemonic:    "Ctrl-g",
			Description: "Toggle Crumbs",
			Group:       generalGroupChrome,
		},
		{
			Mnemonic:    "tab",
			Description: "Field Next",
			Group:       generalGroupFields,
		},
		{
			Mnemonic:    "backtab",
			Description: "Field Previous",
			Group:       generalGroupFields,
		},
		{
			Mnemonic:    "z",
			Description: "Undo",
			Group:       generalGroupUndo,
		},
		{
			Mnemonic:    "Shift-z",
			Description: "Redo",
			Group:       generalGroupRedo,
		},
	}
}

func (h *Help) resetTitle() {
	h.SetTitle(fmt.Sprintf(helpTitleFm, h.styles.G1t.Help.SectionColor, helpTitle))
}

func (h *Help) addSpacer(c int) {
	cell := tview.NewTableCell("")
	cell.SetExpansion(1)
	h.SetCell(0, c, cell)
}

func (h *Help) addSection(c int, title string, hh model.MenuHints, keyWidth, descWidth int) {
	row := 0
	h.SetCell(row, c, h.titleCell(title))
	h.addSpacer(c + 1)
	row++

	for _, hint := range hh {
		col := c
		h.SetCell(row, col, padCellWithRef(ui.ToMnemonic(hint.Mnemonic), keyWidth, hint.Mnemonic))
		col++
		h.SetCell(row, col, padCell(hint.Display(), descWidth))
		row++
	}

	if len(hh) >= h.maxRows {
		return
	}

	for i := h.maxRows - len(hh); i > 0; i-- {
		col := c
		h.SetCell(row, col, padCell("", keyWidth))
		col++
		h.SetCell(row, col, padCell("", descWidth))
		row++
	}
}

func (h *Help) updateStyle() {
	var (
		style   = tcell.StyleDefault.Background(h.styles.G1t.Help.BgColor.Color())
		key     = style.Foreground(h.styles.G1t.Help.KeyColor.Color()).Bold(true)
		numKey  = style.Foreground(h.app.Styles.G1t.Help.NumKeyColor.Color()).Bold(true)
		info    = style.Foreground(h.app.Styles.G1t.Help.FgColor.Color())
		heading = style.Foreground(h.app.Styles.G1t.Help.SectionColor.Color())
	)
	for col := range h.GetColumnCount() {
		for row := range h.GetRowCount() {
			c := h.GetCell(row, col)
			if c == nil {
				continue
			}
			switch {
			case row == 0:
				c.SetStyle(heading)
			case col%2 != 0:
				c.SetStyle(info)
			default:
				if _, err := strconv.Atoi(extractRef(c)); err == nil {
					c.SetStyle(numKey)
					continue
				}
				c.SetStyle(key)
			}
		}
	}
}

// ----------------------------------------------------------------------------
// Helpers...

// viewColumnTitle names the first column after the view whose keys it lists, so a diff user reads GIT/DIFF over the
// staging keys instead of a heading that names nothing.
func viewColumnTitle(top model.Component) string {
	if top == nil {
		return "VIEW"
	}

	return strings.ToUpper(top.Name())
}

// sharedTableHints lists the keys every table answers as a section of its own, which keeps them out of the view column.
func sharedTableHints(top model.Component) model.MenuHints {
	if top == nil {
		return nil
	}
	ee := top.ExtraHints()
	hh := make(model.MenuHints, 0, len(ee))
	for k, d := range ee {
		hh = append(hh, model.MenuHint{Mnemonic: k, Description: d})
	}

	return hh
}

func extractRef(c *tview.TableCell) string {
	if ref, ok := c.GetReference().(string); ok {
		return ref
	}

	return c.Text
}

func (h *Help) titleCell(title string) *tview.TableCell {
	c := tview.NewTableCell(title)
	c.SetTextColor(h.Styles().G1t.Help.SectionColor.Color())
	c.SetAttributes(tcell.AttrBold)
	c.SetExpansion(1)
	c.SetAlign(tview.AlignLeft)

	return c
}

func padCellWithRef(s string, width int, ref any) *tview.TableCell {
	return padCell(s, width).SetReference(ref)
}

func padCell(s string, width int) *tview.TableCell {
	return tview.NewTableCell(render.Pad(s, width))
}
