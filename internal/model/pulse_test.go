// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package model_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/model"
)

func TestPulseRefresh_EmitsOnePointPerSeries(t *testing.T) {
	// given
	summary := dao.RepoSummary{HasUpstream: true, Ahead: 2, Behind: 1, Dirty: 3, Stashes: 4, Unpushed: 5, Commits7d: 6}
	rec := newPulseRecorder()
	pulse := model.NewPulse(fakeSummary{rows: []any{summary}}, "/repo")
	pulse.AddListener(rec)

	// when
	require.NoError(t, pulse.Refresh(t.Context()))

	// then
	assert.Equal(t, []model.HealthPoint{
		{Label: model.SeriesDirty, Value: 3},
		{Label: model.SeriesAhead, Value: 2},
		{Label: model.SeriesBehind, Value: 1},
		{Label: model.SeriesStashes, Value: 4},
		{Label: model.SeriesUnpushed, Value: 5},
		{Label: model.SeriesCommitRate, Value: 6},
	}, rec.points)
	assert.Empty(t, rec.failures)
}

func TestPulseRefresh_MarksTrackingUnknownWithoutUpstream(t *testing.T) {
	// given
	summary := dao.RepoSummary{Ahead: 2, Behind: 1, Dirty: 3, Unpushed: 5}
	rec := newPulseRecorder()
	pulse := model.NewPulse(fakeSummary{rows: []any{summary}}, "/repo")
	pulse.AddListener(rec)

	// when
	require.NoError(t, pulse.Refresh(t.Context()))

	// then
	assert.Equal(t, model.ValueNA, rec.pointOf(t, model.SeriesAhead).Value)
	assert.Equal(t, model.ValueNA, rec.pointOf(t, model.SeriesBehind).Value)
	assert.Equal(t, model.ValueNA, rec.pointOf(t, model.SeriesUnpushed).Value)
	assert.Equal(t, 3, rec.pointOf(t, model.SeriesDirty).Value)
}

func TestPulseRefresh_ReportsAReadFailure(t *testing.T) {
	// given
	failure := errors.New("boom")
	rec := newPulseRecorder()
	pulse := model.NewPulse(fakeSummary{err: failure}, "/repo")
	pulse.AddListener(rec)

	// when
	err := pulse.Refresh(t.Context())

	// then
	require.ErrorIs(t, err, failure)
	require.ErrorContains(t, err, "repo summary")
	assert.Empty(t, rec.points)
	assert.ErrorIs(t, rec.failures[0], failure)
}

func TestPulseRemoveListener_StopsDelivery(t *testing.T) {
	// given
	rec := newPulseRecorder()
	pulse := model.NewPulse(fakeSummary{rows: []any{dao.RepoSummary{HasUpstream: true}}}, "/repo")
	pulse.AddListener(rec)
	pulse.RemoveListener(rec)

	// when
	require.NoError(t, pulse.Refresh(t.Context()))

	// then
	assert.Empty(t, rec.points)
}

type fakeSummary struct {
	rows []any
	err  error
}

func (f fakeSummary) List(context.Context, string) ([]any, error) {
	return f.rows, f.err
}

type pulseRecorder struct {
	points   []model.HealthPoint
	failures []error
}

func newPulseRecorder() *pulseRecorder {
	return &pulseRecorder{}
}

func (r *pulseRecorder) PulseChanged(point model.HealthPoint) {
	r.points = append(r.points, point)
}

func (r *pulseRecorder) PulseFailed(err error) {
	r.failures = append(r.failures, err)
}

func (r *pulseRecorder) pointOf(t *testing.T, label string) model.HealthPoint {
	t.Helper()

	for _, point := range r.points {
		if point.Label == label {
			return point
		}
	}
	require.Failf(t, "missing series", "no health point labeled %q", label)

	return model.HealthPoint{}
}
