// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSuggestCommand_CompletesAGitInstanceFromTheCachedCatalog(t *testing.T) {
	// given a repository whose base commit is abbreviated in the cached catalog
	dir := buildTreeRepo(t)
	short := strings.TrimSpace(runGit(t, dir, "rev-parse", "--short", "HEAD~1"))
	t.Chdir(dir)
	a := newViewApp(t)

	// when the prompt asks for what follows a partial revision
	got := a.suggestCommand()("tree " + short[:4])

	// then the abbreviated commit completes from the cached list
	assert.Contains(t, got, short[4:])
}

func TestSuggestCommand_CompletesABranchAndAPathInstance(t *testing.T) {
	// given
	dir := buildTreeRepo(t)
	runGit(t, dir, "branch", "topic")
	t.Chdir(dir)
	a := newViewApp(t)

	// when/then a branch name completes for a list view
	assert.Contains(t, a.suggestCommand()("branches to"), "pic")
	// and a path completes as a <rev>:<path> instance for the file views
	assert.Contains(t, a.suggestCommand()("blob HEAD:src/ma"), "in.go")
}

func TestSuggestCommand_ReadsTheCatalogOncePerRepository(t *testing.T) {
	// given a session that already answered one suggestion
	dir := buildTreeRepo(t)
	t.Chdir(dir)
	a := newViewApp(t)
	require.NotEmpty(t, a.suggestCommand()("commits "))

	// when the repository gains a commit the cached snapshot cannot hold
	writeFile(t, dir, "later.txt", "later\n")
	runGit(t, dir, "add", "later.txt")
	runGit(t, dir, "commit", "-q", "-m", "later")
	short := strings.TrimSpace(runGit(t, dir, "rev-parse", "--short", "HEAD"))

	// then that commit does not complete: the catalog is read once per repository, not per keystroke
	assert.NotContains(t, a.suggestCommand()("commits "+short[:4]), short[4:])
}

func TestSuggestCommand_CompletesTheRepoSwitcherWithTheSessionRepository(t *testing.T) {
	// given a session reading one repository; v1 serves that repo and no other
	dir := buildTreeRepo(t)
	dir, err := filepath.EvalSymlinks(dir)
	require.NoError(t, err)
	t.Chdir(dir)
	a := newViewApp(t)
	require.Equal(t, dir, a.RepoPath())

	// when the repo switcher is typed with a truncated path
	got := a.suggestCommand()("dir " + dir[:len(dir)-3])

	// then the rest of the repository path completes
	assert.Equal(t, []string{dir[len(dir)-3:]}, []string(got))
}
