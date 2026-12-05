// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/view/cmd"
)

const (
	pulseTestWidth  = 100
	pulseTestHeight = 30
)

func TestPulseCmd_OpensTheRepoHealthView(t *testing.T) {
	// given
	t.Chdir(buildCommitRepo(t, 1))
	a := newViewApp(t)

	// when
	err := a.command.run(cmd.NewInterpreter("pulse"), "", true, true)

	// then
	require.NoError(t, err)
	require.NotNil(t, a.Content.Current())
	assert.Equal(t, pulseTitle, a.Content.Current().Name())
}

func TestPulseInit_ChartsEveryRepoHealthSeriesInOrder(t *testing.T) {
	// given
	v := newTestPulse(t, dao.RepoSummary{})

	// then
	assert.Equal(t, []string{
		model.SeriesDirty,
		model.SeriesAhead,
		model.SeriesBehind,
		model.SeriesStashes,
		model.SeriesUnpushed,
		model.SeriesCommitRate,
	}, v.order)
	require.Len(t, v.charts, len(v.order))
	for _, label := range v.order {
		require.Contains(t, v.charts, label)
		assert.Equal(t, label, v.charts[label].ID())
	}
}

func TestPulseSlots_LayTheChartsOutTwoPerRow(t *testing.T) {
	// when
	slots := pulseSlots(pulseSeries)

	// then
	require.Len(t, slots, 6)
	assert.Equal(t, pulseSlot{label: model.SeriesDirty, column: 0, row: 0}, slots[0])
	assert.Equal(t, pulseSlot{label: model.SeriesAhead, column: 1, row: 0}, slots[1])
	assert.Equal(t, pulseSlot{label: model.SeriesBehind, column: 0, row: 1}, slots[2])
	assert.Equal(t, pulseSlot{label: model.SeriesStashes, column: 1, row: 1}, slots[3])
	assert.Equal(t, pulseSlot{label: model.SeriesUnpushed, column: 0, row: 2}, slots[4])
	assert.Equal(t, pulseSlot{label: model.SeriesCommitRate, column: 1, row: 2}, slots[5])
}

func TestPulseInit_TakesSeriesColorsFromTheSkinKeys(t *testing.T) {
	// given
	v := newTestPulse(t, dao.RepoSummary{})

	// then
	assert.Contains(t, v.charts[model.SeriesDirty].GetSeriesColorNames(), "orangered")
	assert.Contains(t, v.charts[model.SeriesAhead].GetSeriesColorNames(), "palegreen")
	assert.NotEqual(t,
		v.charts[model.SeriesDirty].GetSeriesColorNames()[0],
		v.charts[model.SeriesAhead].GetSeriesColorNames()[0],
	)
}

func TestPulseStylesChanged_RepaintsFromTheNewSkin(t *testing.T) {
	// given
	v := newTestPulse(t, dao.RepoSummary{})
	recolored := config.NewStyles()
	recolored.K9s.Views.Charts.ResourceColors[model.SeriesDirty] = config.Colors{"goldenrod", "darkgoldenrod"}

	// when
	v.StylesChanged(recolored)

	// then
	assert.Contains(t, v.charts[model.SeriesDirty].GetSeriesColorNames(), "goldenrod")
}

func TestPulseStart_AppliesTheWatcherTickToTheCharts(t *testing.T) {
	// given
	v := newTestPulse(t, dao.RepoSummary{HasUpstream: true, Dirty: 7, Ahead: 2, Stashes: 1, Commits7d: 3})
	watch := &fakePulseWatch{refresher: v.model}
	v.watch = watch

	// when
	v.Start()

	// then
	require.True(t, watch.started)
	text := allScreenText(drawPulse(t, v), pulseTestWidth, pulseTestHeight)
	assert.Contains(t, text, "dirty 7")
	assert.Contains(t, text, "ahead 2")
	assert.Contains(t, text, "stashes 1")
	assert.Contains(t, text, "commits/7d 3")
	assert.Contains(t, text, "behind 0")
	assert.True(t, hasSparkGlyph(text), "a charted reading draws a spark block")
}

