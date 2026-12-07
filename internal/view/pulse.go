// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"fmt"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/tchart"
	"github.com/bmcszk/g1t/internal/ui"
	"github.com/bmcszk/g1t/internal/view/cmd"
)

const (
	pulseCmd   resource.GVR = "pulse"
	pulseTitle              = "Pulses"

	pulseColumns = 2
)

// pulseSeries is the chart order: the worktree, then the remote tracking, then the history rate.
var pulseSeries = []string{
	model.SeriesDirty,
	model.SeriesAhead,
	model.SeriesBehind,
	model.SeriesStashes,
	model.SeriesUnpushed,
	model.SeriesCommitRate,
}

// pulseDrills maps a charted series to the view that lists its rows.
var pulseDrills = map[string]resource.GVR{
	model.SeriesDirty:      statusCmd,
	model.SeriesAhead:      branchesCmd,
	model.SeriesBehind:     branchesCmd,
	model.SeriesStashes:    stashesCmd,
	model.SeriesUnpushed:   branchesCmd,
	model.SeriesCommitRate: commitCmd,
}

// Charts is the pulse view's chart set, keyed by series label.
type Charts map[string]Graphable

// Graphable is the chart surface the pulse view drives; the tchart sparkline and gauge both satisfy it.
type Graphable interface {
	tview.Primitive

	// ID returns the chart identity, which is the series label.
	ID() string

	// SetLegend sets the reading drawn under the chart.
	SetLegend(string)

	// SetMax raises the chart scale ceiling.
	SetMax(float64)

	// GetMax returns the chart scale ceiling.
	GetMax() float64

	// AddMetric appends one reading to the chart series.
	AddMetric(time.Time, float64)

	// SetSeriesColors sets the chart series colors.
	SetSeriesColors(...tcell.Color)

	// GetSeriesColorNames returns the series color names.
	GetSeriesColorNames() []string

	// SetFocusColorNames sets the focus color names.
	SetFocusColorNames(fg, bg string)

	// SetBackgroundColor sets the chart background color.
	SetBackgroundColor(tcell.Color)

	// IsDial returns true for a dial chart.
	IsDial() bool
}

// pulseSlot is one chart's grid cell.
type pulseSlot struct {
	label  string
	column int
	row    int
}

// pulseSlots lays the series out in reading order, two charts per row.
func pulseSlots(labels []string) []pulseSlot {
	slots := make([]pulseSlot, 0, len(labels))
	for i, label := range labels {
		slots = append(slots, pulseSlot{label: label, column: i % pulseColumns, row: i / pulseColumns})
	}

	return slots
}

// pulseDrillTarget resolves the view a charted series drills into.
func pulseDrillTarget(series string) (resource.GVR, bool) {
	target, ok := pulseDrills[series]

	return target, ok
}

// pulseLegend names the series and its reading; a series git cannot answer reads n/a.
func pulseLegend(point model.HealthPoint) string {
	if point.Value == model.ValueNA {
		return fmt.Sprintf(" %s n/a ", point.Label)
	}

	return fmt.Sprintf(" %s %d ", point.Label, point.Value)
}

// pulseWatch is the repo watcher the pulse view drives; it ticks the model on every ref, index, or packed-refs write.
type pulseWatch interface {
	Start() error
	Terminate()
}

// Pulse represents the repo-health view: one chart per series, each drilling into its source view.
type Pulse struct {
	*tview.Grid

	app     *App
	gvr     resource.GVR
	actions *ui.KeyActions
	model   *model.Pulse
	source  model.SummarySource
	watch   pulseWatch
	charts  Charts
	order   []string
	cursor  int
	started bool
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
	if p.source == nil {
		p.source = dao.NewGitSummary(nil, dao.DefaultSummarySince)
	}
	p.bindKeys()
	p.SetTitle(pulseTitle)
	// The page stack hands the focus to the grid, so the grid keeps the same key table as its charts.
	p.SetInputCapture(p.keyboard)
	p.buildCharts()
	p.model = model.NewPulse(p.source, p.app.RepoPath())
	p.focusChart(0)

	return nil
}

func (p *Pulse) buildCharts() {
	p.charts = make(Charts, len(pulseSeries))
	p.order = make([]string, 0, len(pulseSeries))
	for _, slot := range pulseSlots(pulseSeries) {
		p.charts[slot.label] = p.makeChart(slot)
		p.order = append(p.order, slot.label)
	}
}

func (p *Pulse) makeChart(slot pulseSlot) Graphable {
	chart := tchart.NewSparkLine(slot.label, "")
	styles := p.app.Styles.Charts()
	paintChart(chart, slot.label, &styles)
	chart.SetInputCapture(p.keyboard)
	p.AddItem(chart, slot.row, slot.column, 1, 1, 0, 0, false)

	return chart
}

// paintChart colors one chart: the skin's own series colors when it names the series, the shared chart pair otherwise.
func paintChart(chart Graphable, series string, styles *config.Charts) {
	chart.SetFocusColorNames(styles.FocusFgColor.String(), styles.FocusBgColor.String())
	chart.SetBackgroundColor(styles.ChartBgColor.Color())
	if colors, ok := styles.ResourceColors[series]; ok {
		chart.SetSeriesColors(colors.Colors()...)
		return
	}
	chart.SetSeriesColors(styles.DefaultChartColors.Colors()...)
}

// StylesChanged repaints the charts from the active skin.
func (p *Pulse) StylesChanged(s *config.Styles) {
	styles := s.Charts()
	p.SetBackgroundColor(styles.BgColor.Color())
	for series, chart := range p.charts {
		paintChart(chart, series, &styles)
	}
}

