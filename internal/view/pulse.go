// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"

	"github.com/derailed/tcell/v2"
	"github.com/derailed/tview"

	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/ui"
	"github.com/bmcszk/g1t/internal/view/cmd"
)

const (
	pulseCmd   resource.GVR = "pulse"
	pulseTitle              = "Pulses"
)

// Pulse represents a command health view.
type Pulse struct {
	*tview.Grid

	app     *App
	gvr     resource.GVR
	actions *ui.KeyActions
}

// NewPulse returns a new pulse view.
func NewPulse(gvr resource.GVR) ResourceViewer {
	return &Pulse{
		Grid:    tview.NewGrid(),
		gvr:     gvr,
		actions: ui.NewKeyActions(),
	}
}

// Init initializes the view.
func (p *Pulse) Init(ctx context.Context) error {
	p.SetBorder(true)
	p.SetGap(0, 0)
	p.SetBorderPadding(0, 0, 1, 1)

	var err error
	if p.app, err = extractApp(ctx); err != nil {
		return err
	}
	p.bindKeys()
	p.SetTitle(pulseTitle)

	return nil
}

func (*Pulse) InCmdMode() bool                      { return false }
func (*Pulse) SetCommand(*cmd.Interpreter)          {}
func (*Pulse) SetFilter(string, bool)               {}
func (*Pulse) SetLabelSelector(model.Matcher, bool) {}
func (*Pulse) SetInstance(string)                   {}
func (*Pulse) AddBindKeysFn(BindKeysFunc)           {}
func (*Pulse) SetContextFn(ContextFunc)             {}
func (*Pulse) GetContextFn() ContextFunc            { return nil }
func (*Pulse) GetTable() *Table                     { return nil }
func (*Pulse) SetEnvFn(EnvFunc)                     {}

// ExtraHints returns additional hints.
func (*Pulse) ExtraHints() map[string]string {
	return nil
}

// Name returns the component name.
func (*Pulse) Name() string { return pulseTitle }

// GVR returns the resource descriptor.
func (p *Pulse) GVR() resource.GVR { return p.gvr }

// App returns the app handle.
func (p *Pulse) App() *App { return p.app }

// Actions returns the active menu bindings.
func (p *Pulse) Actions() *ui.KeyActions { return p.actions }

// Hints returns the view hints.
func (p *Pulse) Hints() model.MenuHints {
	return p.actions.Hints()
}

func (p *Pulse) bindKeys() {
	p.actions.Add(tcell.KeyEscape, ui.NewKeyAction("Back", p.app.PrevCmd, true))
}

// Start starts the view.
func (*Pulse) Start() {}

// Stop terminates the view.
func (*Pulse) Stop() {}

// UpdateTitle updates the view title.
func (*Pulse) UpdateTitle() {}

// Refresh updates the view.
func (*Pulse) Refresh() {}
