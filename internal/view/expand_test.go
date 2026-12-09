// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/ui"
)

func TestShowRowText_OpensAWrappedDetailsTitledAfterTheRow(t *testing.T) {
	// given
	a := newViewApp(t)

	// when
	showRowText(a, branchesCmd, "dev", []string{"first full line", "second full line"})

	// then
	d, ok := a.Content.Current().(*Details)
	require.True(t, ok, "the affordance opens a details popup")
	assert.Equal(t, "git/branches", d.Name())
	assert.Equal(t, "dev", d.subject)
	assert.Equal(t, "first full line\nsecond full line", expandText(d).GetText(true))
}

func TestShowRowText_CarriesNoWriteKeys(t *testing.T) {
	// given
	a := newViewApp(t)

	// when
	showRowText(a, branchesCmd, "dev", []string{"a line"})
	d, ok := a.Content.Current().(*Details)
	require.True(t, ok)

	// then
	for _, key := range []tcell.Key{ui.KeyD, ui.KeyN, ui.KeySpace, ui.KeyA} {
		action, bound := d.Actions().Get(key)
		assert.False(t, bound || action.Opts.Dangerous, "a read-only popup must not offer %v", key)
	}
}

func TestExpand_PerViewAffordanceOpensTheFullRow(t *testing.T) {
	// given
	dir, _ := buildRefsRepo(t)
	t.Chdir(dir)
	uu := map[string]struct {
		gvr     resource.GVR
		key     tcell.Key
		subject string
		want    []string
	}{
		"branches": {
			gvr:     branchesCmd,
			key:     tcell.KeyEnter,
			subject: "dev",
			want:    []string{"dev", "local"},
		},
		"remotes": {
			gvr:     remotesCmd,
			key:     ui.KeyX,
			subject: "origin",
			want:    []string{"origin", "branch  main", "branch  topic"},
		},
	}

	for name, u := range uu {
		t.Run(name, func(t *testing.T) {
			a := newViewApp(t)
			v := launchGitViewerIn(t, a, u.gvr)
			selectGitRowByText(t, v, u.subject)

			// when
			pressKey(t, v.GetTable().Actions(), u.key)

			// then
			d, ok := a.Content.Current().(*Details)
			require.Truef(t, ok, "%s must open the full row in a popup", name)
			body := expandText(d).GetText(true)
			for _, want := range u.want {
				assert.Contains(t, body, want, "%s popup shows the full row", name)
			}
		})
	}
}

func TestExpand_TagsStashesAndReflogOpenTheFullRow(t *testing.T) {
	// given
	dir, _ := buildTagRepo(t)
	t.Chdir(dir)
	stashRepo := buildStashRepo(t)

	t.Run("tags", func(t *testing.T) {
		t.Chdir(dir)
		a := newViewApp(t)
		v := launchTagsIn(t, a)
		selectGitRow(t, v, 0, "v1.0.0")

		// when
		pressKey(t, v.GetTable().Actions(), tcell.KeyEnter)

		// then
		d, ok := a.Content.Current().(*Details)
		require.True(t, ok, "tags must open the full row in a popup")
		assert.Contains(t, expandText(d).GetText(true), "v1.0.0")
		assert.Contains(t, expandText(d).GetText(true), "annotated")
	})

	t.Run("stashes", func(t *testing.T) {
		t.Chdir(stashRepo)
		a := newViewApp(t)
		v := launchStashesIn(t, a)
		v.GetTable().Select(1, 0)

		// when
		pressKey(t, v.GetTable().Actions(), tcell.KeyEnter)

		// then
		d, ok := a.Content.Current().(*Details)
		require.True(t, ok, "stashes must open the full row in a popup")
		assert.Contains(t, expandText(d).GetText(true), "On main: wip")
	})

	t.Run("reflog", func(t *testing.T) {
		t.Chdir(stashRepo)
		a := newViewApp(t)
		v := launchReflogIn(t, a)
		v.GetTable().Select(1, 0)

		// when
		pressKey(t, v.GetTable().Actions(), tcell.KeyEnter)

		// then
		d, ok := a.Content.Current().(*Details)
		require.True(t, ok, "reflog must open the full row in a popup")
		assert.Contains(t, expandText(d).GetText(true), "HEAD@{0}")
	})
}

