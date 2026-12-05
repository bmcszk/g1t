// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/view/cmd"
)

func TestDirCmd_SwitchesTheRepositoryTheGitViewsRead(t *testing.T) {
	// given a session reading a one-commit repository
	t.Chdir(buildCommitRepo(t, 1))
	a := newViewApp(t)
	require.NoError(t, a.command.run(cmd.NewInterpreter(commitShortCmd), "", true, true))
	first, ok := a.Content.Current().(*Commits)
	require.True(t, ok)
	require.Equal(t, 2, first.GetTable().GetRowCount())

	// when `:dir` names another repository
	other := buildCommitRepo(t, 3)
	require.NoError(t, a.dirCmd(other, true))

	// then the session reads the new repository, and the view it lands on proves it
	second, ok := a.Content.Current().(*Commits)
	require.True(t, ok)
	assert.Equal(t, 4, second.GetTable().GetRowCount())
	require.NoError(t, a.command.run(cmd.NewInterpreter(commitShortCmd), "", true, true))
	third, ok := a.Content.Current().(*Commits)
	require.True(t, ok)
	assert.Equal(t, 4, third.GetTable().GetRowCount())
}

func TestDirCmd_BrowsesADirectoryThatIsNotARepository(t *testing.T) {
	// given
	t.Chdir(buildCommitRepo(t, 1))
	a := newViewApp(t)
	plain := t.TempDir()

	// when
	require.NoError(t, a.dirCmd(plain, true))

	// then the directory browser is what the session opened, as before
	require.NotNil(t, a.Content.Current())
	assert.Equal(t, string(dirCmd), a.Content.Current().Name())
}
