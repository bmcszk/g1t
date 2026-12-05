// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSwitchRepoMergesTheWorktreeOwnConfig(t *testing.T) {
	// given a repository carrying its own g1t.yml
	dir := buildCommitRepo(t, 2)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "g1t.yml"), []byte("g1t:\n  refreshRate: 9\n"), 0o600))
	a := newViewApp(t)
	t.Chdir(dir)

	// when
	err := a.switchRepo(dir)

	// then
	require.NoError(t, err)
	assert.InDelta(t, 9.0, a.Config.K9s.RefreshRate, 0.001)
}

func TestSwitchRepoIgnoresAWorktreeWithoutItsOwnConfig(t *testing.T) {
	// given a repository with no g1t.yml
	dir := buildCommitRepo(t, 2)
	a := newViewApp(t)
	before := a.Config.K9s.RefreshRate
	t.Chdir(dir)

	// when
	err := a.switchRepo(dir)

	// then
	require.NoError(t, err)
	assert.InDelta(t, before, a.Config.K9s.RefreshRate, 0.001)
}
