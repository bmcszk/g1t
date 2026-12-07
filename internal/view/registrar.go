// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import "github.com/bmcszk/g1t/internal/resource"

func loadCustomViewers() MetaViewers {
	m := make(MetaViewers, 20)
	gitViewers(m)
	miscViewers(m)

	return m
}

func gitViewers(vv MetaViewers) {
	vv[commitCmd] = MetaViewer{
		viewerFn: NewCommits,
		enterFn:  enterCommitDiff,
	}
	vv[diffCmd] = MetaViewer{
		viewerFn: NewDiff,
	}
	vv[statusCmd] = MetaViewer{
		viewerFn: NewStatus,
	}
	vv[branchesCmd] = MetaViewer{
		viewerFn: NewBranches,
	}
	vv[remotesCmd] = MetaViewer{
		viewerFn: NewRemotes,
	}
	vv[remoteBranchesCmd] = MetaViewer{
		viewerFn: NewRemoteBranches,
	}
	vv[tagsCmd] = MetaViewer{
		viewerFn: NewTags,
	}
	vv[stashesCmd] = MetaViewer{
		viewerFn: NewStashes,
	}
	vv[reflogCmd] = MetaViewer{
		viewerFn: NewReflog,
	}
	vv[treeCmd] = MetaViewer{
		viewerFn: NewTree,
	}
	vv[blobCmd] = MetaViewer{
		viewerFn: NewBlob,
	}
	vv[blameCmd] = MetaViewer{
		viewerFn: NewBlame,
	}
	vv[worktreesCmd] = MetaViewer{
		viewerFn: NewWorktrees,
	}
}

func miscViewers(vv MetaViewers) {
	vv[aliasCmd] = MetaViewer{
		viewerFn: NewAlias,
	}
	vv[dirCmd] = MetaViewer{
		viewerFn: func(gvr resource.GVR) ResourceViewer { return NewDir(string(gvr)) },
	}
	vv[helpCmdName] = MetaViewer{
		viewerFn: func(resource.GVR) ResourceViewer { return nil },
	}
	vv[screenDumpCmd] = MetaViewer{
		viewerFn: NewScreenDump,
	}
	vv[pulseCmd] = MetaViewer{
		viewerFn: NewPulse,
	}
}
