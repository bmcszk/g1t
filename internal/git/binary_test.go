// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package git_test

import (
	"context"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/git"
)

const missingBinary = "g1t-no-such-git-binary"

// withoutGitBinary names an executable no PATH holds and puts the real git back after the test, because the
// resolution lives for the whole session.
func withoutGitBinary(t *testing.T) {
	t.Helper()

	t.Cleanup(func() {
		_, err := git.ResolveBinary(git.DefaultBinary)
		require.NoError(t, err)
	})
	_, err := git.ResolveBinary(missingBinary)
	require.Error(t, err)
}

func TestResolveBinary_FindsTheGitExecutable(t *testing.T) {
	// given
	// when
	path, err := git.ResolveBinary(git.DefaultBinary)

	// then
	require.NoError(t, err)
	want, err := exec.LookPath(git.DefaultBinary)
	require.NoError(t, err)
	assert.Equal(t, want, path)
}

func TestResolveBinary_ReportsTheMissingBinaryByName(t *testing.T) {
	// given a session that names an executable no PATH holds
	withoutGitBinary(t)

	// when
	_, err := git.ResolveBinary(missingBinary)

	// then
	require.ErrorIs(t, err, git.ErrNoGitBinary)
	assert.Contains(t, err.Error(), "git binary not found in PATH")
	assert.Contains(t, err.Error(), missingBinary)
}

func TestBinaryPath_AnswersTheResolvedBinary(t *testing.T) {
	// given
	_, err := git.ResolveBinary(git.DefaultBinary)
	require.NoError(t, err)

	// when
	path, err := git.BinaryPath()

	// then
	require.NoError(t, err)
	want, err := exec.LookPath(git.DefaultBinary)
	require.NoError(t, err)
	assert.Equal(t, want, path)
}

func TestRepoCommand_RefusesToRunWithoutAGitBinary(t *testing.T) {
	// given a session with no git executable, and a repository that would answer
	withoutGitBinary(t)
	repo := git.Repo{Path: newFixture(t).dir}

	// when
	_, err := repo.Command("rev-parse", "--show-toplevel").Output(context.Background())

	// then
	require.ErrorIs(t, err, git.ErrNoGitBinary)
	require.NotErrorIs(t, err, exec.ErrNotFound)
	assert.Contains(t, err.Error(), "git binary not found in PATH")
}
