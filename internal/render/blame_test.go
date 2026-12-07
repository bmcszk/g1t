// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/render"
)

func TestBlame_HeaderNamesTheColumns(t *testing.T) {
	// when
	h := render.Blame{}.Header("/repo")

	// then
	var names []string
	for _, col := range h {
		names = append(names, col.Name)
	}
	assert.Equal(t, []string{"LINE", "COMMIT", "AUTHOR", "DATE", "TEXT"}, names)
}

func TestBlame_RendersTheAnnotatedLine(t *testing.T) {
	// given
	res := render.BlameRes{
		LineNo: 3,
		SHA:    "413e3cbf1cd6cca699d2957c36c1fa6fb9215349",
		Author: "G1t Test",
		Date:   time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		Text:   "line03",
	}

	// when
	row := model1.NewRow(0)
	require.NoError(t, render.Blame{}.Render(res, "/repo", &row))

	// then
	assert.Equal(t, "3", row.ID)
	assert.Equal(t, "3", row.Fields[0])
	assert.Equal(t, "413e3cb", row.Fields[1])
	assert.Equal(t, "G1t Test", row.Fields[2])
	assert.Equal(t, "2026-01-02 03:04", row.Fields[3])
	assert.Equal(t, "line03", row.Fields[4])
}

func TestBlame_RejectsAnotherPayload(t *testing.T) {
	// given
	row := model1.NewRow(0)

	// when
	err := render.Blame{}.Render("not a blame row", "/repo", &row)

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "expected BlameRes")
}