func TestPulseStart_MarksUnknownTrackingAsNA(t *testing.T) {
	// given
	v := newTestPulse(t, dao.RepoSummary{Dirty: 1})
	v.watch = &fakePulseWatch{refresher: v.model}

	// when
	v.Start()

	// then
	text := allScreenText(drawPulse(t, v), pulseTestWidth, pulseTestHeight)
	assert.Contains(t, text, "ahead n/a")
	assert.Contains(t, text, "behind n/a")
	assert.Contains(t, text, "unpushed n/a")
}

func TestPulseStop_TerminatesTheWatcherAndStopsUpdates(t *testing.T) {
	// given
	source := &fakeSummary{rows: []any{dao.RepoSummary{HasUpstream: true, Dirty: 1}}}
	v := newPulseWithSource(t, source)
	watch := &fakePulseWatch{refresher: v.model}
	v.watch = watch
	v.Start()
	source.rows = []any{dao.RepoSummary{HasUpstream: true, Dirty: 9}}

	// when
	v.Stop()
	require.NoError(t, v.model.Refresh(t.Context()))

	// then
	assert.True(t, watch.terminated)
	text := allScreenText(drawPulse(t, v), pulseTestWidth, pulseTestHeight)
	assert.Contains(t, text, "dirty 1")
	assert.NotContains(t, text, "dirty 9")
}

func TestPulseDrillTarget_MapsEachSeriesToItsSourceView(t *testing.T) {
	uu := map[string]resource.GVR{
		model.SeriesDirty:      statusCmd,
		model.SeriesAhead:      branchesCmd,
		model.SeriesBehind:     branchesCmd,
		model.SeriesStashes:    stashesCmd,
		model.SeriesUnpushed:   branchesCmd,
		model.SeriesCommitRate: commitCmd,
	}

	for series, want := range uu {
		got, ok := pulseDrillTarget(series)
		assert.Truef(t, ok, "series %q has no drill target", series)
		assert.Equalf(t, want, got, "series %q", series)
	}
}

func TestPulseDrillTarget_RejectsAnUnchartedSeries(t *testing.T) {
	// when
	_, ok := pulseDrillTarget("blee")

	// then
	assert.False(t, ok)
}

func TestPulseLegend_ShowsTheReading(t *testing.T) {
	assert.Equal(t, " dirty 4 ", pulseLegend(model.HealthPoint{Label: model.SeriesDirty, Value: 4}))
	assert.Equal(t, " ahead n/a ", pulseLegend(model.HealthPoint{Label: model.SeriesAhead, Value: model.ValueNA}))
}

func newTestPulse(t *testing.T, summary dao.RepoSummary) *Pulse {
	t.Helper()

	return newPulseWithSource(t, fakeSummary{rows: []any{summary}})
}

func newPulseWithSource(t *testing.T, source model.SummarySource) *Pulse {
	t.Helper()

	v, ok := NewPulse(pulseCmd).(*Pulse)
	require.True(t, ok)
	v.source = source
	require.NoError(t, v.Init(makeContext(t)))

	return v
}

func drawPulse(t *testing.T, v *Pulse) tcell.SimulationScreen {
	t.Helper()

	screen := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, screen.Init())
	t.Cleanup(screen.Fini)
	screen.SetSize(pulseTestWidth, pulseTestHeight)
	v.SetRect(0, 0, pulseTestWidth, pulseTestHeight)
	v.Draw(screen)

	return screen
}

func hasSparkGlyph(text string) bool {
	return strings.ContainsAny(text, "▁▂▃▄▅▆▇█")
}

type fakeSummary struct {
	rows []any
	err  error
}

func (f fakeSummary) List(context.Context, string) ([]any, error) {
	return f.rows, f.err
}

type fakePulseWatch struct {
	refresher  dao.Refresher
	started    bool
	terminated bool
}

func (w *fakePulseWatch) Start() error {
	w.started = true

	return w.refresher.Refresh(context.Background())
}

func (w *fakePulseWatch) Terminate() {
	w.terminated = true
}
