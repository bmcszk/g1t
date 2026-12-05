// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitpipe_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/git"
	"github.com/bmcszk/g1t/internal/gitpipe"
)

func TestShowCommit_ParsesHeaderRows(t *testing.T) {
	// given
	f := newFixture(t)

	// when
	show, err := gitpipe.ShowCommit(context.Background(), f.repo, f.second)

	// then
	require.NoError(t, err)
	want := []gitpipe.ShowHeader{
		{Key: "commit", Value: f.second},
		{Key: "Author", Value: "G1t Test <test@example.com>"},
		{Key: "AuthorDate", Value: "2026-01-02T03:04:05Z"},
		{Key: "Commit", Value: "G1t Test <test@example.com>"},
		{Key: "CommitDate", Value: "2026-01-02T03:04:05Z"},
	}
	assert.Equal(t, want, show.Header)
}

func TestShowCommit_ParsesMessageLines(t *testing.T) {
	// given
	f := newFixture(t)

	// when
	show, err := gitpipe.ShowCommit(context.Background(), f.repo, f.second)

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"second commit", "", "body one", "body two"}, show.Message)
}

func TestShowCommit_ParsesDiffStatRows(t *testing.T) {
	// given
	f := newFixture(t)

	// when
	show, err := gitpipe.ShowCommit(context.Background(), f.repo, f.second)

	// then
	require.NoError(t, err)
	want := []gitpipe.DiffStatRow{
		{Path: "a.txt", Changes: 4, Insertions: 2, Deletions: 2},
		{Path: "b.txt", Changes: 2, Insertions: 1, Deletions: 1},
		{Path: "d.txt", Changes: 2, Insertions: 1, Deletions: 1},
	}
	assert.Equal(t, want, show.Stat)
}

func TestShowCommit_ParsesDiffStatSummary(t *testing.T) {
	// given
	f := newFixture(t)

	// when
	show, err := gitpipe.ShowCommit(context.Background(), f.repo, f.second)

	// then
	require.NoError(t, err)
	assert.Equal(t, gitpipe.StatSummary{Files: 3, Insertions: 4, Deletions: 4}, show.Summary)
}

func TestShowCommit_ParsesBinaryStatRow(t *testing.T) {
	// given
	f := newFixture(t)

	// when
	show, err := gitpipe.ShowCommit(context.Background(), f.repo, f.base)

	// then
	require.NoError(t, err)
	assert.Contains(t, show.Stat, gitpipe.DiffStatRow{Path: "raw.bin", Binary: true})
}

func TestShowCommit_ParsesMergeParents(t *testing.T) {
	// given
	f := newFixture(t)
	parents := strings.Fields(f.output("rev-parse", f.merge+"^1", f.merge+"^2"))

	// when
	show, err := gitpipe.ShowCommit(context.Background(), f.repo, f.merge)

	// then
	require.NoError(t, err)
	assert.Equal(t, gitpipe.ShowHeader{Key: "Merge", Value: parents[0] + " " + parents[1]}, show.Header[len(show.Header)-1])
}

func TestShowCommit_ParsesCommitWithoutChanges(t *testing.T) {
	// given
	f := newFixture(t)

	// when
	show, err := gitpipe.ShowCommit(context.Background(), f.repo, f.empty)

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"empty commit"}, show.Message)
	assert.Empty(t, show.Stat)
	assert.Equal(t, gitpipe.StatSummary{}, show.Summary)
}

func TestShowCommit_ReportsGitFailure(t *testing.T) {
	// given
	f := newFixture(t)

	// when
	_, err := gitpipe.ShowCommit(context.Background(), f.repo, "no-such-rev")

	// then
	require.Error(t, err)
	var exitErr *git.ExitError
	require.ErrorAs(t, err, &exitErr)
	assert.Contains(t, err.Error(), "no-such-rev")
}
