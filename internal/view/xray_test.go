// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"testing"

	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/ui"
)

// mergeFixture is a two-commit first-parent chain whose top commit merges a side branch: the shape the DAG walks.
func mergeFixture() []dao.CommitRow {
	return []dao.CommitRow{
		{SHA: "merged1234", Parents: []string{"main5678", "side9012"}, Subject: "merge side"},
		{SHA: "main5678", Parents: []string{"base3456"}, Subject: "main work"},
		{SHA: "side9012", Parents: []string{"base3456"}, Subject: "side work"},
		{SHA: "base3456", Subject: "root commit"},
	}
}

func TestXrayInit_DrillsIntoTheSelectedCommit(t *testing.T) {
	// given
	v := newTestXray(t, mergeFixture())
	var drilled []string
	v.enterFn = func(_ *App, _ ui.Tabular, _ resource.GVR, path string) {
		drilled = append(drilled, path)
	}
	v.SetCurrentNode(v.GetRoot().GetChildren()[1])

	// when
	v.enter()

	// then
	assert.Equal(t, []string{"side9012"}, drilled)
}

func TestXrayTree_ExpandsAMergeToItsSecondParent(t *testing.T) {
	// given
	dag, err := model.BuildDAG(mergeFixture())
	require.NoError(t, err)

	// when
	root := xrayTree(&dag)

	// then
	assert.Equal(t, "merged1 merge side (merge)", labelOf(root))
	require.Len(t, root.GetChildren(), 2)
	assert.Equal(t, "main567 main work", labelOf(root.GetChildren()[0]))
	assert.Equal(t, "side901 side work", labelOf(root.GetChildren()[1]))
	assert.Equal(t, "base345 root commit", labelOf(root.GetChildren()[0].GetChildren()[0]))
	assert.Empty(t, root.GetChildren()[1].GetChildren(), "the side branch stops where it meets the chain")
}

func TestXrayInit_DoesNotExpandTheSideBranchOnItsOwn(t *testing.T) {
	// given
	v := newTestXray(t, mergeFixture())

	// when
	side := v.GetRoot().GetChildren()[1]

	// then
	assert.False(t, side.IsExpanded())
	assert.True(t, v.GetRoot().GetChildren()[0].IsExpanded(), "the first-parent chain stays open")
}

func TestXrayHistoryTree_ListsTheCommitsTouchingAPath(t *testing.T) {
	// given
	rows := []dao.CommitRow{
		{SHA: "aaaa1111", Subject: "change a"},
		{SHA: "bbbb2222", Parents: []string{"cccc3333", "dddd4444"}, Subject: "merge a branch"},
	}

	// when
	root := xrayHistoryTree("a.txt", rows)

	// then
	assert.Equal(t, "a.txt", labelOf(root))
	require.Len(t, root.GetChildren(), 2)
	assert.Equal(t, "aaaa111 change a", labelOf(root.GetChildren()[0]))
	assert.Equal(t, "bbbb222 merge a branch (merge)", labelOf(root.GetChildren()[1]))
	assert.Equal(t, "aaaa1111", root.GetChildren()[0].GetReference())
}

func newTestXray(t *testing.T, rows []dao.CommitRow) *Xray {
	t.Helper()

	v, ok := NewXray("git/commits").(*Xray)
	require.True(t, ok)
	v.enterFn = nil
	require.NoError(t, v.Init(makeContext(t)))
	dag, err := model.BuildDAG(rows)
	require.NoError(t, err)
	v.SetRoot(xrayTree(&dag))
	v.SetCurrentNode(v.GetRoot())

	return v
}

func labelOf(node *tview.TreeNode) string {
	return node.GetText()
}
