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

func TestRemote_HeaderNamesTheColumns(t *testing.T) {
	// when
	h := render.Remote{}.Header("/repo")

	// then
	var names []string
	for _, col := range h {
		names = append(names, col.Name)
	}
	assert.Equal(t, []string{"NAME", "FETCH", "PUSH", "BRANCHES"}, names)
}

func TestRemote_RendersTheURLsAndBranches(t *testing.T) {
	// given
	res := render.RemoteRes{
		Name:     "origin",
		FetchURL: "https://example.com/repo.git",
		PushURL:  "git@example.com:repo.git",
		Branches: []string{"main", "dev"},
	}

	// when
	row := model1.NewRow(0)
	require.NoError(t, render.Remote{}.Render(res, "/repo", &row))

	// then
	assert.Equal(t, "origin", row.ID)
	assert.Equal(t, "origin", row.Fields[0])
	assert.Equal(t, "https://example.com/repo.git", row.Fields[1])
	assert.Equal(t, "git@example.com:repo.git", row.Fields[2])
	assert.Equal(t, "main, dev", row.Fields[3])
}

func TestRemote_RejectsAnotherPayload(t *testing.T) {
	// given
	row := model1.NewRow(0)

	// when
	err := render.Remote{}.Render("not a remote row", "/repo", &row)

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "expected RemoteRes")
}
