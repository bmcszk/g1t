// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"strings"

	"github.com/bmcszk/g1t/internal/git"
)

// repoEnv names the session's repository: GIT_REPO and GIT_WORKTREE are the worktree root, and GIT_BRANCH and GIT_SHA
// are what HEAD points at. A repository that answers nothing leaves those keys empty, so a plugin arg over them
// substitutes empty instead of failing.
func repoEnv(app *App) Env {
	root := app.RepoPath()
	env := Env{"GIT_REPO": root, "GIT_WORKTREE": root}
	if root == "" {
		return env
	}
	repo := git.Repo{Path: root}
	env["GIT_BRANCH"] = headBranch(app)
	if out, err := repo.Command("rev-parse", "HEAD").Output(context.Background()); err == nil {
		env["GIT_SHA"] = strings.TrimSpace(string(out))
	}

	return env
}

// headBranch names the branch HEAD points at, or "" when it is detached.
func headBranch(app *App) string {
	root := app.RepoPath()
	if root == "" {
		return ""
	}
	repo := git.Repo{Path: root}
	out, err := repo.Command("symbolic-ref", "--short", "-q", "HEAD").Output(context.Background())
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(out))
}

// withRepoEnv merges the repository facts into a view's env.
func withRepoEnv(app *App, env Env) Env {
	for k, v := range repoEnv(app) {
		env[k] = v
	}

	return env
}

// commitsEnv exposes the selected commit as GIT_SHA, which a plugin such as a commit message formatter reads.
func (c *Commits) commitsEnv() Env {
	env := withRepoEnv(c.App(), c.GetTable().defaultEnv())
	env["GIT_SHA"] = c.GetTable().GetSelectedItem()

	return env
}

// statusEnv exposes the changed path as GIT_FILE, next to the repository facts HEAD names.
func (s *Status) statusEnv() Env {
	env := withRepoEnv(s.App(), s.GetTable().defaultEnv())
	env["GIT_FILE"] = env["COL-PATH"]

	return env
}

// treeEnv exposes the selected entry as GIT_FILE, so a plugin opens the file the reader picked.
func (t *Tree) treeEnv() Env {
	env := withRepoEnv(t.App(), t.GetTable().defaultEnv())
	env["GIT_FILE"] = t.GetTable().GetSelectedItem()

	return env
}
