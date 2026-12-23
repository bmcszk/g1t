// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render_test

import (
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/render"
)

const commitDate = "2026-01-02T03:04:05Z"

var (
	graphSHA    = "0123456789abcdef0123456789abcdef01234567"
	graphParent = "1111111111111111111111111111111111111111"
)

func TestCommit_DefaultHeaderNamesTheFiveCommitColumns(t *testing.T) {
	// when
	h := render.NewCommit(nil).Header("/repo")

	// then
	var names []string
	for _, col := range h {
		names = append(names, col.Name)
	}
	assert.Equal(t, []string{"GRAPH", "COMMIT", "SUBJECT", "AUTHOR", "DATE"}, names)
}

func TestCommit_RendersFullSHAAsTheRowIdentity(t *testing.T) {
	// given
	date, err := time.Parse(time.RFC3339, commitDate)
	require.NoError(t, err)
	page := []render.CommitRes{{
		SHA:     graphSHA,
		Parents: []string{graphParent},
		Refs:    []string{"HEAD -> main", "tag: v1.0.0"},
		Author:  "Ada Lovelace",
		Date:    date,
		Subject: "draw the graph",
	}}
	row := model1.NewRow(0)
	c := render.NewCommit(page)
	c.SetViewSetting(&config.ViewSetting{DateFormat: "absolute"})

	// when
	err = c.Render(page[0], "/repo", &row)

	// then
	require.NoError(t, err)
	assert.Equal(t, graphSHA, row.ID)
	assert.Equal(t, "●", row.Fields[0])
	assert.Equal(t, "0123456", row.Fields[1])
	assert.Contains(t, row.Fields[2], "draw the graph")
	assert.Contains(t, row.Fields[2], "main")
	assert.Contains(t, row.Fields[2], "tag: v1.0.0")
	assert.Equal(t, "Ada Lovelace", row.Fields[3])
	assert.Equal(t, "2026-01-02 03:04", row.Fields[4])
}

func TestCommit_PageGraphFollowsParentOrder(t *testing.T) {
	// given
	page := []render.CommitRes{
		{SHA: "a", Parents: []string{"b", "c"}},
		{SHA: "b", Parents: []string{"d"}},
		{SHA: "c", Parents: []string{"d"}},
		{SHA: "d"},
	}

	// when
	graph := make([]string, 0, len(page))
	c := render.NewCommit(page)
	for _, res := range page {
		row := model1.NewRow(0)
		require.NoError(t, c.Render(res, "/repo", &row))
		graph = append(graph, row.Fields[0])
	}

	// then
	assert.Equal(t, []string{"●─╮", "● │", "├─●", "●"}, graph)
}

func TestCommit_RejectsAnotherPayload(t *testing.T) {
	// given
	c := render.NewCommit(nil)
	row := model1.NewRow(0)

	// when
	err := c.Render(render.DirRes{}, "/repo", &row)

	// then
	assert.EqualError(t, err, "expected CommitRes, but got render.DirRes")
}

func TestCommit_ColorerHighlightsHeadBranchAndTagRows(t *testing.T) {
	// given
	page := []render.CommitRes{
		{SHA: "head", Refs: []string{"HEAD -> main"}},
		{SHA: "detached", Refs: []string{"HEAD"}},
		{SHA: "tagged", Refs: []string{"tag: v1.0.0"}},
		{SHA: "branch", Refs: []string{"origin/main"}},
		{SHA: "bare"},
	}
	c := render.NewCommit(page)
	co := c.ColorerFunc()
	h := c.Header("/repo")

	// when
	colors := make(map[string]tcell.Color, len(page))
	for _, res := range page {
		row := model1.NewRow(0)
		require.NoError(t, c.Render(res, "/repo", &row))
		colors[res.SHA] = co("/repo", h, &model1.RowEvent{Row: row})
	}

	// then
	assert.Equal(t, tcell.ColorYellow, colors["head"])
	assert.Equal(t, tcell.ColorYellow, colors["detached"])
	assert.Equal(t, tcell.ColorOrange, colors["tagged"])
	assert.Equal(t, tcell.ColorGreen, colors["branch"])
	assert.Equal(t, model1.StdColor, colors["bare"])
}

func TestCommit_AssignsEachLaneOfAFourLaneDAGItsOwnIndex(t *testing.T) {
	// given a fixture DAG that needs four lanes
	page := []render.CommitRes{
		{SHA: "a", Parents: []string{"b", "c"}},
		{SHA: "b", Parents: []string{"d", "e"}},
		{SHA: "c", Parents: []string{"f", "g"}},
		{SHA: "d"},
		{SHA: "f"},
		{SHA: "e"},
		{SHA: "g"},
	}

	// when
	c := render.NewCommit(page)

	// then
	lanes := map[int]string{}
	for _, res := range page {
		lanes[c.Lane(res.SHA)] = res.SHA
	}
	assert.Len(t, lanes, 4)
}

func TestCommit_KeepsEveryLaneIndexAcrossARefresh(t *testing.T) {
	// given the same page rendered twice, the way a refresh reloads it
	page := []render.CommitRes{
		{SHA: "a", Parents: []string{"b", "c"}},
		{SHA: "b", Parents: []string{"d", "e"}},
		{SHA: "c", Parents: []string{"f", "g"}},
		{SHA: "d"},
		{SHA: "f"},
		{SHA: "e"},
		{SHA: "g"},
	}
	first := render.NewCommit(page)

	// when
	second := render.NewCommit(page)

	// then
	for _, res := range page {
		assert.Equal(t, first.Lane(res.SHA), second.Lane(res.SHA), "commit %s moved lane", res.SHA)
	}
}

