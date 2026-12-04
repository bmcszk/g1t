// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"fmt"

	"github.com/bmcszk/g1t/internal"
	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/ui"
	"github.com/bmcszk/g1t/internal/view/cmd"
	"github.com/derailed/tcell/v2"
	"github.com/derailed/tview"
)

const xrayTitle = "Xray"

var _ ResourceViewer = (*Xray)(nil)

// Xray represents an xray tree view.
type Xray struct {
	*ui.Tree

	app   *App
	gvr   string
	envFn EnvFunc
}

// NewXray returns a new view.
func NewXray(gvr string) ResourceViewer {
	return &Xray{
		gvr:  gvr,
		Tree: ui.NewTree(),
	}
}

func (*Xray) SetCommand(*cmd.Interpreter) {}
func (*Xray) SetFilter(string, bool)      {}
func (*Xray) SetLabelSelector(any, bool)  {}

// Init initializes the view.
func (x *Xray) Init(ctx context.Context) error {
	x.envFn = x.k9sEnv

	if err := x.Tree.Init(ctx); err != nil {
		return err
	}
	var err error
	if x.app, err = extractApp(ctx); err != nil {
		return err
	}

	x.bindKeys()
	x.SetBackgroundColor(x.app.Styles.Xray().BgColor.Color())
	x.SetBorderColor(x.app.Styles.Xray().FgColor.Color())
	x.SetBorderFocusColor(x.app.Styles.Frame().Border.FocusColor.Color())
	x.SetGraphicsColor(x.app.Styles.Xray().GraphicColor.Color())
	x.SetTitle(fmt.Sprintf(" %s-%s ", xrayTitle, x.gvr))
	// TODO(t1_3): seam — the resource tree is gone with internal/xray; the neutral node type feeds the tree.
	x.SetRoot(tview.NewTreeNode("").SetExpanded(true))

	return nil
}

// InCmdMode checks if prompt is active.
func (*Xray) InCmdMode() bool {
	return false
}

// ExtraHints returns additional hints.
func (*Xray) ExtraHints() map[string]string {
	return nil
}

// SetInstance sets specific resource instance.
func (*Xray) SetInstance(string) {}

func (x *Xray) bindKeys() {
	x.Actions().Bulk(ui.KeyMap{
		tcell.KeyEscape: ui.NewKeyAction("Back", x.resetCmd, true),
		ui.KeyHelp:      ui.NewKeyAction("Help", x.app.helpCmd, true),
		ui.KeyY:         ui.NewKeyAction(yamlAction, x.viewCmd, true),
		ui.KeyD:         ui.NewKeyAction("Describe", x.describeCmd, true),
	})
}

func (x *Xray) k9sEnv() Env {
	return Env{
		"RESOURCE_NAME": x.gvr,
	}
}

func (x *Xray) resetCmd(evt *tcell.EventKey) *tcell.EventKey {
	if x.CmdBuff().IsActive() {
		x.CmdBuff().Reset()
		return nil
	}

	return x.app.PrevCmd(evt)
}

func (x *Xray) viewCmd(evt *tcell.EventKey) *tcell.EventKey {
	if x.app.inject(NewDetails(x.app, yamlAction, x.gvr, contentYAML, true).Update(""), false) != nil {
		return evt
	}

	return nil
}

func (x *Xray) describeCmd(evt *tcell.EventKey) *tcell.EventKey {
	if err := x.app.inject(NewDetails(x.app, "Describe", x.gvr, contentYAML, true).Update(""), false); err != nil {
		x.app.Flash().Err(err)
	}

	return nil
}

// TreeNodeSelected is called when a tree node is selected.
func (*Xray) TreeNodeSelected() {}

// BufferCompleted indicates input was accepted.
func (x *Xray) BufferCompleted(string, string) {}

// BufferChanged indicates the buffer was changed.
func (*Xray) BufferChanged(_, _ string) {}

// BufferActive indicates the buff activity changed.
func (x *Xray) BufferActive(state bool, k model.BufferKind) {
	x.app.BufferActive(state, k)
	if !state {
		x.app.SetFocus(x)
	}
}

func (x *Xray) defaultContext() context.Context {
	return context.WithValue(context.Background(), internal.KeyApp, x.app)
}

// Start starts the view.
func (x *Xray) Start() {
	x.CmdBuff().AddListener(x)
	x.app.Styles.AddListener(x)
}

// Stop terminates the view.
func (x *Xray) Stop() {
	x.CmdBuff().RemoveListener(x)
	x.app.Styles.RemoveListener(x)
}

func (*Xray) AddBindKeysFn(BindKeysFunc) {}

func (*Xray) SetContextFn(ContextFunc) {}

func (*Xray) GetContextFn() ContextFunc { return nil }

func (*Xray) Name() string { return xrayTitle }

func (*Xray) GetTable() *Table { return nil }

func (x *Xray) GVR() string { return x.gvr }

func (x *Xray) App() *App { return x.app }

// UpdateTitle updates the view title.
func (x *Xray) UpdateTitle() {
	x.SetTitle(fmt.Sprintf(" %s-%s ", xrayTitle, x.gvr))
}

func (*Xray) SetEnvFn(EnvFunc) {}

func (*Xray) Refresh() {}

// StylesChanged notifies the view the skin changed.
func (x *Xray) StylesChanged(s *config.Styles) {
	x.SetBackgroundColor(s.Xray().BgColor.Color())
	x.SetBorderColor(s.Xray().FgColor.Color())
	x.SetBorderFocusColor(s.Frame().Border.FocusColor.Color())
	x.SetGraphicsColor(s.Xray().GraphicColor.Color())
}
