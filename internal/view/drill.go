// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"strings"
)

// splitInstance reads the `<rev>:<path>` encoding the drill chain hands a blob or blame view.
func splitInstance(instance string) (rev, path string) {
	if before, after, found := strings.Cut(instance, ":"); found {
		return before, after
	}

	return "", instance
}

// splitRevDir reads a tree target: `<rev>` at the root, `<rev>:<dir>` inside one directory.
func splitRevDir(instance string) (rev, dir string) {
	if before, after, found := strings.Cut(instance, ":"); found {
		return before, after
	}

	return instance, ""
}

// treeInstance encodes the tree view target: a revision alone at the root, and `<rev>:<dir>` inside one directory.
func treeInstance(rev, dir string) string {
	if dir == "" {
		return rev
	}

	return rev + ":" + dir
}

// openTree pushes the tree of one revision, or of one directory inside it.
func openTree(a *App, rev, dir string) {
	v := NewTree(treeCmd)
	v.SetInstance(treeInstance(rev, dir))
	if err := a.inject(v, false); err != nil {
		a.Flash().Err(err)
	}
}

// openBlob pushes one file at one revision.
func openBlob(a *App, rev, path string) {
	v := NewBlob(blobCmd)
	v.SetInstance(rev + ":" + path)
	if err := a.inject(v, false); err != nil {
		a.Flash().Err(err)
	}
}

// openRemoteBranches pushes the branches one remote carries.
func openRemoteBranches(a *App, remote string) {
	v := NewRemoteBranches(remoteBranchesCmd)
	v.SetInstance(remote)
	if err := a.inject(v, false); err != nil {
		a.Flash().Err(err)
	}
}

// openBlame pushes the blame of one file at one revision.
func openBlame(a *App, rev, path string) {
	v := NewBlame(blameCmd)
	v.SetInstance(rev + ":" + path)
	if err := a.inject(v, false); err != nil {
		a.Flash().Err(err)
	}
}
