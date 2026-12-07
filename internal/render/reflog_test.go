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

func TestReflog_HeaderNamesTheColumns(t *testing.T) {
	// when
	h := render.Reflog{}.Header("/repo")

	// then
	var names []string
	for _, col := range h {
		names = append(names, col.Name)
	}
	assert.Equal(t, []string{"REF", "COMMIT", "DATE", "SUBJECT"}, names)
}

func TestReflog_RendersTheEntry(t *testing.T) {
	// given
	res := render.ReflogRes{
		Ref:     "HEAD@{2}",
		OID:     "413e3cbf1cd6cca699d2957c36c1fa6fb9215349",
		Date:    time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
		Subject: "commit: dev work",
	}

	// when
	row := model1.NewRow(0)
	require.NoError(t, render.Reflog{}.Render(res, "/repo", &row))

	// then
	assert.Equal(t, "HEAD@{2}", row.ID)
	assert.Equal(t, "HEAD@{2}", row.Fields[0])
	assert.Equal(t, "413e3cb", row.Fields[1])
	assert.Equal(t, "2026-01-02 03:04", row.Fields[2])
	assert.Equal(t, "commit: dev work", row.Fields[3])
}

func TestReflog_RejectsAnotherPayload(t *testing.T) {
	// given
	row := model1.NewRow(0)

	// when
	err := render.Reflog{}.Render(42, "/repo", &row)

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "expected ReflogRes")
}