// PulseChanged draws one reading on its chart; the watcher ticks off the event loop, so the repaint is queued there.
func (p *Pulse) PulseChanged(point model.HealthPoint) {
	onEventLoop(p.app, func() { p.drawPoint(point) })
}

// PulseFailed reports a repo-health read failure.
func (p *Pulse) PulseFailed(err error) {
	onEventLoop(p.app, func() { p.app.Flash().Err(err) })
}

func (p *Pulse) drawPoint(point model.HealthPoint) {
	chart, ok := p.charts[point.Label]
	if !ok {
		return
	}
	chart.SetLegend(pulseLegend(point))
	if point.Value == model.ValueNA {
		return
	}
	chart.SetMax(float64(max(point.Value, 1)))
	chart.AddMetric(time.Now(), float64(point.Value))
}

func (p *Pulse) bindKeys() {
	p.actions.Bulk(ui.KeyMap{
		tcell.KeyEscape:  ui.NewKeyAction("Back", p.app.PrevCmd, true),
		tcell.KeyEnter:   ui.NewKeyAction("Goto", p.gotoCmd, true),
		tcell.KeyTab:     ui.NewKeyAction("Next", p.focusCmd(1), true),
		tcell.KeyBacktab: ui.NewKeyAction("Prev", p.focusCmd(-1), true),
		ui.KeyH:          ui.NewKeyAction("Prev", p.focusCmd(-1), false),
		ui.KeyL:          ui.NewKeyAction("Next", p.focusCmd(1), false),
		ui.KeyJ:          ui.NewKeyAction("Down", p.focusCmd(pulseColumns), false),
		ui.KeyK:          ui.NewKeyAction("Up", p.focusCmd(-pulseColumns), false),
	})
}

func (p *Pulse) keyboard(evt *tcell.EventKey) *tcell.EventKey {
	if action, ok := p.actions.Get(ui.AsKey(evt)); ok {
		return action.Action(evt)
	}

	return evt
}

func (p *Pulse) focusCmd(step int) func(*tcell.EventKey) *tcell.EventKey {
	return func(*tcell.EventKey) *tcell.EventKey {
		p.focusChart(p.cursor + step)

		return nil
	}
}

func (p *Pulse) focusChart(index int) {
	if len(p.order) == 0 {
		return
	}
	cursor := (index%len(p.order) + len(p.order)) % len(p.order)
	p.cursor = cursor
	p.app.SetFocus(p.charts[p.order[cursor]])
}

// gotoCmd drills into the source view of the focused chart.
func (p *Pulse) gotoCmd(*tcell.EventKey) *tcell.EventKey {
	if len(p.order) == 0 {
		return nil
	}
	target, ok := pulseDrillTarget(p.order[p.cursor])
	if !ok {
		return nil
	}
	p.app.gotoResource(string(target), "", true, true)

	return nil
}

// InCmdMode reports whether the prompt is active.
func (*Pulse) InCmdMode() bool { return false }

// SetCommand sets the current command.
func (*Pulse) SetCommand(*cmd.Interpreter) {}

// SetFilter sets the filter text.
func (*Pulse) SetFilter(string, bool) {}

// SetLabelSelector sets the row matcher.
func (*Pulse) SetLabelSelector(model.Matcher, bool) {}

// SetInstance sets a specific resource instance.
func (*Pulse) SetInstance(string) {}

// AddBindKeysFn adds menu actions.
func (*Pulse) AddBindKeysFn(BindKeysFunc) {}

// SetContextFn enhances the view context.
func (*Pulse) SetContextFn(ContextFunc) {}

// GetContextFn returns the context enhancer.
func (*Pulse) GetContextFn() ContextFunc { return nil }

// SetEnvFn sets the environment function.
func (*Pulse) SetEnvFn(EnvFunc) {}

// GetTable returns the view table, which a chart view does not have.
func (*Pulse) GetTable() *Table { return nil }

// ExtraHints returns additional hints.
func (*Pulse) ExtraHints() map[string]string { return nil }

// Name returns the component name.
func (*Pulse) Name() string { return pulseTitle }

// GVR returns the resource descriptor.
func (p *Pulse) GVR() resource.GVR { return p.gvr }

// App returns the app handle.
func (p *Pulse) App() *App { return p.app }

// Actions returns the active menu bindings.
func (p *Pulse) Actions() *ui.KeyActions { return p.actions }

// Hints returns the view hints.
func (p *Pulse) Hints() model.MenuHints { return p.actions.Hints() }

// Start reads the repo summary once and subscribes to the repo watcher ticks.
func (p *Pulse) Start() {
	if p.started {
		return
	}
	p.started = true
	p.model.AddListener(p)
	p.app.Styles.AddListener(p)
	if p.watch == nil {
		p.watch = dao.NewWatcher(p.app.RepoPath(), p.model)
	}
	if err := p.watch.Start(); err != nil {
		p.app.Flash().Err(err)
		return
	}
	_ = p.model.Refresh(context.Background())
}

// Stop terminates the watch and drops the chart subscription.
func (p *Pulse) Stop() {
	if !p.started {
		return
	}
	p.started = false
	p.model.RemoveListener(p)
	p.app.Styles.RemoveListener(p)
	if p.watch != nil {
		p.watch.Terminate()
	}
}

// UpdateTitle updates the view title.
func (*Pulse) UpdateTitle() {}

// Refresh re-reads the repo summary.
func (p *Pulse) Refresh() {
	_ = p.model.Refresh(context.Background())
}
