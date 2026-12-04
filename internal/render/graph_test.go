// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bmcszk/g1t/internal/render"
)

func TestGraph_LinearHistoryDrawsOneLane(t *testing.T) {
	// given
	nodes := []render.CommitNode{
		{SHA: "x", Parents: []string{"y"}},
		{SHA: "y", Parents: []string{"z"}},
		{SHA: "z"},
	}

	// when
	g := render.NewGraph(nodes)

	// then
	assert.Equal(t, "*", g.Cell("x").Glyphs)
	assert.Equal(t, "*", g.Cell("y").Glyphs)
	assert.Equal(t, "*", g.Cell("z").Glyphs)
	assert.Equal(t, 0, g.Cell("x").Lane)
}

func TestGraph_MergeKeepsTheSecondParentOnItsOwnLane(t *testing.T) {
	// given
	nodes := []render.CommitNode{
		{SHA: "a", Parents: []string{"b", "c"}},
		{SHA: "b", Parents: []string{"d"}},
		{SHA: "c", Parents: []string{"d"}},
		{SHA: "d"},
	}

	// when
	g := render.NewGraph(nodes)

	// then
	assert.Equal(t, "*|", g.Cell("a").Glyphs)
	assert.Equal(t, "*|", g.Cell("b").Glyphs)
	assert.Equal(t, "|*", g.Cell("c").Glyphs)
	assert.Equal(t, "*", g.Cell("d").Glyphs)
	assert.Equal(t, 1, g.Cell("c").Lane)
	assert.Equal(t, 0, g.Cell("d").Lane)
}

func TestGraph_UnreachableTipGetsItsOwnLane(t *testing.T) {
	// given
	nodes := []render.CommitNode{
		{SHA: "a", Parents: []string{"b"}},
		{SHA: "orphan"},
		{SHA: "b"},
	}

	// when
	g := render.NewGraph(nodes)

	// then
	assert.Equal(t, 0, g.Cell("a").Lane)
	assert.Equal(t, 1, g.Cell("orphan").Lane)
	assert.Equal(t, "|*", g.Cell("orphan").Glyphs)
	assert.Equal(t, 0, g.Cell("b").Lane)
	assert.Equal(t, "*", g.Cell("b").Glyphs)
}

func TestGraph_TruncatedHistoryLeavesTheLaneOpen(t *testing.T) {
	// given
	nodes := []render.CommitNode{
		{SHA: "b", Parents: []string{"a"}},
		{SHA: "a", Parents: []string{"missing"}},
	}

	// when
	g := render.NewGraph(nodes)

	// then
	assert.Equal(t, "*", g.Cell("a").Glyphs)
	assert.Equal(t, "*", g.Cell("b").Glyphs)
}
