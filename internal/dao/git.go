// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"fmt"
	"strings"

	"github.com/bmcszk/g1t/internal/git"
	"github.com/bmcszk/g1t/internal/resource"
)

const (
	gitBranchesGVR  = resource.GVR("git/branches")
	gitRemotesGVR   = resource.GVR("git/remotes")
	gitTagsGVR      = resource.GVR("git/tags")
	gitCommitsGVR   = resource.GVR("git/commits")
	gitStatusGVR    = resource.GVR("git/status")
	gitStashesGVR   = resource.GVR("git/stashes")
	gitReflogGVR    = resource.GVR("git/reflog")
	gitTreeGVR      = resource.GVR("git/tree")
	gitBlobGVR      = resource.GVR("git/blob")
	gitWorktreesGVR = resource.GVR("git/worktrees")
)

const headRef = "HEAD"

// gitVersions caches one `git --version` probe per worktree, shared by every git accessor.
var gitVersions = new(git.VersionCache)

func worktreeRepo(ns string, gvr resource.GVR) (git.Repo, error) {
	if strings.TrimSpace(ns) == "" {
		return git.Repo{}, fmt.Errorf("%s: empty worktree path", gvr)
	}

	return git.Repo{Path: ns}, nil
}

func anyRows[T any](rows []T) []any {
	out := make([]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, row)
	}

	return out
}
