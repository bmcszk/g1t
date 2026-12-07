// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"context"
	"fmt"
	"strings"

	"github.com/bmcszk/g1t/internal/git"
	"github.com/bmcszk/g1t/internal/resource"
)

const gitRemoteBranchesGVR = resource.GVR("git/remote-branches")

// GitRemoteBranches reads the branches one remote carries, with the counters of the local branch that tracks each.
type GitRemoteBranches struct {
	NonResource

	remote string
}

// NewGitRemoteBranches returns the reader of one remote's branches.
func NewGitRemoteBranches(remote string) *GitRemoteBranches {
	a := GitRemoteBranches{remote: remote}
	a.Init(nil, gitRemoteBranchesGVR)

	return &a
}

// List returns one row per branch of the remote, the local twin's tracking counters folded in.
func (a *GitRemoteBranches) List(ctx context.Context, ns string) ([]any, error) {
	repo, err := worktreeRepo(ns, gitRemoteBranchesGVR)
	if err != nil {
		return nil, err
	}

	rows, err := loadRemoteBranchRows(ctx, repo, a.remote)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", gitRemoteBranchesGVR, err)
	}

	return anyRows(rows), nil
}

func loadRemoteBranchRows(ctx context.Context, repo git.Repo, remote string) ([]BranchRow, error) {
	if strings.TrimSpace(remote) == "" {
		return nil, fmt.Errorf("%s: no remote named", gitRemoteBranchesGVR)
	}

	out, err := repo.Command("for-each-ref", "--format="+localBranchFormat, "refs/heads", "refs/remotes/"+remote).Output(ctx)
	if err != nil {
		return nil, err
	}
	rows, _, err := parseBranchRecords(git.SplitFieldRecords(string(out)))
	if err != nil {
		return nil, err
	}

	return remoteBranchRows(rows, remote), nil
}

// remoteBranchRows keeps one row per branch of the remote and folds the local branch that tracks it in: a tracking ref
// has no ahead/behind and no HEAD marker of its own, so the twin's stand in for them. The object and the subject stay
// the ones the remote carries.
func remoteBranchRows(rows []BranchRow, remote string) []BranchRow {
	twins := make(map[string]BranchRow, len(rows))
	for _, row := range rows {
		if row.Section == BranchSectionLocal && row.Upstream != "" {
			twins[row.Upstream] = row
		}
	}

	prefix := remote + "/"
	drill := make([]BranchRow, 0, len(rows))
	for i, row := range rows {
		if row.Section != BranchSectionRemote || !strings.HasPrefix(row.Name, prefix) {
			continue
		}
		drill = append(drill, remoteBranchRow(&rows[i], remote, twins))
	}

	return drill
}

func remoteBranchRow(row *BranchRow, remote string, twins map[string]BranchRow) BranchRow {
	drill := BranchRow{
		Ref:     row.Ref,
		Name:    strings.TrimPrefix(row.Name, remote+"/"),
		Section: BranchSectionRemote,
		OID:     row.OID,
		Subject: row.Subject,
	}
	twin, tracked := twins[row.Name]
	if !tracked {
		return drill
	}
	drill.Upstream = twin.Name
	drill.Ahead, drill.Behind, drill.Head = twin.Ahead, twin.Behind, twin.Head

	return drill
}
