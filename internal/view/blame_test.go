// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBlame_ListsTheAnnotatedLines(t *testing.T) {
	// given
	dir := buildReflogRepo(t)
	sha := commitSHA(t, dir, "HEAD")
	t.Chdir(dir)

	// when
	v := launchBlameAt(t, sha+":README.md")

	// then
	row := blameCells(t, v)
	assert.Equal(t, "1", row[0])
	assert.Equal(t, sha[:7], row[1])
	assert.Equal(t, "G1t Test", row[2])
	assert.Equal(t, "second", row[4])
}

func TestBlame_IdsEachRowByItsLineNumber(t *testing.T) {
	// given
	dir := buildReflogRepo(t)
	sha := commitSHA(t, dir, "HEAD")
	t.Chdir(dir)

	// when
	v := launchBlameAt(t, sha+":README.md")

	// then
	assert.Equal(t, "1", v.GetTable().GetSelectedItem())
}

func TestBlame_EnterOpensTheCommitOfTheSelectedLine(t *testing.T) {
	// given
	dir := buildReflogRepo(t)
	sha := commitSHA(t, dir, "HEAD")
	t.Chdir(dir)
	a := newViewApp(t)
	v := launchBlameIn(t, a, sha+":README.md")
	v.GetTable().Select(1, 0)

	// when
	pressKey(t, v.Actions(), tcell.KeyEnter)

	// then
	diff, ok := a.Content.Current().(*Diff)
	require.True(t, ok)
	assert.Equal(t, sha, diff.rev)
}

func TestBlame_BareOpenPromptsForAPath(t *testing.T) {
	// given
	dir := buildReflogRepo(t)
	t.Chdir(dir)
	a := newViewApp(t)
	v, ok := NewBlame(blameCmd).(*Blame)
	require.True(t, ok)
	v.prompt = func(title, label string) (string, bool) {
		assert.Equal(t, "Blame file", title)
		assert.Equal(t, "path", label)

		return "README.md", true
	}

	// when
	require.NoError(t, a.inject(v, true))

	// then
	assert.Equal(t, "README.md", v.file)
	assert.Equal(t, "second", blameCells(t, v)[4])
}

func TestBlame_BareOpenWithADeclinedPromptStaysEmpty(t *testing.T) {
	// given
	dir := buildReflogRepo(t)
	t.Chdir(dir)
	a := newViewApp(t)
	v, ok := NewBlame(blameCmd).(*Blame)
	require.True(t, ok)
	v.prompt = func(string, string) (string, bool) { return "", false }

	// when
	require.NoError(t, a.inject(v, true))

	// then
	assert.Empty(t, v.file)
	assert.LessOrEqual(t, v.GetTable().GetRowCount(), 1)
}

// ----------------------------------------------------------------------------
// Helpers...

func launchBlameAt(t *testing.T, instance string) *Blame {
	t.Helper()

	return launchBlameIn(t, newViewApp(t), instance)
}

func launchBlameIn(t *testing.T, a *App, instance string) *Blame {
	t.Helper()
	v, ok := NewBlame(blameCmd).(*Blame)
	require.True(t, ok)
	v.SetInstance(instance)
	require.NoError(t, a.inject(v, true))

	return v
}

func blameCells(t *testing.T, v *Blame) []string {
	t.Helper()
	cells := make([]string, 0, 5)
	for col := range 5 {
		cells = append(cells, strings.TrimSpace(v.GetTable().GetCell(1, col).Text))
	}

	return cells
}
