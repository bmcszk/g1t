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

func TestStash_HeaderNamesTheColumns(t *testing.T) {
	// when
	h := render.Stash{}.Header("/repo")

	// then
	var names []string
	for _, col := range h {
		names = append(names, col.Name)
	}
	assert.Equal(t, []string{"REF", "AGE", "MESSAGE"}, names)
}

func TestStash_IdsTheEntryByItsRef(t *testing.T) {
	// given
	res := render.StashRes{Ref: "stash@{0}", Date: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), Message: "On main: wip"}

	// when
	row := model1.NewRow(0)
	require.NoError(t, render.Stash{}.Render(res, "/repo", &row))

	// then
	assert.Equal(t, "stash@{0}", row.ID)
	assert.Equal(t, "stash@{0}", row.Fields[0])
	assert.Equal(t, "2026-01-02 03:04", row.Fields[1])
	assert.Equal(t, "On main: wip", row.Fields[2])
}

func TestStash_RejectsAnotherPayload(t *testing.T) {
	// given
	row := model1.NewRow(0)

	// when
	err := render.Stash{}.Render("not a stash row", "/repo", &row)

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "expected StashRes")
}
