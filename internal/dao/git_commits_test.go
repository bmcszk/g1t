// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/resource"
)

func TestGitCommitsAccessor_ListsFullShasWithParentsAndRefs(t *testing.T) {
	// when
	rows := commitRows(t, listRows(t, "git/commits", worktree()))

	// then
	require.Len(t, rows, 3)
	assert.Len(t, rows[0].SHA, 40)
	assert.Equal(t, "add both", rows[0].Subject)
	assert.Equal(t, "G1t Test", rows[0].Author)
	assert.True(t, rows[0].Date.Equal(mustTime(t, fixtureDate)))
	assert.Len(t, rows[0].Parents, 1)
	assert.Contains(t, rows[0].Refs, "HEAD -> main")
	assert.Contains(t, rows[0].Refs, "tag: v2.0.0")
	assert.Empty(t, rows[2].Parents)
	assert.Equal(t, "root commit", rows[2].Subject)
	assertGolden(t, "commits", rows)
}

func TestGitCommitsAccessor_CapsRows(t *testing.T) {
	// given
	acc := dao.NewGitCommits(nil, 2)
	acc.Init(nil, resource.GVR("git/commits"))

	// when
	rows, err := acc.List(t.Context(), worktree())

	// then
	require.NoError(t, err)
	assert.Len(t, rows, 2)
}

func mustTime(t *testing.T, value string) time.Time {
	t.Helper()

	parsed, err := time.Parse(time.RFC3339, value)
	require.NoError(t, err)

	return parsed
}

func commitRows(t *testing.T, rows []any) []dao.CommitRow {
	t.Helper()

	commits := make([]dao.CommitRow, 0, len(rows))
	for _, row := range rows {
		commit, ok := row.(dao.CommitRow)
		require.Truef(t, ok, "expected dao.CommitRow, but got %T", row)
		commits = append(commits, commit)
	}

	return commits
}
