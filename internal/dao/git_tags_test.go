// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/dao"
)

func TestGitTagsAccessor_FlagsAnnotatedTags(t *testing.T) {
	// when
	rows := tagRows(t, listRows(t, "git/tags", worktree()))

	// then
	require.Len(t, rows, 2)
	assert.Equal(t, "v1.0.0", rows[0].Name)
	assert.False(t, rows[0].Annotated)
	assert.Equal(t, "add both", rows[0].Subject)
	assert.Equal(t, "v2.0.0", rows[1].Name)
	assert.True(t, rows[1].Annotated)
	assert.Equal(t, "release two", rows[1].Subject)
	assertGolden(t, "tags", rows)
}

func TestGitTagsAccessor_ListsNothingWithoutTags(t *testing.T) {
	// given
	g := initRepo(t)
	require.NoError(t, g.commitFile("a.txt", "a\n", "add a"))

	// when
	rows, err := gitAccessor(t, "git/tags").List(t.Context(), g.dir)

	// then
	require.NoError(t, err)
	assert.Empty(t, rows)
}

func tagRows(t *testing.T, rows []any) []dao.TagRow {
	t.Helper()

	tags := make([]dao.TagRow, 0, len(rows))
	for _, row := range rows {
		tag, ok := row.(dao.TagRow)
		require.Truef(t, ok, "expected dao.TagRow, but got %T", row)
		tags = append(tags, tag)
	}

	return tags
}
