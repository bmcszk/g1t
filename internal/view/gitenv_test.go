// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/config"
)

func TestCommitsEnvNamesTheGitVocabulary(t *testing.T) {
	// given
	dir := buildCommitRepo(t, 3)
	t.Chdir(dir)
	v := launchCommits(t)
	v.GetTable().Select(2, 0)
	sha := commitSHA(t, dir, "HEAD~1")

	// when
	env := v.GetTable().EnvFn()()

	// then
	assert.Equal(t, sha, env["GIT_SHA"])
	assert.Equal(t, "main", env["GIT_BRANCH"])
	assert.Equal(t, dir, env["GIT_REPO"])
	assert.Equal(t, dir, env["GIT_WORKTREE"])
	assert.Equal(t, "commit one", env["COL-SUBJECT"])
}

func TestStatusEnvNamesTheChangedFile(t *testing.T) {
	// given
	dir := buildStatusRepo(t)
	writeFile(t, dir, "a.txt", "two\n")
	t.Chdir(dir)
	v := launchStatus(t)

	// when
	env := v.GetTable().EnvFn()()

	// then
	assert.Equal(t, "a.txt", env["GIT_FILE"])
	assert.Equal(t, commitSHA(t, dir, "HEAD"), env["GIT_SHA"])
	assert.Equal(t, "main", env["GIT_BRANCH"])
	assert.Equal(t, dir, env["GIT_REPO"])
}

func selectTreeRow(t *testing.T, v *Tree, name string) {
	t.Helper()
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		if strings.TrimSpace(v.GetTable().GetCell(row, 0).Text) == name {
			v.GetTable().Select(row, 0)

			return
		}
	}
	t.Fatalf("tree row %q not found", name)
}

func TestTreeEnvNamesTheSelectedEntryAsTheFile(t *testing.T) {
	// given a worktree with one root file
	dir := buildTreeRepo(t)
	t.Chdir(dir)
	v := launchTreeAt(t, "")

	// when the row naming the file entry is selected
	selectTreeRow(t, v, "README.md")
	env := v.GetTable().EnvFn()()

	// then
	assert.Equal(t, "README.md", env["GIT_FILE"])
	assert.Equal(t, commitSHA(t, dir, "HEAD"), env["GIT_SHA"])
	assert.Equal(t, dir, env["GIT_REPO"])
}

func TestGitShaSubstitutesIntoAPluginArg(t *testing.T) {
	// given the shipped commit plugin and a commits view on a commit
	plugins := config.NewPlugins()
	require.NoError(t, plugins.Load("../../plugins/git-log.yaml", false))
	p, ok := plugins.Plugins["git-show"]
	require.True(t, ok)
	dir := buildCommitRepo(t, 3)
	t.Chdir(dir)
	v := launchCommits(t)
	v.GetTable().Select(2, 0)

	// when
	args := make([]string, 0, len(p.Args))
	env := v.GetTable().EnvFn()()
	for _, a := range p.Args {
		arg, err := env.Substitute(a)
		require.NoError(t, err)
		args = append(args, arg)
	}

	// then
	assert.Equal(t, []string{"--no-pager", "show", "--stat", commitSHA(t, dir, "HEAD~1")}, args)
}
