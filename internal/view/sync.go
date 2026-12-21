// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"

	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/gitops"
)

// syncTarget is the checked-out branch and the upstream remote branch a push or pull talks to.
type syncTarget struct {
	branch   string
	remote   string
	upstream string
}

// pushUpstreamCmd pushes the checked-out branch to the branch it tracks.
func (w *writeSeam) pushUpstreamCmd(*tcell.EventKey) *tcell.EventKey {
	w.pushUpstream()

	return nil
}

// pullUpstreamCmd pulls the branch the checked-out branch tracks into it.
func (w *writeSeam) pullUpstreamCmd(*tcell.EventKey) *tcell.EventKey {
	w.pullUpstream()

	return nil
}

func (w *writeSeam) pushUpstream() {
	w.write(func(ctx context.Context, ops *gitops.Ops) error {
		target, ok, err := w.syncTarget(ctx, ops)
		if err != nil || !ok {
			return err
		}
		if _, err := ops.PushUpstream(ctx, target.remote, target.upstream); err != nil {
			return err
		}
		w.onLoop(func() {
			w.app.Flash().Infof("Pushed %s to %s/%s", target.branch, target.remote, target.upstream)
		})

		return nil
	})
}

func (w *writeSeam) pullUpstream() {
	w.write(func(ctx context.Context, ops *gitops.Ops) error {
		target, ok, err := w.syncTarget(ctx, ops)
		if err != nil || !ok {
			return err
		}
		if _, err := ops.Pull(ctx, target.remote, target.upstream); err != nil {
			return err
		}
		w.onLoop(func() {
			w.app.Flash().Infof("Pulled %s/%s into %s", target.remote, target.upstream, target.branch)
		})

		return nil
	})
}

// syncTarget resolves the checked-out branch's upstream; a branch without one asks for a remote branch and sets it.
func (w *writeSeam) syncTarget(ctx context.Context, ops *gitops.Ops) (syncTarget, bool, error) {
	path, err := w.worktree()
	if err != nil {
		return syncTarget{}, false, err
	}
	rows, err := loadBranchRows(ctx, path)
	if err != nil {
		return syncTarget{}, false, err
	}
	current, ok := checkedOutBranch(rows)
	if !ok {
		w.onLoop(func() { w.app.Flash().Warn("Detached HEAD: check a branch out first") })

		return syncTarget{}, false, nil
	}
	if current.Upstream != "" {
		return splitUpstream(current.Name, current.Upstream)
	}
	options := remoteBranchOptions(rows)
	if len(options) == 0 {
		w.onLoop(func() { w.app.Flash().Warn("No remote branches to track") })

		return syncTarget{}, false, nil
	}
	index, picked := w.choose("Set upstream", options)
	if !picked {
		return syncTarget{}, false, nil
	}
	if _, err := ops.SetUpstream(ctx, current.Name, options[index]); err != nil {
		return syncTarget{}, false, err
	}

	return splitUpstream(current.Name, options[index])
}

func checkedOutBranch(rows []dao.BranchRow) (dao.BranchRow, bool) {
	for _, row := range rows {
		if row.Section == dao.BranchSectionLocal && row.Head {
			return row, true
		}
	}

	return dao.BranchRow{}, false
}

func splitUpstream(local, upstream string) (syncTarget, bool, error) {
	remote, branch, found := strings.Cut(upstream, "/")
	if !found {
		return syncTarget{}, false, fmt.Errorf("upstream %q: no remote named", upstream)
	}

	return syncTarget{branch: local, remote: remote, upstream: branch}, true, nil
}

func remoteBranchOptions(rows []dao.BranchRow) []string {
	options := make([]string, 0, len(rows))
	for _, row := range rows {
		if row.Section == dao.BranchSectionRemote {
			options = append(options, row.Name)
		}
	}

	return options
}