func TestExpand_DiffAndBlobBindXToTheFullLine(t *testing.T) {
	// given
	f := buildDiffRepo(t)
	t.Chdir(f.dir)

	// when a patch line is focused and x is pressed
	t.Run("diff", func(t *testing.T) {
		a := newViewApp(t)
		v := newDiff(t)
		v.showCommit(f.second)
		require.NoError(t, a.inject(v, false))
		v.GetTable().Select(1, 0)

		pressKey(t, v.GetTable().Actions(), ui.KeyX)

		// then
		d, ok := a.Content.Current().(*Details)
		require.True(t, ok, "x on a patch line opens the full line")
		assert.Equal(t, "git/diff", d.Name())
		assert.Equal(t, secondMessage, strings.TrimSpace(expandText(d).GetText(true)))
	})

	t.Run("blob", func(t *testing.T) {
		dir := buildTreeRepo(t)
		t.Chdir(dir)
		a := newViewApp(t)
		v, ok := NewBlob(blobCmd).(*Blob)
		require.True(t, ok)
		v.SetInstance("HEAD:src/main.go")
		require.NoError(t, a.inject(v, true))
		v.GetTable().Select(1, 0)

		pressKey(t, v.GetTable().Actions(), ui.KeyX)

		// then
		d, ok := a.Content.Current().(*Details)
		require.True(t, ok, "x on a blob line opens the full line")
		assert.Equal(t, "git/blob", d.Name())
		assert.Contains(t, expandText(d).GetText(true), "package main")
	})
}

func TestExpand_ThePopupReadsTheRowNotTheClippedCell(t *testing.T) {
	// given a blob line wider than the drawn viewport, so the table cut its own cell before the key is pressed
	dir := buildTreeRepo(t)
	writeFile(t, dir, "src/long.go", "package main\n\nvar s = \""+strings.Repeat("x", 300)+"\"\n")
	runGit(t, dir, "add", "src/long.go")
	runGit(t, dir, "commit", "-q", "-m", "a long line")
	t.Chdir(dir)
	a := newViewApp(t)
	v, ok := NewBlob(blobCmd).(*Blob)
	require.True(t, ok)
	v.SetInstance("HEAD:src/long.go")
	require.NoError(t, a.inject(v, true))
	table := v.GetTable()
	table.SetRect(0, 0, narrowWidth, fixtureHeight)
	drawTable(t, table, narrowWidth)
	require.True(t, strings.HasSuffix(table.GetCell(3, 1).Text, ellipsisMark), "the drawn cell is cut")

	// when
	table.Select(3, 0)
	pressKey(t, table.Actions(), ui.KeyX)

	// then the popup holds the whole line, not the cut cell the draw left behind
	d, ok := a.Content.Current().(*Details)
	require.True(t, ok)
	assert.Contains(t, expandText(d).GetText(true), strings.Repeat("x", 300))
}

func TestExpand_BranchesPopupAddsTheUpstreamWalk(t *testing.T) {
	// given
	dir, _ := buildRefsRepo(t)
	runGit(t, dir, "commit", "-q", "--allow-empty", "-m", "ahead of the upstream")
	t.Chdir(dir)
	a := newViewApp(t)
	v := launchGitViewerIn(t, a, branchesCmd)
	selectGitRowByText(t, v, "main")

	// when
	pressKey(t, v.GetTable().Actions(), tcell.KeyEnter)

	// then
	d, ok := a.Content.Current().(*Details)
	require.True(t, ok)
	assert.Contains(t, expandText(d).GetText(true), "origin/main")
	assert.Contains(t, expandText(d).GetText(true), "ahead 1")
}

// ----------------------------------------------------------------------------
// Helpers...

// gitViewerCtors builds the view each git address names; the cast pins the concrete view the tests drive.
var gitViewerCtors = map[resource.GVR]func(t *testing.T, gvr resource.GVR) ResourceViewer{
	commitCmd: func(t *testing.T, gvr resource.GVR) ResourceViewer {
		v, ok := NewCommits(gvr).(*Commits)
		require.True(t, ok)

		return v
	},
	statusCmd: func(t *testing.T, gvr resource.GVR) ResourceViewer {
		v, ok := NewStatus(gvr).(*Status)
		require.True(t, ok)

		return v
	},
	treeCmd: func(t *testing.T, gvr resource.GVR) ResourceViewer {
		v, ok := NewTree(gvr).(*Tree)
		require.True(t, ok)

		return v
	},
	tagsCmd: func(t *testing.T, gvr resource.GVR) ResourceViewer {
		v, ok := NewTags(gvr).(*Tags)
		require.True(t, ok)

		return v
	},
	stashesCmd: func(t *testing.T, gvr resource.GVR) ResourceViewer {
		v, ok := NewStashes(gvr).(*Stashes)
		require.True(t, ok)

		return v
	},
	reflogCmd: func(t *testing.T, gvr resource.GVR) ResourceViewer {
		v, ok := NewReflog(gvr).(*Reflog)
		require.True(t, ok)

		return v
	},
	diffCmd: func(t *testing.T, gvr resource.GVR) ResourceViewer {
		v, ok := NewDiff(gvr).(*Diff)
		require.True(t, ok)

		return v
	},
	blobCmd: func(t *testing.T, gvr resource.GVR) ResourceViewer {
		v, ok := NewBlob(gvr).(*Blob)
		require.True(t, ok)

		return v
	},
	branchesCmd: func(t *testing.T, gvr resource.GVR) ResourceViewer {
		v, ok := NewBranches(gvr).(*Branches)
		require.True(t, ok)

		return v
	},
	remotesCmd: func(t *testing.T, gvr resource.GVR) ResourceViewer {
		v, ok := NewRemotes(gvr).(*Remotes)
		require.True(t, ok)

		return v
	},
}

