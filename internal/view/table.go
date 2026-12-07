// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"log/slog"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gdamore/tcell/v2"

	"github.com/bmcszk/g1t/internal"
	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/render"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/slogs"
	"github.com/bmcszk/g1t/internal/ui"
	"github.com/bmcszk/g1t/internal/view/cmd"
)

// tableHints names the keys every table shares, so Hints drops them and the help view lists them per view.
var tableHints = map[tcell.Key]string{
	ui.KeySpace:         "Mark",
	ui.KeyCtrlSpace:     "Mark Range",
	ui.KeyCtrlBackslash: "Marks Clear",
	ui.KeyCtrlS:         "Save",
}

// Table represents a table viewer.
type Table struct {
	*ui.Table

	app        *App
	enterFn    EnterFunc
	envFn      EnvFunc
	bindKeysFn []BindKeysFunc
	command    *cmd.Interpreter
}

// NewTable returns a new viewer.
func NewTable(gvr resource.GVR) *Table {
	t := Table{
		Table: ui.NewTable(gvr),
	}
	t.envFn = t.defaultEnv

	return &t
}

// Init initializes the component.
func (t *Table) Init(ctx context.Context) (err error) {
	if t.app, err = extractApp(ctx); err != nil {
		return err
	}
	ctx = context.WithValue(ctx, internal.KeyStyles, t.app.Styles)
	ctx = context.WithValue(ctx, internal.KeyViewConfig, t.app.CustomView())
	t.Table.SetEllipsisColor(t.app.Config.G1t.UI.EllipsisColor)
	t.Table.Init(ctx)
	if !t.app.Config.G1t.UI.Reactive {
		if err := t.app.RefreshCustomViews(); err != nil {
			slog.Warn("CustomViews load failed", slogs.Error, err)
			t.app.Logo().Warn("Views load failed!")
		}
		if err := t.app.RefreshCustomJumps(); err != nil {
			slog.Warn("CustomJumps load failed", slogs.Error, err)
		}
	}
	t.SetInputCapture(t.keyboard)
	t.bindKeys()
	t.GetModel().SetRefreshRate(t.app.Config.G1t.RefreshDuration())
	t.CmdBuff().AddListener(t)

	return nil
}

// SetCommand sets the current command.
func (t *Table) SetCommand(i *cmd.Interpreter) {
	t.command = i
}

var stripHeaderRX = regexp.MustCompile(`\[.+\](\w+)\[.+\]`)

// HeaderIndex returns index of a given column or false if not found.
func (t *Table) HeaderIndex(colName string) (int, bool) {
	for i := range t.GetColumnCount() {
		h := t.GetCell(0, i)
		if h == nil {
			continue
		}
		s := h.Text
		if mm := stripHeaderRX.FindStringSubmatch(s); len(mm) == 2 {
			s = mm[1]
		}
		if s == colName {
			return i, true
		}
	}

	return 0, false
}

// SendKey sends a keyboard event (testing only!).
func (t *Table) SendKey(evt *tcell.EventKey) {
	t.app.Prompt().SendKey(evt)
}

func (t *Table) keyboard(evt *tcell.EventKey) *tcell.EventKey {
	key := evt.Key()

	// Handle Shift+Left/Right for column selection
	if evt.Modifiers()&tcell.ModShift != 0 {
		if key == tcell.KeyLeft {
			t.Table.SelectPrevColumn()
			return nil
		}
		if key == tcell.KeyRight {
			t.Table.SelectNextColumn()
			return nil
		}
	}

	if key == tcell.KeyUp || key == tcell.KeyDown {
		return evt
	}

	if a, ok := t.Actions().Get(ui.AsKey(evt)); ok && !t.app.Content.IsTopDialog() {
		return a.Action(evt)
	}

	return evt
}

// Name returns the table name.
func (t *Table) Name() string { return string(t.GVR()) }

// AddBindKeysFn adds additional key bindings.
func (t *Table) AddBindKeysFn(f BindKeysFunc) {
	t.bindKeysFn = append(t.bindKeysFn, f)
}

// ExtraHints returns the table keys this view still answers, which stay out of its own menu hints.
func (t *Table) ExtraHints() map[string]string {
	ee := make(map[string]string, len(tableHints)+2)
	for k, d := range tableHints {
		if a, ok := t.Actions().Get(k); ok && a.Opts.Shared && a.Description == d {
			ee[tcell.KeyNames[k]] = d
		}
	}
	ee["Shift-Left"] = "Select Previous Column"
	ee["Shift-Right"] = "Select Next Column"

	return ee
}

// SetEnvFn sets a function to pull viewer env vars for plugins.
func (t *Table) SetEnvFn(f EnvFunc) { t.envFn = f }

// EnvFn returns an plugin env function if available.
func (t *Table) EnvFn() EnvFunc {
	return t.envFn
}

func (t *Table) defaultEnv() Env {
	path := t.GetSelectedItem()
	row := t.GetSelectedRow(path)
	env := defaultEnv(path, t.GetModel().Peek().Header(), row)
	env["FILTER"] = t.CmdBuff().GetText()
	if env["FILTER"] == "" {
		env["NAMESPACE"], env["FILTER"] = dao.Namespaced(path)
	}
	env["RESOURCE_NAME"] = string(t.GVR())

	return env
}

// App returns the current app handle.
func (t *Table) App() *App {
	return t.app
}

// Start runs the component.
func (t *Table) Start() {
	t.Stop()
	t.CmdBuff().AddListener(t)
	t.Styles().AddListener(t.Table)
	cmds := []string{string(t.Table.GVR())}
	if t.command != nil {
		if t.command.GetLine() != string(t.Table.GVR()) {
			cmds = append(cmds, t.command.GetLine())
		}
		for _, a := range t.command.Aliases() {
			cmds = append(cmds, a)
		}
	}
	t.App().CustomView().AddListeners(t.Table, cmds...)
}

