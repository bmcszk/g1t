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

func TestTag_HeaderNamesTheColumns(t *testing.T) {
	// when
	h := render.Tag{}.Header("/repo")

	// then
	var names []string
	for _, col := range h {
		names = append(names, col.Name)
	}
	assert.Equal(t, []string{"NAME", "TYPE", "SUBJECT"}, names)
}

func TestTag_ReportsTheAnnotatedKind(t *testing.T) {
	// given
	annotated := render.TagRes{Name: "v1.0.0", Subject: "release one", Annotated: true}
	lightweight := render.TagRes{Name: "wip"}

	// when
	annotatedRow, lightweightRow := model1.NewRow(0), model1.NewRow(0)
	require.NoError(t, render.Tag{}.Render(annotated, "/repo", &annotatedRow))
	require.NoError(t, render.Tag{}.Render(lightweight, "/repo", &lightweightRow))

	// then
	assert.Equal(t, "annotated", annotatedRow.Fields[1])
	assert.Equal(t, "release one", annotatedRow.Fields[2])
	assert.Equal(t, "lightweight", lightweightRow.Fields[1])
}

func TestTag_IdsTheTagByName(t *testing.T) {
	// given
	res := render.TagRes{Name: "v1.0.0"}

	// when
	row := model1.NewRow(0)
	require.NoError(t, render.Tag{}.Render(res, "/repo", &row))

	// then
	assert.Equal(t, "v1.0.0", row.ID)
	assert.Equal(t, "v1.0.0", row.Fields[0])
}

func TestTag_RejectsAnotherPayload(t *testing.T) {
	// given
	row := model1.NewRow(0)

	// when
	err := render.Tag{}.Render("not a tag row", "/repo", &row)

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "expected TagRes")
}
