// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao

import (
	"context"
	"fmt"
	"path"
	"strconv"
	"strings"

	"github.com/bmcszk/g1t/internal/git"
)

const treeNoSize = int64(-1)

// TreeRow is one entry of a tree object; the tree view binds to these fields.
type TreeRow struct {
	Name string
	Path string
	Mode string
	Kind string
	OID  string
	Size int64
}

// GitTree lists one directory of a revision.
type GitTree struct {
	NonResource

	rev string
	dir string
}

// NewGitTree returns a tree reader for one revision and directory; an empty revision reads HEAD.
func NewGitTree(rev, dir string) *GitTree {
	t := GitTree{rev: rev, dir: strings.Trim(path.Clean("/"+dir), "/")}
	t.Init(nil, gitTreeGVR)

	return &t
}

// List returns the entries of the revision's directory, in git's name order.
func (a *GitTree) List(ctx context.Context, ns string) ([]any, error) {
	repo, err := worktreeRepo(ns, gitTreeGVR)
	if err != nil {
		return nil, err
	}

	rows, err := loadTree(ctx, repo, a.rev, a.dir)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", gitTreeGVR, err)
	}

	return anyRows(rows), nil
}

func loadTree(ctx context.Context, repo git.Repo, rev, dir string) ([]TreeRow, error) {
	out, err := repo.Command("ls-tree", "-l", "-z", treeTarget(rev, dir)).Output(ctx)
	if err != nil {
		return nil, err
	}

	records := git.SplitRecords(string(out))
	rows := make([]TreeRow, 0, len(records))
	for _, record := range records {
		row, parseErr := parseTreeRecord(record, dir)
		if parseErr != nil {
			return nil, parseErr
		}
		rows = append(rows, row)
	}

	return rows, nil
}

// treeTarget names the object ls-tree reads: the commit itself at its root, or one directory inside it.
func treeTarget(rev, dir string) string {
	if dir == "" {
		return orHead(rev)
	}

	return orHead(rev) + ":" + dir
}

func orHead(rev string) string {
	if strings.TrimSpace(rev) == "" {
		return headRef
	}

	return rev
}

func parseTreeRecord(record, dir string) (TreeRow, error) {
	meta, name, found := strings.Cut(record, "\t")
	if !found {
		return TreeRow{}, fmt.Errorf("parse tree record %q: want meta and name", record)
	}
	fields := strings.Fields(meta)
	if len(fields) != 4 {
		return TreeRow{}, fmt.Errorf("parse tree record %q: want 4 meta fields", record)
	}
	size, err := parseTreeSize(fields[3])
	if err != nil {
		return TreeRow{}, err
	}

	return TreeRow{
		Name: name,
		Path: path.Join(dir, name),
		Mode: fields[0],
		Kind: fields[1],
		OID:  fields[2],
		Size: size,
	}, nil
}

func parseTreeSize(value string) (int64, error) {
	if value == "-" {
		return treeNoSize, nil
	}
	size, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse tree size %q: %w", value, err)
	}

	return size, nil
}