func TestCommit_CommitOutsideTheGraphSitsOnLaneZero(t *testing.T) {
	// when
	c := render.NewCommit(nil)

	// then
	assert.Equal(t, 0, c.Lane("unknown"))
}

func TestCommit_PaintsEachGraphGlyphFromTheLanePalette(t *testing.T) {
	// given a merge row and a two-entry palette
	page := []render.CommitRes{
		{SHA: "a", Parents: []string{"b", "c"}},
		{SHA: "b", Parents: []string{"d"}},
		{SHA: "c", Parents: []string{"d"}},
		{SHA: "d"},
	}
	c := render.NewCommit(page)
	c.SetLanePalette([]string{"#111111", "#222222"})
	row := model1.NewRow(0)

	// when
	require.NoError(t, c.Render(page[0], "/repo", &row))

	// then
	assert.Equal(t, "[#111111]●[#222222]─[#222222]╮", row.Fields[0])
}

func TestCommit_LeavesTheGraphPlainWithoutAPalette(t *testing.T) {
	// given
	page := []render.CommitRes{{SHA: "a", Parents: []string{"b", "c"}}}
	c := render.NewCommit(page)
	row := model1.NewRow(0)

	// when
	require.NoError(t, c.Render(page[0], "/repo", &row))

	// then
	assert.Equal(t, "●─╮", row.Fields[0])
}

func TestCommit_DefaultHeaderDropsTheStandaloneRefsColumn(t *testing.T) {
	// when
	h := render.NewCommit(nil).Header("/repo")

	// then
	var names []string
	for _, col := range h {
		names = append(names, col.Name)
	}
	assert.Equal(t, []string{"GRAPH", "COMMIT", "SUBJECT", "AUTHOR", "DATE"}, names)
}

func TestCommit_ViewSettingCanReAddTheRefsColumn(t *testing.T) {
	// given a view setting that asks for REFS among its columns
	page := []render.CommitRes{{
		SHA:     graphSHA,
		Parents: []string{graphParent},
		Refs:    []string{"HEAD -> main"},
		Author:  "Ada Lovelace",
		Date:    time.Now(),
		Subject: "draw the graph",
	}}
	c := render.NewCommit(page)
	c.SetViewSetting(&config.ViewSetting{Columns: []string{"REFS", "SUBJECT"}})

	// when
	h := c.Header("/repo")
	row := model1.NewRow(0)
	require.NoError(t, c.Render(page[0], "/repo", &row))

	// then REFS is back in the header and carries its value while the remaining default columns stay out of it
	assert.Equal(t, "REFS", h[0].Name)
	assert.Equal(t, "HEAD -> main", row.Fields[0])
}

func TestCommit_RendersRefLabelsInlineOrderedLocalRemoteTag(t *testing.T) {
	// given refs arriving in an arbitrary order and a skin lane palette
	page := []render.CommitRes{{
		SHA:     graphSHA,
		Parents: []string{graphParent},
		Refs:    []string{"tag: v1.0.0", "origin/main", "HEAD -> main"},
		Author:  "Ada Lovelace",
		Date:    time.Now(),
		Subject: "draw the graph",
	}}
	c := render.NewCommit(page)
	c.SetLanePalette([]string{"#111111", "#222222", "#333333"})
	row := model1.NewRow(0)

	// when
	require.NoError(t, c.Render(page[0], "/repo", &row))

	// then the subject is followed on the same cell by local, remote, then tag labels; HEAD is emphasized
	cell := row.Fields[2]
	idxSubject := strings.Index(cell, "draw the graph")
	idxLocal := strings.Index(cell, "[#111111::b]")
	idxRemote := strings.Index(cell, "origin/main")
	idxTag := strings.Index(cell, "tag: v1.0.0")
	require.NotEqual(t, -1, idxSubject)
	require.NotEqual(t, -1, idxLocal)
	require.NotEqual(t, -1, idxRemote)
	require.NotEqual(t, -1, idxTag)
	assert.Less(t, idxSubject, idxLocal)
	assert.Less(t, idxLocal, idxRemote)
	assert.Less(t, idxRemote, idxTag)
	assert.Contains(t, cell, "main")
	assert.Contains(t, cell, "[#222222]")
	assert.Contains(t, cell, "[#333333]")
}

func TestCommit_DefaultDateIsRelative(t *testing.T) {
	// given a commit three and a half hours old
	page := []render.CommitRes{{
		SHA:     graphSHA,
		Parents: []string{graphParent},
		Author:  "Ada Lovelace",
		Date:    time.Now().Add(-3*time.Hour - 30*time.Minute),
		Subject: "draw the graph",
	}}
	row := model1.NewRow(0)

	// when
	require.NoError(t, render.NewCommit(page).Render(page[0], "/repo", &row))

	// then the DATE column carries relative time
	assert.Equal(t, "3 hours ago", row.Fields[4])
}

func TestCommit_AbsoluteDateIsAvailableFromTheViewSetting(t *testing.T) {
	// given the absolute dateFormat view setting and a fixed date
	page := []render.CommitRes{{
		SHA:     graphSHA,
		Parents: []string{graphParent},
		Author:  "Ada Lovelace",
		Date:    time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		Subject: "draw the graph",
	}}
	c := render.NewCommit(page)
	c.SetViewSetting(&config.ViewSetting{DateFormat: "absolute"})
	row := model1.NewRow(0)

	// when
	require.NoError(t, c.Render(page[0], "/repo", &row))

	// then the DATE column carries the absolute timestamp
	assert.Equal(t, "2026-01-02 03:04", row.Fields[4])
}
