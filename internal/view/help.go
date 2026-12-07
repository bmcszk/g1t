// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"fmt"
	"sort"
	"strconv"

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
	helpCmdName = resource.GVR("help")
	helpTitle   = "Help"
	helpTitleFm = " [%s::b]%s "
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

	styles                   *config.Styles
	hints                    HelpFunc
	maxKey, maxDesc, maxRows int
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

func (h *Help) computeMaxes(hh model.MenuHints) {
	h.maxKey, h.maxDesc = 0, 0
	for _, hint := range hh {
		if len(hint.Mnemonic) > h.maxKey {
			h.maxKey = len(hint.Mnemonic)
		}
		if len(hint.Display()) > h.maxDesc {
			h.maxDesc = len(hint.Display())
		}
	}
	h.maxKey += 2
}

func (h *Help) computeExtraMaxes(ee map[string]string) {
	for k, v := range ee {
		if len(ui.ToMnemonic(k)) > h.maxKey {
			h.maxKey = len(ui.ToMnemonic(k))
		}
		if len(v) > h.maxDesc {
			h.maxDesc = len(v)
		}
	}
}

func (h *Help) build() {
	h.Clear()

	sections := []string{"RESOURCE", "GENERAL", "NAVIGATION"}
	h.maxRows = len(h.showGeneral())
	ff := []HelpFunc{
		h.hints,
		h.showGeneral,
		h.showNav,
	}

	var col int
	var extras map[string]string
	if top := h.app.Content.Top(); top != nil {
		extras = top.ExtraHints()
	}
	for i, section := range sections {
		hh := ff[i]()
		sort.Sort(hh)
		h.computeMaxes(hh)
		if extras != nil {
			h.computeExtraMaxes(extras)
		}
		h.addSection(col, section, hh)
		if i == 0 && extras != nil {
			h.addExtras(extras, col, len(hh))
		}
		col += 2
	}
	if hh := h.showHotKeys(); len(hh) > 0 {
		sort.Sort(hh)
		h.computeMaxes(hh)
		h.addSection(col, "HOTKEYS", hh)
	}
}

func (h *Help) addExtras(extras map[string]string, col, size int) {
	kk := make([]string, 0, len(extras))
	for k := range extras {
		kk = append(kk, k)
	}
	sort.StringSlice(kk).Sort()
	row := size + 1
	for _, k := range kk {
		h.SetCell(row, col, padCell(ui.ToMnemonic(k), h.maxKey))
		h.SetCell(row, col+1, padCell(extras[k], h.maxDesc))
		row++
	}
	if row > h.maxRows {
		h.maxRows = row
	}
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

func (*Help) showGeneral() model.MenuHints {
	return model.MenuHints{
		{
			Mnemonic:    "?",
			Description: "Help",
		},
		{
			Mnemonic:    "Ctrl-a",
			Description: "Aliases",
		},
		{
			Mnemonic:    ":cmd",
			Description: "Command mode",
		},
		{
			Mnemonic:    "/term",
			Description: "Filter mode",
		},
		{
			Mnemonic:    "esc",
			Description: "Back/Clear",
		},
		{
			Mnemonic:    "q",
			Description: "Back",
		},
		{
			Mnemonic:    "tab",
			Description: "Field Next",
		},
		{
			Mnemonic:    "backtab",
			Description: "Field Previous",
		},
		{
			Mnemonic:    "Ctrl-r",
			Description: "Redraw",
		},
		{
			Mnemonic:    "Ctrl-u",
			Description: "Clear Filter",
		},
		{
			Mnemonic:    "Ctrl-e",
			Description: "Toggle Header",
		},
		{
			Mnemonic:    "Ctrl-g",
			Description: "Toggle Crumbs",
		},
		{
			Mnemonic:    "z",
			Description: "Undo",
		},
		{
			Mnemonic:    "Shift-z",
			Description: "Redo",
		},
		{
			Mnemonic:    ":q",
			Description: "Quit",
		},
	}
}

func (h *Help) resetTitle() {
	h.SetTitle(fmt.Sprintf(helpTitleFm, h.styles.G1t.Help.SectionColor, helpTitle))
}

func (h *Help) addSpacer(c int) {
	cell := tview.NewTableCell(render.Pad("", h.maxKey))
	cell.SetExpansion(1)
	h.SetCell(0, c, cell)
}

func (h *Help) addSection(c int, title string, hh model.MenuHints) {
	if len(hh) > h.maxRows {
		h.maxRows = len(hh)
	}
	row := 0
	h.SetCell(row, c, h.titleCell(title))
	h.addSpacer(c + 1)
	row++

	for _, hint := range hh {
		col := c
		h.SetCell(row, col, padCellWithRef(ui.ToMnemonic(hint.Mnemonic), h.maxKey, hint.Mnemonic))
		col++
		h.SetCell(row, col, padCell(hint.Display(), h.maxDesc))
		row++
	}

	if len(hh) >= h.maxRows {
		return
	}

	for i := h.maxRows - len(hh); i > 0; i-- {
		col := c
		h.SetCell(row, col, padCell("", h.maxKey))
		col++
		h.SetCell(row, col, padCell("", h.maxDesc))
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
