// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import "path/filepath"

// titleScope is what a title's parenthesised slot answers: which repository a view reads, which revision and path
// inside it, or which side of the index a diff reads.
type titleScope int

const (
	// titleRepo names the thing a path-scoped view reads - a worktree or a remote - by its own basename.
	titleRepo titleScope = iota

	// titleRev names the revision a view reads with the path inside it, or the bare revision when it reads it whole.
	titleRev

	// titleSide names the file a diff reads with the side of the index it reads.
	titleSide
)

// titleExtras builds the parenthesised slot every git view's title prints, in the one grammar those three scopes share.
func titleExtras(scope titleScope, rev, path, side string) string {
	if path == "" && rev == "" && side == "" {
		return ""
	}

	switch scope {
	case titleRev:
		if path == "" {
			return rev
		}

		return rev + ":" + path
	case titleSide:
		return path + " · " + side
	default:
		return filepath.Base(filepath.Clean(path))
	}
}
