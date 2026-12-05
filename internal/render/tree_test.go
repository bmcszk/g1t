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

func TestTree_HeaderNamesTheColumns(t *testing.T) {
	// when
	h := render.Tree{}.Header("/repo")

	// then
	var names []string
	for _, col := range h {
		names = append(names, col.Name)
	}
	assert.Equal(t, []string{"NAME", "TYPE", "SIZE"}, names)
}

func TestTree_MarksADirectoryWithATrailingSlash(t *testing.T) {
	// given
	dir := render.TreeRes{Name: "src", Path: "src", Kind: "tree"}
	file := render.TreeRes{Name: "README.md", Path: "README.md", Kind: "blob", Size: 14}

	// when
	dirRow, fileRow := model1.NewRow(0), model1.NewRow(0)
	require.NoError(t, render.Tree{}.Render(dir, "/repo", &dirRow))
	require.NoError(t, render.Tree{}.Render(file, "/repo", &fileRow))

	// then
	assert.Equal(t, "src/", dirRow.Fields[0])
	assert.Equal(t, "tree", dirRow.Fields[1])
	assert.Empty(t, dirRow.Fields[2])
	assert.Equal(t, "README.md", fileRow.Fields[0])
	assert.Equal(t, "blob", fileRow.Fields[1])
	assert.Equal(t, "14", fileRow.Fields[2])
}

func TestTree_IdsTheEntryByItsFullPath(t *testing.T) {
	// given
	res := render.TreeRes{Name: "main.go", Path: "src/main.go", Kind: "blob", Size: 12}

	// when
	row := model1.NewRow(0)
	require.NoError(t, render.Tree{}.Render(res, "/repo", &row))

	// then
	assert.Equal(t, "src/main.go", row.ID)
}

func TestTree_RejectsAnotherPayload(t *testing.T) {
	// given
	row := model1.NewRow(0)

	// when
	err := render.Tree{}.Render("not a tree row", "/repo", &row)

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "expected TreeRes")
}