func launchGitViewerIn(t *testing.T, a *App, gvr resource.GVR) ResourceViewer {
	t.Helper()
	ctor, ok := gitViewerCtors[gvr]
	if !ok {
		require.FailNowf(t, "no expandable view", "gvr %s", gvr)
	}
	v := ctor(t, gvr)
	require.NoError(t, a.inject(v, true))

	return v
}

// expandText is the text area of a details popup, which is the one item the popup holds.
func expandText(d *Details) *tview.TextView {
	item, ok := d.GetItem(0).(*tview.TextView)
	if !ok {
		return nil
	}

	return item
}

func selectGitRowByText(t *testing.T, v ResourceViewer, text string) {
	t.Helper()
	table := v.GetTable()
	for row := 1; row < table.GetRowCount(); row++ {
		id, ok := table.GetRowID(row)
		if !ok || !strings.Contains(id, text) {
			continue
		}
		table.Select(row, 0)

		return
	}
	require.FailNowf(t, "row not found", "text %q", text)
}

func launchTagsIn(t *testing.T, a *App) *Tags {
	t.Helper()
	v, ok := NewTags(tagsCmd).(*Tags)
	require.True(t, ok)
	require.NoError(t, a.inject(v, true))

	return v
}

func launchStashesIn(t *testing.T, a *App) *Stashes {
	t.Helper()
	v, ok := NewStashes(stashesCmd).(*Stashes)
	require.True(t, ok)
	require.NoError(t, a.inject(v, true))

	return v
}

func launchReflogIn(t *testing.T, a *App) *Reflog {
	t.Helper()
	v, ok := NewReflog(reflogCmd).(*Reflog)
	require.True(t, ok)
	require.NoError(t, a.inject(v, true))

	return v
}

func TestExpand_EveryAffordanceSaysFullInItsHint(t *testing.T) {
	// given
	dir, _ := buildRefsRepo(t)
	t.Chdir(dir)
	uu := map[resource.GVR]tcell.Key{
		commitCmd:   tcell.KeyEnter,
		statusCmd:   tcell.KeyEnter,
		treeCmd:     tcell.KeyEnter,
		branchesCmd: tcell.KeyEnter,
		remotesCmd:  ui.KeyX,
		tagsCmd:     tcell.KeyEnter,
		stashesCmd:  tcell.KeyEnter,
		reflogCmd:   tcell.KeyEnter,
		diffCmd:     ui.KeyX,
		blobCmd:     ui.KeyX,
	}

	for gvr, key := range uu {
		t.Run(string(gvr), func(t *testing.T) {
			v := launchGitViewerIn(t, newViewApp(t), gvr)

			// when
			hint, ok := hintFor(v, key)

			// then
			require.Truef(t, ok, "%s must hint its expand key %v", gvr, key)
			assert.Containsf(t, strings.ToLower(hint), "full", "%s hint %q must say the content is shown in full", gvr, hint)
		})
	}
}

func TestExpand_TheHelpKeySetStaysHonest(t *testing.T) {
	// given the popup views rebind Enter away from the inherited Filter
	dir, _ := buildRefsRepo(t)
	t.Chdir(dir)

	// when
	v := launchGitViewerIn(t, newViewApp(t), branchesCmd)

	// then
	action, bound := v.GetTable().Actions().Get(tcell.KeyEnter)
	require.True(t, bound)
	assert.NotEqual(t, "Filter", action.Description, "Enter is the expand affordance here, not the filter")
}

func hintFor(v ResourceViewer, key tcell.Key) (string, bool) {
	for _, h := range v.Hints() {
		if h.Mnemonic == tcell.KeyNames[key] {
			return h.Description, true
		}
	}

	return "", false
}
