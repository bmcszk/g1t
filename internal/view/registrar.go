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
	vv[tagsCmd] = MetaViewer{
		viewerFn: NewTags,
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