// Stop terminates the component.
func (t *Table) Stop() {
	t.CmdBuff().RemoveListener(t)
	t.Styles().RemoveListener(t.Table)
	t.App().CustomView().RemoveListener(t.Table)
}

// SetEnterFn specifies the default enter behavior.
func (t *Table) SetEnterFn(f EnterFunc) {
	t.enterFn = f
}

// SetExtraActionsFn specifies custom keyboard behavior.
func (*Table) SetExtraActionsFn(BoostActionsFunc) {}

// BufferCompleted indicates input was accepted.
func (t *Table) BufferCompleted(text, _ string) {
	t.app.QueueUpdateDraw(func() {
		t.Filter(text)
	})
}

// BufferChanged indicates the buffer was changed.
func (*Table) BufferChanged(_, _ string) {}

// BufferActive indicates the buff activity changed.
func (t *Table) BufferActive(state bool, k model.BufferKind) {
	t.app.BufferActive(state, k)
	if !state {
		t.app.SetFocus(t)
	}
}

func (t *Table) saveCmd(*tcell.EventKey) *tcell.EventKey {
	if path, err := saveTable(t.app.Config.G1t.ContextScreenDumpDir(), string(t.GVR()), t.Path, t.GetFilteredData()); err != nil {
		t.app.Flash().Err(err)
	} else {
		t.app.Flash().Infof("File saved successfully: %q", render.Truncate(filepath.Base(path), 50))
	}

	return nil
}

func (t *Table) bindKeys() {
	t.Actions().Bulk(ui.KeyMap{
		ui.KeyHelp:          ui.NewKeyAction("Help", t.App().helpCmd, true),
		ui.KeySpace:         ui.NewSharedKeyAction("Mark", t.markCmd, false),
		ui.KeyCtrlSpace:     ui.NewSharedKeyAction("Mark Range", t.markSpanCmd, false),
		ui.KeyCtrlBackslash: ui.NewSharedKeyAction("Marks Clear", t.clearMarksCmd, false),
		ui.KeyCtrlS:         ui.NewSharedKeyAction("Save", t.saveCmd, false),
		ui.KeySlash:         ui.NewSharedKeyAction("Filter Mode", t.activateCmd, false),
		ui.KeyCtrlZ:         ui.NewKeyAction("Toggle Faults", t.toggleFaultCmd, false),
		ui.KeyCtrlW:         ui.NewKeyAction("Toggle Wide", t.toggleWideCmd, false),
		ui.KeyShiftN:        ui.NewKeyAction("Sort Name", t.SortColCmd(nameCol, true), false),
		ui.KeyShiftA:        ui.NewKeyAction("Sort Age", t.SortColCmd(ageCol, true), false),
		ui.KeyShiftS:        ui.NewKeyAction("Sort Status", t.SortColCmd(statusCol, true), false),
		ui.KeyShiftO:        ui.NewKeyAction("Sort Selected Column", t.sortSelectedColumnCmd, false),
	})
}

func (t *Table) toggleFaultCmd(*tcell.EventKey) *tcell.EventKey {
	t.ToggleToast()
	return nil
}

func (t *Table) toggleWideCmd(*tcell.EventKey) *tcell.EventKey {
	t.ToggleWide()
	return nil
}

func (t *Table) sortSelectedColumnCmd(*tcell.EventKey) *tcell.EventKey {
	t.Table.SortSelectedColumn()
	return nil
}

func (t *Table) cpCmd(evt *tcell.EventKey) *tcell.EventKey {
	paths := t.GetSelectedItems()
	if len(paths) == 0 {
		return evt
	}

	names := make([]string, 0, len(paths))
	for _, path := range paths {
		_, n := dao.Namespaced(path)
		names = append(names, n)
	}

	text := strings.Join(names, "\n")
	if err := clipboardWrite(text); err != nil {
		t.app.Flash().Err(err)
		return nil
	}

	if len(names) > 1 {
		t.app.Flash().Infof("%d resource names copied to clipboard...", len(names))
	} else {
		t.app.Flash().Info("Resource name copied to clipboard...")
	}

	return nil
}

func (t *Table) cpNsCmd(evt *tcell.EventKey) *tcell.EventKey {
	paths := t.GetSelectedItems()
	if len(paths) == 0 {
		return evt
	}

	namespaces := make([]string, 0, len(paths))
	for _, path := range paths {
		ns, _ := dao.Namespaced(path)
		namespaces = append(namespaces, ns)
	}

	text := strings.Join(namespaces, "\n")
	if err := clipboardWrite(text); err != nil {
		t.app.Flash().Err(err)
		return nil
	}

	if len(namespaces) > 1 {
		t.app.Flash().Infof("%d resource namespaces copied to clipboard...", len(namespaces))
	} else {
		t.app.Flash().Info("Resource namespace copied to clipboard...")
	}

	return nil
}

func (t *Table) markCmd(*tcell.EventKey) *tcell.EventKey {
	t.ToggleMark()
	t.Refresh()

	return nil
}

func (t *Table) markSpanCmd(*tcell.EventKey) *tcell.EventKey {
	t.SpanMark()
	t.Refresh()

	return nil
}

func (t *Table) clearMarksCmd(*tcell.EventKey) *tcell.EventKey {
	t.ClearMarks()
	t.Refresh()

	return nil
}

func (t *Table) activateCmd(evt *tcell.EventKey) *tcell.EventKey {
	if t.app.InCmdMode() {
		return evt
	}
	t.App().ResetPrompt(t.CmdBuff())

	return evt
}
