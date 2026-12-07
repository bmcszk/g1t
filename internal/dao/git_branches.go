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
)

const localBranchFormat = "%(refname)%00%(refname:short)%00%(objectname)%00%(upstream:short)%00%(upstream:track)" +
	"%00%(HEAD)%00%(subject)%00%(symref)"

const detachedHeadFormat = "%H%x00%s"

// BranchSection groups a branch row: the detached HEAD, a local branch, or a remote branch.
type BranchSection string

const (
	BranchSectionHead   BranchSection = "head"
	BranchSectionLocal  BranchSection = "local"
	BranchSectionRemote BranchSection = "remote"
)

// BranchRow is one branch row; the branches view binds to these fields.
type BranchRow struct {
	Ref      string
	Name     string
	Section  BranchSection
	Head     bool
	Upstream string
	Ahead    int
	Behind   int
	OID      string
	Subject  string
}

// GitBranches reads the branch rows of one worktree.
type GitBranches struct {
	NonResource
}

// List returns branch rows in head, local, remote section order.
func (*GitBranches) List(ctx context.Context, ns string) ([]any, error) {
	repo, err := worktreeRepo(ns, gitBranchesGVR)
	if err != nil {
		return nil, err
	}

	rows, err := loadBranches(ctx, repo)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", gitBranchesGVR, err)
	}

	return anyRows(rows), nil
}

func loadBranches(ctx context.Context, repo git.Repo) ([]BranchRow, error) {
	out, err := repo.Command("for-each-ref", "--format="+localBranchFormat, "refs/heads", "refs/remotes").Output(ctx)
	if err != nil {
		return nil, err
	}

	rows, attached, err := parseBranchRecords(git.SplitFieldRecords(string(out)))
	if err != nil {
		return nil, err
	}
	if attached {
		return rows, nil
	}

	detached, err := headIsDetached(ctx, repo)
	if err != nil || !detached {
		return rows, err
	}
	head, err := loadDetachedHead(ctx, repo)
	if err != nil {
		return nil, err
	}

	return append([]BranchRow{head}, rows...), nil
}

func parseBranchRecords(records [][]string) ([]BranchRow, bool, error) {
	rows := make([]BranchRow, 0, len(records))
	attached := false
	for _, record := range records {
		if isSymbolicRef(record) {
			continue
		}
		row, err := parseBranchRecord(record)
		if err != nil {
			return nil, false, err
		}
		attached = attached || row.Head
		rows = append(rows, row)
	}

	return rows, attached, nil
}

// isSymbolicRef drops alias refs such as origin/HEAD: they name another branch, they are not branches.
func isSymbolicRef(fields []string) bool {
	return len(fields) == 8 && fields[7] != ""
}

func parseBranchRecord(fields []string) (BranchRow, error) {
	if len(fields) != 8 {
		return BranchRow{}, fmt.Errorf("parse branch record %q: want 8 fields", fields)
	}

	ahead, behind, err := parseBranchTrack(fields[4])
	if err != nil {
		return BranchRow{}, err
	}

	return BranchRow{
		Ref:      fields[0],
		Name:     fields[1],
		OID:      fields[2],
		Upstream: fields[3],
		Ahead:    ahead,
		Behind:   behind,
		Head:     fields[5] == "*",
		Subject:  fields[6],
		Section:  branchSectionOf(fields[0]),
	}, nil
}

func branchSectionOf(ref string) BranchSection {
	if strings.HasPrefix(ref, "refs/remotes/") {
		return BranchSectionRemote
	}

	return BranchSectionLocal
}

// parseBranchTrack reads %(upstream:track), which prints "[ahead 1]", "[behind 2]", "[ahead 1, behind 2]", "[gone]", or nothing.
func parseBranchTrack(value string) (ahead, behind int, err error) {
	value = strings.TrimSuffix(strings.TrimPrefix(value, "["), "]")
	if value == "" || value == "gone" {
		return 0, 0, nil
	}

	for _, part := range strings.Split(value, ", ") {
		kind, count, found := strings.Cut(part, " ")
		if !found {
			return 0, 0, fmt.Errorf("parse branch track %q: want <kind> <count>", value)
		}
		number, convErr := strconv.Atoi(count)
		if convErr != nil {
			return 0, 0, fmt.Errorf("parse branch track %q: %w", value, convErr)
		}
		switch kind {
		case "ahead":
			ahead = number
		case "behind":
			behind = number
		}
	}

	return ahead, behind, nil
}

func headIsDetached(ctx context.Context, repo git.Repo) (bool, error) {
	_, err := repo.Command("symbolic-ref", "-q", headRef).Output(ctx)
	if err == nil {
		return false, nil
	}

	var exitErr *git.ExitError
	if errors.As(err, &exitErr) && exitErr.Code == 1 {
		return true, nil
	}

	return false, err
}

func loadDetachedHead(ctx context.Context, repo git.Repo) (BranchRow, error) {
	out, err := repo.Command("log", "-1", "--format="+detachedHeadFormat, headRef).Output(ctx)
	if err != nil {
		return BranchRow{}, err
	}
	fields := strings.SplitN(strings.TrimSuffix(string(out), "\n"), "\x00", 2)
	if len(fields) != 2 {
		return BranchRow{}, fmt.Errorf("parse detached head %q: want oid and subject", out)
	}

	return BranchRow{
		Ref:     headRef,
		Name:    headRef,
		Section: BranchSectionHead,
		Head:    true,
		OID:     fields[0],
		Subject: fields[1],
	}, nil
}
