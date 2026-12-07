// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package model

import (
	"context"
	"fmt"

	"github.com/bmcszk/g1t/internal/dao"
)

// ValueNA marks a series git cannot answer for the repo, such as ahead/behind without an upstream.
const ValueNA = -1

// Repo-health series labels; the pulse view charts one per label and drills into the reading's source view.
const (
	SeriesDirty      = "dirty"
	SeriesAhead      = "ahead"
	SeriesBehind     = "behind"
	SeriesStashes    = "stashes"
	SeriesUnpushed   = "unpushed"
	SeriesCommitRate = "commits/7d"
)

// HealthPoint is one repo-health reading: the series label and the value it carries.
type HealthPoint struct {
	Label string
	Value int
}

// PulseListener receives repo-health readings.
type PulseListener interface {
	// PulseChanged notifies one series reading.
	PulseChanged(HealthPoint)

	// PulseFailed notifies the repo-health read failed.
	PulseFailed(error)
}

// SummarySource reads the worktree summary row.
type SummarySource interface {
	List(ctx context.Context, ns string) ([]any, error)
}

// Pulse turns one repo summary into health points on every repo change; the worktree watcher ticks Refresh.
type Pulse struct {
	source    SummarySource
	ns        string
	listeners []PulseListener
}

// NewPulse returns a pulse over the repo at ns.
func NewPulse(source SummarySource, ns string) *Pulse {
	return &Pulse{source: source, ns: ns}
}

// AddListener adds a listener.
func (p *Pulse) AddListener(l PulseListener) {
	p.listeners = append(p.listeners, l)
}

// RemoveListener drops a listener.
func (p *Pulse) RemoveListener(victim PulseListener) {
	for i, listener := range p.listeners {
		if listener == victim {
			p.listeners = append(p.listeners[:i], p.listeners[i+1:]...)
			return
		}
	}
}

// Refresh re-reads the summary and pushes one point per series; it is the dao.Refresher the repo watcher ticks.
func (p *Pulse) Refresh(ctx context.Context) error {
	points, err := p.read(ctx)
	if err != nil {
		p.failed(err)
		return err
	}
	for _, point := range points {
		p.changed(point)
	}

	return nil
}

func (p *Pulse) read(ctx context.Context) ([]HealthPoint, error) {
	rows, err := p.source.List(ctx, p.ns)
	if err != nil {
		return nil, fmt.Errorf("repo summary: %w", err)
	}
	if len(rows) != 1 {
		return nil, fmt.Errorf("repo summary: want one row, got %d", len(rows))
	}
	summary, ok := rows[0].(dao.RepoSummary)
	if !ok {
		return nil, fmt.Errorf("repo summary: want dao.RepoSummary, got %T", rows[0])
	}

	return healthPoints(summary), nil
}

// healthPoints reads one value per series; the tracking series are unknown without an upstream to compare against.
func healthPoints(summary dao.RepoSummary) []HealthPoint {
	return []HealthPoint{
		{Label: SeriesDirty, Value: summary.Dirty},
		{Label: SeriesAhead, Value: tracked(summary.HasUpstream, summary.Ahead)},
		{Label: SeriesBehind, Value: tracked(summary.HasUpstream, summary.Behind)},
		{Label: SeriesStashes, Value: summary.Stashes},
		{Label: SeriesUnpushed, Value: tracked(summary.HasUpstream, summary.Unpushed)},
		{Label: SeriesCommitRate, Value: summary.Commits7d},
	}
}

func tracked(known bool, value int) int {
	if !known {
		return ValueNA
	}

	return value
}

func (p *Pulse) changed(point HealthPoint) {
	for _, listener := range p.listeners {
		listener.PulseChanged(point)
	}
}

func (p *Pulse) failed(err error) {
	for _, listener := range p.listeners {
		listener.PulseFailed(err)
	}
}
