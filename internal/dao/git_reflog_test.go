// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/dao"
)

func TestGitReflogAccessor_ListsHeadEntries(t *testing.T) {
	// when
	rows := reflogRows(t, listRows(t, "git/reflog", worktree()))

	// then
	require.NotEmpty(t, rows)
	assert.Equal(t, "HEAD@{0}", rows[0].Ref)
	assert.Len(t, rows[0].OID, 40)
	assert.True(t, rows[0].Date.Equal(mustTime(t, fixtureDate)))
	assertGolden(t, "reflog", rows)
}

func TestGitReflogAccessor_IsRegistered(t *testing.T) {
	// when
	accessor := gitAccessor(t, "git/reflog")

	// then
	_, ok := accessor.(*dao.GitReflog)
	assert.True(t, ok, "git/reflog must use the reflog loader, got %T", accessor)
}

func reflogRows(t *testing.T, rows []any) []dao.ReflogRow {
	t.Helper()

	logs := make([]dao.ReflogRow, 0, len(rows))
	for _, row := range rows {
		log, ok := row.(dao.ReflogRow)
		require.Truef(t, ok, "expected dao.ReflogRow, but got %T", row)
		logs = append(logs, log)
	}

	return logs
}
