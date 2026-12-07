// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/dao"
)

func TestGitBlobAccessor_ListsTheNumberedTextLines(t *testing.T) {
	// when
	rows := blobRows(t, dao.NewGitBlob("HEAD", "README.md"), worktree())

	// then
	require.Len(t, rows, 1)
	assert.Equal(t, 1, rows[0].LineNo)
	assert.Equal(t, "# g1t fixture", rows[0].Text)
	assertGolden(t, "blob", rows)
}

func TestGitBlobAccessor_ShowsOneBlobRowForABinaryFile(t *testing.T) {
	// given
	g := initRepo(t)
	content := "\x00alpha\x00beta\n"
	require.NoError(t, g.commitFile("raw.bin", content, "add binary"))

	// when
	rows := blobRows(t, dao.NewGitBlob("HEAD", "raw.bin"), g.dir)

	// then
	require.Len(t, rows, 1)
	assert.Equal(t, fmt.Sprintf("binary file, %d bytes", len(content)), rows[0].Text)
	assert.Zero(t, rows[0].LineNo)
}

func TestGitBlobAccessor_RejectsABlobWithoutAPath(t *testing.T) {
	// when
	_, err := dao.NewGitBlob("HEAD", "").List(t.Context(), worktree())

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "path")
}

func TestGitBlobAccessor_IsRegistered(t *testing.T) {
	// when
	accessor := gitAccessor(t, "git/blob")

	// then
	_, ok := accessor.(*dao.GitBlob)
	assert.True(t, ok, "git/blob must use the blob loader, got %T", accessor)
}

func blobRows(t *testing.T, loader *dao.GitBlob, path string) []dao.BlobRow {
	t.Helper()

	rows, err := loader.List(t.Context(), path)
	require.NoError(t, err)

	lines := make([]dao.BlobRow, 0, len(rows))
	for _, row := range rows {
		line, ok := row.(dao.BlobRow)
		require.Truef(t, ok, "expected dao.BlobRow, but got %T", row)
		lines = append(lines, line)
	}

	return lines
}
