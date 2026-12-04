// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

func loadCustomViewers() MetaViewers {
	m := make(MetaViewers, 10)
	miscViewers(m)

	return m
}

func miscViewers(vv MetaViewers) {
	vv[aliasCmd] = MetaViewer{
		viewerFn: NewAlias,
	}
	vv[dirCmd] = MetaViewer{
		viewerFn: NewDir,
	}
	vv[helpCmdName] = MetaViewer{
		viewerFn: func(string) ResourceViewer { return nil },
	}
	vv[screenDumpCmd] = MetaViewer{
		viewerFn: NewScreenDump,
	}
	vv[pulseCmd] = MetaViewer{
		viewerFn: NewPulse,
	}
}
