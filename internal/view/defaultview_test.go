// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/config"
)

func TestHomeCmd_SelectsTheCommitsViewInsideARepository(t *testing.T) {
	// given
	t.Chdir(buildCommitRepo(t, 2))
	a := newViewApp(t)

	// when
	home := a.command.homeCmd()

	// then
	assert.Equal(t, commitShortCmd, home)
}

func TestHomeCmd_SelectsTheCommitsViewFromASubdirectory(t *testing.T) {
	// given
	dir := buildCommitRepo(t, 2)
	sub := filepath.Join(dir, "nested", "deeper")
	require.NoError(t, os.MkdirAll(sub, 0o750))
	t.Chdir(sub)
	a := newViewApp(t)

	// when
	home := a.command.homeCmd()

	// then
	assert.Equal(t, commitShortCmd, home)
}

func TestHomeCmd_OpensTheDirectoryBrowserOutsideARepository(t *testing.T) {
	// given
	t.Chdir(t.TempDir())
	a := newViewApp(t)

	// when
	home := a.command.homeCmd()

	// then
	assert.Equal(t, outsideRepoHome, home)
}

func TestDefaultCmd_OpensTheCommitsViewInsideARepository(t *testing.T) {
	// given
	t.Chdir(buildCommitRepo(t, 3))
	a := newViewApp(t)

	// when
	require.NoError(t, a.command.defaultCmd(true))

	// then
	require.NotNil(t, a.Content.Current())
	assert.Equal(t, string(commitCmd), a.Content.Current().Name())
	commits, ok := a.Content.Current().(*Commits)
	require.True(t, ok)
	assert.Equal(t, 4, commits.GetTable().GetRowCount())
}

func TestDefaultCmd_LandsOnTheHelpScreenOutsideARepository(t *testing.T) {
	// given
	t.Chdir(t.TempDir())
	a := newViewApp(t)

	// when
	require.NoError(t, a.command.defaultCmd(true))

	// then
	require.NotNil(t, a.Content.Current())
	assert.Equal(t, string(helpCmdName), a.Content.Current().Name())
	assert.Contains(t, a.Flash().Last().Text, "not a git repository")
}

func TestCommitsViewIsRegistered(t *testing.T) {
	// when
	v, ok := loadCustomViewers()[commitCmd]

	// then
	require.True(t, ok)
	assert.IsType(t, &Commits{}, v.viewerFn(commitCmd))
}

func TestStatusViewIsRegistered(t *testing.T) {
	// when
	v, ok := loadCustomViewers()[statusCmd]

	// then
	require.True(t, ok)
	assert.IsType(t, &Status{}, v.viewerFn(statusCmd))
}

func TestStatusShortCommandResolvesToTheStatusView(t *testing.T) {
	// given
	a := newViewApp(t)

	// when
	target, ok := a.command.alias.Resolve(statusShortCmd)

	// then
	require.True(t, ok)
	assert.Equal(t, string(statusCmd), target)
}

func TestConfigChanged_ReloadsTheAliasesWithoutARestart(t *testing.T) {
	// given a session whose alias file binds `qq` to the tags view
	dir := t.TempDir()
	config.AppConfigDir, config.AppContextsDir = dir, dir
	aliasFile := filepath.Join(dir, "aliases.yaml")
	require.NoError(t, os.WriteFile(aliasFile, []byte("aliases:\n  qq: git/tags\n"), 0o600))
	a := NewApp(config.NewConfig())
	require.NoError(t, a.Init("test", 1))
	_, ok := a.command.alias.Resolve("qq")
	require.True(t, ok)

	// when the file is edited to point `qq` at the reflog view and the config watcher reports the change
	require.NoError(t, os.WriteFile(aliasFile, []byte("aliases:\n  qq: git/reflog\n"), 0o600))
	a.ConfigChanged()

	// then the new target answers, without a restart
	target, ok := a.command.alias.Resolve("qq")
	require.True(t, ok)
	assert.Equal(t, string(reflogCmd), target)
	target, ok = a.command.alias.Resolve(commitShortCmd)
	require.True(t, ok)
	assert.Equal(t, string(commitCmd), target)
}
