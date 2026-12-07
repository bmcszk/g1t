// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render_test

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/render"
)

func TestWorktree_HeaderNamesTheFourColumns(t *testing.T) {
	// when
	h := render.NewWorktree("/repo/work").Header("/repo/work")

	// then
	var names []string
	for _, col := range h {
		names = append(names, col.Name)
	}
	assert.Equal(t, []string{"PATH", "HEAD", "BRANCH", "BARE"}, names)
}

func TestWorktree_RendersThePathAsTheRowIdentity(t *testing.T) {
	// given a linked worktree standing on its own branch
	res := render.WorktreeRes{
		Path:   "/repo/linked",
		Head:   "1111111111111111111111111111111111111111",
		Branch: "topic",
	}

	// when
	row := model1.NewRow(0)
	require.NoError(t, render.NewWorktree("/repo/work").Render(res, "/repo/work", &row))

	// then
	assert.Equal(t, "/repo/linked", row.ID)
	assert.Equal(t, "/repo/linked", row.Fields[0])
	assert.Equal(t, "1111111", row.Fields[1], "the head column reads the short object name")
	assert.Equal(t, "topic", row.Fields[2])
	assert.Empty(t, row.Fields[3])
}

func TestWorktree_NamesADetachedWorktree(t *testing.T) {
	// given a worktree git reports as detached, with no branch to name
	res := render.WorktreeRes{Path: "/repo/detached", Head: "2222222222222222222222222222222222222222", Detached: true}

	// when
	row := model1.NewRow(0)
	require.NoError(t, render.NewWorktree("/repo/work").Render(res, "/repo/work", &row))

	// then
	assert.Equal(t, "detached", row.Fields[2])
}

func TestWorktree_MarksABareWorktree(t *testing.T) {
	// given a bare repository, which lists no head and no branch
	res := render.WorktreeRes{Path: "/repo/bare.git", Bare: true}

	// when
	row := model1.NewRow(0)
	require.NoError(t, render.NewWorktree("/repo/bare.git").Render(res, "/repo/bare.git", &row))

	// then
	assert.Empty(t, row.Fields[1])
	assert.Empty(t, row.Fields[2])
	assert.Equal(t, "yes", row.Fields[3])
}

func TestWorktree_ColorerMarksTheWorktreeTheSessionStandsIn(t *testing.T) {
	// given the repository's worktrees and the one the session reads from
	current := render.WorktreeRes{Path: "/repo/work", Head: "1111111111111111111111111111111111111111", Branch: "main"}
	linked := render.WorktreeRes{Path: "/repo/linked", Head: "1111111111111111111111111111111111111111", Branch: "topic"}
	co := render.NewWorktree("/repo/work").ColorerFunc()
	h := render.NewWorktree("/repo/work").Header("/repo/work")

	// when
	colors := make(map[string]tcell.Color, 2)
	for _, res := range []render.WorktreeRes{current, linked} {
		row := model1.NewRow(0)
		require.NoError(t, render.NewWorktree("/repo/work").Render(res, "/repo/work", &row))
		colors[res.Path] = co("/repo/work", h, &model1.RowEvent{Row: row})
	}

	// then
	assert.Equal(t, tcell.ColorYellow, colors["/repo/work"])
	assert.Equal(t, model1.StdColor, colors["/repo/linked"])
}

func TestWorktree_ColorerPaintsNothingForAnEmptyRow(t *testing.T) {
	// given
	co := render.NewWorktree("/repo/work").ColorerFunc()

	// when
	color := co("/repo/work", render.NewWorktree("/repo/work").Header("/repo/work"), nil)

	// then
	assert.Equal(t, model1.StdColor, color)
}
