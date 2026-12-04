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

func TestStatus_HeaderNamesTheChangeColumns(t *testing.T) {
	// when
	h := render.Status{}.Header("/repo")

	// then
	var names []string
	for _, col := range h {
		names = append(names, col.Name)
	}
	assert.Equal(t, []string{"SECTION", "CODE", "PATH"}, names)
}

func TestStatus_RendersSectionAndPathAsSeparateFields(t *testing.T) {
	// given
	res := render.StatusRes{Path: "README.md", Section: "staged", Code: "M"}
	row := model1.NewRow(0)

	// when
	err := render.Status{}.Render(res, "/repo", &row)

	// then
	require.NoError(t, err)
	assert.Equal(t, "staged", row.Fields[0])
	assert.Equal(t, "M", row.Fields[1])
	assert.Equal(t, "README.md", row.Fields[2])
}

func TestStatus_IdsAPathThatSitsInTwoSectionsSeparately(t *testing.T) {
	// given
	staged := render.StatusRes{Path: "README.md", Section: "staged", Code: "M"}
	unstaged := render.StatusRes{Path: "README.md", Section: "unstaged", Code: "M"}

	// when
	stagedRow, unstagedRow := model1.NewRow(0), model1.NewRow(0)
	require.NoError(t, render.Status{}.Render(staged, "/repo", &stagedRow))
	require.NoError(t, render.Status{}.Render(unstaged, "/repo", &unstagedRow))

	// then
	assert.Equal(t, "staged:README.md", stagedRow.ID)
	assert.Equal(t, "unstaged:README.md", unstagedRow.ID)
}

func TestStatus_RejectsAnotherPayload(t *testing.T) {
	// given
	row := model1.NewRow(0)

	// when
	err := render.Status{}.Render("not a status row", "/repo", &row)

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "expected StatusRes")
}
