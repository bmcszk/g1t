// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import "github.com/bmcszk/g1t/internal/resource"

// NewWorktreeDiff hands the package-external help gate a diff view pointed at one worktree path. The staging keys only
// hint where the patch has a worktree side, and showFile is private, so the gate would otherwise probe a commit diff.
func NewWorktreeDiff(gvr resource.GVR, path string) ResourceViewer {
	d := newDiffView(gvr)
	d.showFile(path, false)

	return d
}
