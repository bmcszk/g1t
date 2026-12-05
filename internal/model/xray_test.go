// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/model"
)

func TestBuildDAG_ChainsFirstParentsFromTheNewestCommit(t *testing.T) {
	// given
	rows := commitChain("ccc", "bbb", "aaa")

	// when
	root, err := model.BuildDAG(rows)

	// then
	require.NoError(t, err)
	assert.Equal(t, "ccc", root.SHA)
	require.Len(t, root.Children, 1)
	assert.Equal(t, "bbb", root.Children[0].SHA)
	require.Len(t, root.Children[0].Children, 1)
	assert.Equal(t, "aaa", root.Children[0].Children[0].SHA)
	assert.Empty(t, root.Children[0].Children[0].Children)
	assert.Empty(t, root.Children[0].Children[0].Parents)
}

func TestBuildDAG_HangsAMergeSecondParentBesideTheFirstParent(t *testing.T) {
	// given a merge of "side" into "main" on top of "base"
	rows := []dao.CommitRow{
		{SHA: "merged", Parents: []string{"main", "side"}, Subject: "merge side"},
		{SHA: "main", Parents: []string{"base"}, Subject: "main work"},
		{SHA: "side", Parents: []string{"base"}, Subject: "side work"},
		{SHA: "base", Subject: "root commit"},
	}

	// when
	root, err := model.BuildDAG(rows)

	// then
	require.NoError(t, err)
	assert.Equal(t, "merged", root.SHA)
	require.Len(t, root.Children, 2)
	assert.Equal(t, "main", root.Children[0].SHA)
	assert.Equal(t, "side", root.Children[1].SHA)
	require.Len(t, root.Children[0].Children, 1)
	assert.Equal(t, "base", root.Children[0].Children[0].SHA)
	assert.Empty(t, root.Children[1].Children, "the side branch stops where it meets the chain")
	assert.Equal(t, []string{"main", "side"}, root.Parents)
}

func TestBuildDAG_StopsTheSideBranchWhereItMeetsTheChain(t *testing.T) {
	// given a side branch with one commit of its own before it meets "base"
	rows := []dao.CommitRow{
		{SHA: "merged", Parents: []string{"main", "side"}},
		{SHA: "main", Parents: []string{"base"}},
		{SHA: "side", Parents: []string{"sidebase"}},
		{SHA: "sidebase", Parents: []string{"base"}},
		{SHA: "base"},
	}

	// when
	root, err := model.BuildDAG(rows)

	// then
	require.NoError(t, err)
	require.Len(t, root.Children, 2)
	side := root.Children[1]
	assert.Equal(t, "side", side.SHA)
	require.Len(t, side.Children, 1)
	assert.Equal(t, "sidebase", side.Children[0].SHA)
	assert.Empty(t, side.Children[0].Children, "base is already on the first-parent chain")
}

func TestBuildDAG_ReportsNoCommits(t *testing.T) {
	// when
	_, err := model.BuildDAG(nil)

	// then
	require.ErrorContains(t, err, "no commits")
}

func commitChain(shas ...string) []dao.CommitRow {
	rows := make([]dao.CommitRow, 0, len(shas))
	for i, sha := range shas {
		row := dao.CommitRow{SHA: sha, Subject: sha}
		if i+1 < len(shas) {
			row.Parents = []string{shas[i+1]}
		}
		rows = append(rows, row)
	}

	return rows
}
