// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package git_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/git"
)

func TestRepoVersion_ProbesInstalledGit(t *testing.T) {
	// given
	f := newFixture(t)

	// when
	version, err := f.repo.Version(context.Background())

	// then
	require.NoError(t, err)
	assert.Equal(t, 2, version.Major)
	assert.True(t, version.AtLeast(git.MinVersion), "installed git %s is below the %s floor", version, git.MinVersion)
}

func TestRepoVersion_ReportsMissingWorkspace(t *testing.T) {
	// given
	repo := git.Repo{Path: filepath.Join(t.TempDir(), "gone")}

	// when
	_, err := repo.Version(context.Background())

	// then
	require.Error(t, err)
}

func TestRepoCommand_RunsInWorkspacePath(t *testing.T) {
	// given
	repo := git.Repo{Path: t.TempDir()}

	// when
	_, err := repo.Command("status", "--porcelain=v2").Output(context.Background())

	// then
	require.Error(t, err)
	var exitErr *git.ExitError
	require.ErrorAs(t, err, &exitErr)
	assert.Contains(t, exitErr.Stderr, "not a git repository")
}

func TestRepoCommand_StatusPorcelainV2OnRealRepo(t *testing.T) {
	// given
	f := newFixture(t)
	f.write("a.txt", "one\n")
	f.commitAll("add a")
	f.write("a.txt", "two\n")
	f.write("untracked.txt", "u\n")

	// when
	out, err := f.repo.Command("status").PorcelainV2().Output(context.Background())

	// then
	require.NoError(t, err)
	status, err := git.ParseStatus(string(out))
	require.NoError(t, err)
	assert.Equal(t, "main", status.Branch.Head)
	require.Len(t, status.Changes, 1)
	assert.Equal(t, ".M", status.Changes[0].XY)
	assert.Equal(t, "a.txt", status.Changes[0].Path)
	assert.Equal(t, []string{"untracked.txt"}, status.Untracked)
}

func TestRepoCommand_StatusReportsRename(t *testing.T) {
	// given
	f := newFixture(t)
	f.write("before.txt", "content\n")
	f.commitAll("add before")
	f.run("mv", "before.txt", "after.txt")

	// when
	out, err := f.repo.Command("status").PorcelainV2().Output(context.Background())

	// then
	require.NoError(t, err)
	status, err := git.ParseStatus(string(out))
	require.NoError(t, err)
	require.Len(t, status.Changes, 1)
	assert.Equal(t, git.ChangeRenamed, status.Changes[0].Kind)
	assert.Equal(t, "after.txt", status.Changes[0].Path)
	assert.Equal(t, "before.txt", status.Changes[0].OrigPath)
}

func TestRepoCommand_ForEachRefSplitsNulFields(t *testing.T) {
	// given
	f := newFixture(t)
	cmd := f.repo.Command("for-each-ref", "--format=%(refname)%00%(refname:short)%00%(objecttype)", "refs/heads")

	// when
	out, err := cmd.Output(context.Background())

	// then
	require.NoError(t, err)
	records := git.SplitFieldRecords(string(out))
	require.Len(t, records, 1)
	assert.Equal(t, []string{"refs/heads/main", "main", "commit"}, records[0])
}

func TestRepoCommand_StatusReportsAheadAndBehind(t *testing.T) {
	// given
	f := newFixture(t)
	upstream := filepath.Join(t.TempDir(), "upstream.git")
	f.run("init", "-q", "--bare", upstream)
	f.run("remote", "add", "origin", upstream)
	f.run("push", "-q", "-u", "origin", "main")

	// when
	out, err := f.repo.Command("status").PorcelainV2().Output(context.Background())

	// then
	require.NoError(t, err)
	status, err := git.ParseStatus(string(out))
	require.NoError(t, err)
	assert.Equal(t, "origin/main", status.Branch.Upstream)
	assert.Equal(t, 0, status.Branch.Ahead)
	assert.Equal(t, 0, status.Branch.Behind)
}
