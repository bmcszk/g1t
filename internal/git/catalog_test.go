// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package git_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/git"
)

func TestLoadCatalog_ListsTheRevisionsAndPathsOfTheRepository(t *testing.T) {
	// given a repository with one branch, one tag and one tracked file
	f := newFixture(t)
	f.write("README.md", "base\n")
	f.run("add", "README.md")
	f.run("commit", "-q", "-m", "base")
	f.run("tag", "v1")
	f.run("tag", "-a", "annotated", "-m", "annotated v1")

	// when
	catalog, err := git.LoadCatalog(t.Context(), f.repo)

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"main"}, catalog.Branches)
	assert.Equal(t, []string{"annotated", "v1"}, catalog.Tags)
	require.Len(t, catalog.Commits, 2)
	assert.Len(t, catalog.Commits[0], 7)
	assert.Equal(t, []string{"README.md"}, catalog.Paths)
}

func TestCatalog_InstancesPairRevisionsWithPathsForTheFilePathViews(t *testing.T) {
	// given
	catalog := git.Catalog{
		Commits:  []string{"abc1234"},
		Branches: []string{"main"},
		Tags:     []string{"v1"},
		Paths:    []string{"README.md"},
	}

	// when
	commits := catalog.Instances("git/commits")
	tree := catalog.Instances("git/tree")

	// then a plain list view takes the revisions alone, the path views take <rev>:<path> as well
	assert.ElementsMatch(t, []string{"abc1234", "main", "v1"}, commits)
	assert.ElementsMatch(t, []string{"abc1234", "main", "v1", "HEAD:README.md"}, tree)
}
