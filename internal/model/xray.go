// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package model

import (
	"errors"
	"fmt"

	"github.com/bmcszk/g1t/internal/dao"
)

// XrayNode is one commit on the commit DAG: its first parent hangs under it, and a merge hangs each extra parent's own
// chain beside that first parent.
type XrayNode struct {
	SHA      string
	Subject  string
	Parents  []string
	Children []XrayNode
}

// BuildDAG lays the commits out as a first-parent chain from the newest row; a merge adds one child chain per extra
// parent, and every chain stops where it meets a commit already on the DAG. The log page bounds the walk, so a
// truncated page ends a chain at the deepest commit it holds.
func BuildDAG(rows []dao.CommitRow) (XrayNode, error) {
	if len(rows) == 0 {
		return XrayNode{}, errors.New("xray: no commits to graph")
	}
	builder := dagBuilder{commits: indexCommits(rows), visited: make(map[string]bool, len(rows))}
	root := builder.chain(rows[0].SHA)
	if root == nil {
		return XrayNode{}, fmt.Errorf("xray: HEAD commit %q is missing from the log page", rows[0].SHA)
	}

	return *root, nil
}

type dagBuilder struct {
	commits map[string]dao.CommitRow
	visited map[string]bool
}

func indexCommits(rows []dao.CommitRow) map[string]dao.CommitRow {
	commits := make(map[string]dao.CommitRow, len(rows))
	for _, row := range rows {
		commits[row.SHA] = row
	}

	return commits
}

func (b *dagBuilder) chain(sha string) *XrayNode {
	shas := b.walk(sha)
	if len(shas) == 0 {
		return nil
	}
	nodes := b.link(shas)
	b.attachMerges(nodes)
	root := nodes[0]

	return &root
}

// walk collects the first-parent run from sha, stopping at a visited commit, the log page's end, or the root commit.
func (b *dagBuilder) walk(sha string) []string {
	var shas []string
	for sha != "" && !b.visited[sha] {
		commit, ok := b.commits[sha]
		if !ok {
			break
		}
		b.visited[sha] = true
		shas = append(shas, sha)
		sha = firstParent(commit.Parents)
	}

	return shas
}

func (b *dagBuilder) link(shas []string) []XrayNode {
	nodes := make([]XrayNode, len(shas))
	for i := len(shas) - 1; i >= 0; i-- {
		commit := b.commits[shas[i]]
		nodes[i] = XrayNode{SHA: commit.SHA, Subject: commit.Subject, Parents: commit.Parents}
		if i+1 < len(nodes) {
			nodes[i].Children = append(nodes[i].Children, nodes[i+1])
		}
	}

	return nodes
}

func (b *dagBuilder) attachMerges(nodes []XrayNode) {
	for i := range nodes {
		parents := nodes[i].Parents
		if len(parents) < 2 {
			continue
		}
		for _, parent := range parents[1:] {
			if branch := b.chain(parent); branch != nil {
				nodes[i].Children = append(nodes[i].Children, *branch)
			}
		}
	}
}

func firstParent(parents []string) string {
	if len(parents) == 0 {
		return ""
	}

	return parents[0]
}
