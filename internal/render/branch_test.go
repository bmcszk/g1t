// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/render"
)

func TestBranch_HeaderNamesTheRefColumns(t *testing.T) {
	// when
	h := render.Branch{}.Header("/repo")

	// then
	var names []string
	for _, col := range h {
		names = append(names, col.Name)
	}
	assert.Equal(t, []string{"SECTION", "NAME", "UPSTREAM", "AHEAD", "BEHIND", "SUBJECT"}, names)
}

func TestBranch_MarksTheCheckedOutBranch(t *testing.T) {
	// given
	head := render.BranchRes{Section: "local", Name: "main", Head: true, Upstream: "origin/main"}
	other := render.BranchRes{Section: "local", Name: "dev"}

	// when
	headRow, otherRow := model1.NewRow(0), model1.NewRow(0)
	require.NoError(t, render.Branch{}.Render(head, "/repo", &headRow))
	require.NoError(t, render.Branch{}.Render(other, "/repo", &otherRow))

	// then
	assert.Equal(t, "* main", headRow.Fields[1])
	assert.Equal(t, "dev", otherRow.Fields[1])
}

func TestBranch_RendersTheTrackingState(t *testing.T) {
	// given
	res := render.BranchRes{Section: "local", Name: "dev", Upstream: "origin/release", Ahead: 1, Behind: 2, Subject: "wip"}

	// when
	row := model1.NewRow(0)
	require.NoError(t, render.Branch{}.Render(res, "/repo", &row))

	// then
	assert.Equal(t, "local", row.Fields[0])
	assert.Equal(t, "dev", row.Fields[1])
	assert.Equal(t, "origin/release", row.Fields[2])
	assert.Equal(t, "1", row.Fields[3])
	assert.Equal(t, "2", row.Fields[4])
	assert.Equal(t, "wip", row.Fields[5])
	assert.Equal(t, "dev", row.ID)
}

func TestBranch_RendersARemoteRowWithoutTracking(t *testing.T) {
	// given
	res := render.BranchRes{Section: "remote", Name: "origin/main", Subject: "base"}

	// when
	row := model1.NewRow(0)
	require.NoError(t, render.Branch{}.Render(res, "/repo", &row))

	// then
	assert.Equal(t, "remote", row.Fields[0])
	assert.Equal(t, "origin/main", row.ID)
	assert.Empty(t, row.Fields[2])
}

func TestBranch_RejectsAnotherPayload(t *testing.T) {
	// given
	row := model1.NewRow(0)

	// when
	err := render.Branch{}.Render("not a branch row", "/repo", &row)

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "expected BranchRes")
}
