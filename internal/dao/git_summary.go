// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/bmcszk/g1t/internal/git"
	"github.com/bmcszk/g1t/internal/resource"
)

const (
	gitSummaryGVR = resource.GVR("git/summary")

	// DefaultSummarySince is the commit-rate window the pulse view charts.
	DefaultSummarySince = "7.days"

	upstreamRef = "@{u}"
)

// RepoSummary is the one-row repo-health reading behind the pulse view: remote tracking, worktree, stash, and branch
// counters in one pass. HasUpstream is false when HEAD tracks nothing; the tracking counters then read as unknown.
type RepoSummary struct {
	HasUpstream bool
	Ahead       int
	Behind      int
	Dirty       int
	Stashes     int
	Unpushed    int
	Commits7d   int
}

// GitSummary reads the health counters of one worktree.
type GitSummary struct {
	NonResource

	since string
}

// NewGitSummary returns a summary reader counting commits since the given git date window.
func NewGitSummary(f Factory, since string) *GitSummary {
	a := GitSummary{since: since}
	a.Init(f, gitSummaryGVR)

	return &a
}

// List returns the worktree summary as its single row.
func (a *GitSummary) List(ctx context.Context, ns string) ([]any, error) {
	repo, err := worktreeRepo(ns, gitSummaryGVR)
	if err != nil {
		return nil, err
	}

	summary, err := loadSummary(ctx, repo, a.since)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", gitSummaryGVR, err)
	}

	return []any{summary}, nil
}

func loadSummary(ctx context.Context, repo git.Repo, since string) (RepoSummary, error) {
	summary, err := loadTracking(ctx, repo)
	if err != nil {
		return RepoSummary{}, err
	}
	counters, err := loadWorktreeCounters(ctx, repo, since)
	if err != nil {
		return RepoSummary{}, err
	}
	summary.Dirty, summary.Stashes, summary.Commits7d = counters.Dirty, counters.Stashes, counters.Commits7d

	return summary, nil
}

// loadTracking reads the counters that need an upstream; a repo without one reports them as unknown.
func loadTracking(ctx context.Context, repo git.Repo) (RepoSummary, error) {
	known, err := hasUpstream(ctx, repo)
	if err != nil || !known {
		return RepoSummary{}, err
	}
	ahead, behind, err := aheadBehind(ctx, repo)
	if err != nil {
		return RepoSummary{}, err
	}
	unpushed, err := unpushedBranches(ctx, repo)
	if err != nil {
		return RepoSummary{}, err
	}

	return RepoSummary{HasUpstream: true, Ahead: ahead, Behind: behind, Unpushed: unpushed}, nil
}

func loadWorktreeCounters(ctx context.Context, repo git.Repo, since string) (RepoSummary, error) {
	status, err := loadStatus(ctx, repo)
	if err != nil {
		return RepoSummary{}, err
	}
	stashes, err := loadStashes(ctx, repo)
	if err != nil {
		return RepoSummary{}, err
	}
	rate, err := commitCount(ctx, repo, since)
	if err != nil {
		return RepoSummary{}, err
	}

	return RepoSummary{Dirty: DirtyCount(status), Stashes: len(stashes), Commits7d: rate}, nil
}

func hasUpstream(ctx context.Context, repo git.Repo) (bool, error) {
	_, err := repo.Command("rev-parse", "--verify", "--quiet", upstreamRef).Output(ctx)
	if err == nil {
		return true, nil
	}
	var exitErr *git.ExitError
	if errors.As(err, &exitErr) && exitErr.Code == 1 {
		return false, nil
	}

	return false, err
}

func aheadBehind(ctx context.Context, repo git.Repo) (ahead, behind int, err error) {
	out, err := repo.Command("rev-list", "--left-right", "--count", headRef+"..."+upstreamRef).Output(ctx)
	if err != nil {
		return 0, 0, err
	}

	fields := strings.Fields(string(out))
	if len(fields) != 2 {
		return 0, 0, fmt.Errorf("parse rev-list counts %q: want ahead and behind", out)
	}
	ahead, err = strconv.Atoi(fields[0])
	if err != nil {
		return 0, 0, fmt.Errorf("parse ahead count %q: %w", fields[0], err)
	}
	behind, err = strconv.Atoi(fields[1])
	if err != nil {
		return 0, 0, fmt.Errorf("parse behind count %q: %w", fields[1], err)
	}

	return ahead, behind, nil
}

func unpushedBranches(ctx context.Context, repo git.Repo) (int, error) {
	out, err := repo.Command("for-each-ref", "--no-merged="+upstreamRef, "--format=%(refname:short)", "refs/heads").Output(ctx)
	if err != nil {
		return 0, err
	}

	return len(strings.Fields(string(out))), nil
}

func commitCount(ctx context.Context, repo git.Repo, since string) (int, error) {
	out, err := repo.Command("rev-list", "--count", "--since="+since, headRef).Output(ctx)
	if err != nil {
		return 0, err
	}

	count, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil {
		return 0, fmt.Errorf("parse commit count %q: %w", out, err)
	}

	return count, nil
}
