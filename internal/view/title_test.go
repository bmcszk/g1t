// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/icons"
)

// TestTitle_EveryViewStatesItsScopeInOneGrammar pins the parenthesised slot of every git view's title. A view names
// its scope in one of three shapes only - the thing's own basename, rev:path, or the path with the side of the index -
// and never the absolute path it reads.
func TestTitle_EveryViewStatesItsScopeInOneGrammar(t *testing.T) {
	// given a repo whose directory name is one word, holding a tag, a remote, a stash and one dirty file
	dir, sha := buildTitleRepo(t)
	t.Chdir(dir)
	name := filepath.Base(dir)
	dirty := name + " " + icons.Glyph(icons.Dirty, true) + "1"

	// when
	cases := []struct {
		label string
		open  func() TableViewer
		want  string
	}{
		{"git/commits", func() TableViewer { return launchCommits(t) }, name},
		{"git/status", func() TableViewer { return launchStatus(t) }, dirty},
		{"git/branches", func() TableViewer { return launchBranches(t) }, dirty},
		{"git/tags", func() TableViewer { return launchTags(t) }, name},
		{"git/stashes", func() TableViewer { return launchStashes(t) }, name},
		{"git/reflog", func() TableViewer { return launchReflog(t) }, name},
		{"git/worktrees", func() TableViewer { return launchWorktrees(t) }, name},
		{"git/remotes", func() TableViewer { return launchRemotes(t) }, name},
		{"git/remote-branches", func() TableViewer { return launchRemoteBranches(t) }, "origin"},
		{"git/tree", func() TableViewer { return launchTreeAt(t, "HEAD:src") }, "HEAD:src"},
		{"git/file", func() TableViewer { return launchBlobAt(t, "HEAD:src/main.go") }, "HEAD:src/main.go"},
		{"git/blame", func() TableViewer { return launchBlameAt(t, "HEAD:src/main.go") }, "HEAD:src/main.go"},
		{"git/diff side", func() TableViewer { return launchDiffFile(t, "README.md", false) }, "README.md · unstaged"},
		{"git/diff rev", func() TableViewer { return launchDiffCommit(t, sha) }, sha},
		{"git/diff bare", func() TableViewer { return launchBareDiff(t) }, name},
	}

	for _, c := range cases {
		v := c.open()

		// then the view hands the title exactly one of the three shapes
		assert.Equal(t, c.want, v.GetTable().Extras, "%s states its scope", c.label)
		assert.Contains(t, v.GetTable().GetTitle(), c.want, "%s prints its scope", c.label)
		assert.NotContains(t, v.GetTable().GetTitle(), dir, "%s prints the absolute path", c.label)
	}
}

// launchBareDiff opens the diff view on a request the user has not picked yet, which is what `:diff` lands on.
func launchBareDiff(t *testing.T) *Diff {
	t.Helper()
	v := newDiff(t)
	require.NoError(t, newViewApp(t).inject(v, true))

	return v
}

// buildTitleRepo lays out the fixture the title cases read: a worktree named "work" off a bare origin, one committed
// subdirectory, one stash, one tag and one dirty file. It hands back the worktree and the short sha of HEAD.
func buildTitleRepo(t *testing.T) (dir, sha string) {
	t.Helper()
	dir, _ = buildRefsRepo(t)
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "src"), 0o750))
	writeFile(t, dir, "src/main.go", "package main\n")
	runGit(t, dir, "add", "src/main.go")
	runGit(t, dir, "commit", "-q", "-m", "add source")
	writeFile(t, dir, "README.md", "stash me\n")
	runGit(t, dir, "stash", "push", "-q", "-m", "wip")
	writeFile(t, dir, "README.md", "changed\n")
	runGit(t, dir, "tag", "v1")

	return dir, strings.TrimSpace(runGit(t, dir, "rev-parse", "--short", "HEAD"))
}
