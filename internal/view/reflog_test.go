// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/ui"
)

func TestReflog_ListsTheEntriesNewestFirst(t *testing.T) {
	// given
	dir := buildReflogRepo(t)
	t.Chdir(dir)
	v := launchReflog(t)

	// when
	row := reflogCells(t, v, 1)

	// then
	assert.Equal(t, "HEAD@{0}", row[0])
	assert.Len(t, row[1], 7)
	assert.Equal(t, "commit: second", row[3])
}

func TestReflog_SpaceChecksTheEntryOut(t *testing.T) {
	// given
	dir := buildReflogRepo(t)
	base := commitSHA(t, dir, "HEAD~1")
	t.Chdir(dir)
	v := launchReflog(t)
	selectGitRow(t, v, 0, "HEAD@{1}")

	// when
	pressKey(t, v.Actions(), ui.KeySpace)

	// then
	assert.Equal(t, base, commitSHA(t, dir, "HEAD"))
}

func TestReflog_ResetDeclinedLeavesTheHead(t *testing.T) {
	// given
	dir := buildReflogRepo(t)
	base := commitSHA(t, dir, "HEAD~1")
	head := commitSHA(t, dir, "HEAD")
	t.Chdir(dir)
	v := launchReflog(t)
	answers := &fakeAnswers{ack: false}
	v.deps = answers.deps()
	selectGitRow(t, v, 0, "HEAD@{1}")

	// when
	pressKey(t, v.Actions(), ui.KeyShiftD)

	// then
	assert.Equal(t, head, commitSHA(t, dir, "HEAD"))
	assert.Equal(t, []string{base[:7]}, answers.phrases)
}

func TestReflog_ResetMovesTheHeadWhenAcked(t *testing.T) {
	// given
	dir := buildReflogRepo(t)
	base := commitSHA(t, dir, "HEAD~1")
	t.Chdir(dir)
	v := launchReflog(t)
	v.deps = (&fakeAnswers{ack: true}).deps()
	selectGitRow(t, v, 0, "HEAD@{1}")

	// when
	pressKey(t, v.Actions(), ui.KeyShiftD)

	// then
	assert.Equal(t, base, commitSHA(t, dir, "HEAD"))
}

// ----------------------------------------------------------------------------
// Helpers...

func launchReflog(t *testing.T) *Reflog {
	t.Helper()
	v, ok := NewReflog(reflogCmd).(*Reflog)
	require.True(t, ok)
	require.NoError(t, newViewApp(t).inject(v, true))

	return v
}

// buildReflogRepo lays out a worktree with two commits so HEAD@{1} is the base commit.
func buildReflogRepo(t *testing.T) string {
	t.Helper()
	dir := buildStatusRepo(t)
	writeFile(t, dir, "README.md", "second\n")
	runGit(t, dir, "add", "README.md")
	runGit(t, dir, "commit", "-q", "-m", "second")

	return dir
}

func reflogCells(t *testing.T, v *Reflog, row int) []string {
	t.Helper()
	cells := make([]string, 0, 4)
	for col := range 4 {
		cells = append(cells, strings.TrimSpace(v.GetTable().GetCell(row, col).Text))
	}

	return cells
}
