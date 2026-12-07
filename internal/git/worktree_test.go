// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package git_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/git"
)

func TestOpenWorktree_ResolvesRootFromSubdirectory(t *testing.T) {
	// given
	f := newFixture(t)
	sub := filepath.Join(f.dir, "pkg", "deep")
	require.NoError(t, os.MkdirAll(sub, 0o750))

	// when
	repo, err := git.OpenWorktree(context.Background(), sub)

	// then
	require.NoError(t, err)
	want, err := filepath.EvalSymlinks(f.dir)
	require.NoError(t, err)
	got, err := filepath.EvalSymlinks(repo.Path)
	require.NoError(t, err)
	assert.Equal(t, want, got)
}

func TestOpenWorktree_RejectsDirectoryOutsideARepository(t *testing.T) {
	// given
	outside := t.TempDir()

	// when
	_, err := git.OpenWorktree(context.Background(), outside)

	// then
	assert.Error(t, err)
}
