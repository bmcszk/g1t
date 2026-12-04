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

func TestBlob_HeaderNamesTheColumns(t *testing.T) {
	// when
	h := render.Blob{}.Header("/repo")

	// then
	var names []string
	for _, col := range h {
		names = append(names, col.Name)
	}
	assert.Equal(t, []string{"LINE", "TEXT"}, names)
}

func TestBlob_RendersNumberedLines(t *testing.T) {
	// given
	res := render.BlobRes{LineNo: 12, Text: "func main() {}"}

	// when
	row := model1.NewRow(0)
	require.NoError(t, render.Blob{}.Render(res, "/repo", &row))

	// then
	assert.Equal(t, "12", row.ID)
	assert.Equal(t, "12", row.Fields[0])
	assert.Equal(t, "func main() {}", row.Fields[1])
}

func TestBlob_RendersABinaryRowWithoutALineNumber(t *testing.T) {
	// given
	res := render.BlobRes{Text: "binary file"}

	// when
	row := model1.NewRow(0)
	require.NoError(t, render.Blob{}.Render(res, "/repo", &row))

	// then
	assert.Equal(t, "binary", row.ID)
	assert.Empty(t, row.Fields[0])
	assert.Equal(t, "binary file", row.Fields[1])
}

func TestBlob_RejectsAnotherPayload(t *testing.T) {
	// given
	row := model1.NewRow(0)

	// when
	err := render.Blob{}.Render("not a blob row", "/repo", &row)

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "expected BlobRes")
}
