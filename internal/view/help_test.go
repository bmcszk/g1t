// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view_test

import (
	"context"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal"
	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/resource"
	"github.com/bmcszk/g1t/internal/ui"
	"github.com/bmcszk/g1t/internal/view"
)

func TestHelp(t *testing.T) {
	ctx := makeCtx(t)

	app := ctx.Value(internal.KeyApp).(*view.App)
	po := view.NewScreenDump("screendump")
	require.NoError(t, po.Init(ctx))
	app.Content.Push(po)

	v := view.NewHelp(app)

	require.NoError(t, v.Init(ctx))
	// 15 rows: 13 reviewed GENERAL entries, the Undo and Redo pair this wave binds app-wide, and the table keys
	// routed under the view column.
	assert.Equal(t, 16, v.GetRowCount())
	assert.Equal(t, 8, v.GetColumnCount())
	// The first menu row names the screen dump view's first hint.
	assert.NotEmpty(t, strings.TrimSpace(v.GetCell(1, 1).Text))
}

func makeCtx(t testing.TB) context.Context {
	t.Helper()
	cfg := config.NewConfig()

	return context.WithValue(context.Background(), internal.KeyApp, view.NewApp(cfg))
}

func TestHelp_MarksTheBindingsThatDestroyWork(t *testing.T) {
	// given
	ctx := makeCtx(t)
	app := ctx.Value(internal.KeyApp).(*view.App)
	v := view.NewStatus("git/status")
	require.NoError(t, v.Init(ctx))
	app.Content.Push(v)
	h := view.NewHelp(app)
	require.NoError(t, h.Init(ctx))

	// when
	vv := helpColumn(t, h, 0)

	// then
	assert.Equal(t, "! Discard", vv["<d>"])
}

func helpColumn(t *testing.T, h *view.Help, col int) map[string]string {
	t.Helper()
	vv := make(map[string]string)
	for row := 1; row < h.GetRowCount(); row++ {
		key, desc := h.GetCell(row, col), h.GetCell(row, col+1)
		if key == nil || desc == nil {
			continue
		}
		mnemonic := strings.TrimSpace(key.Text)
		if mnemonic == "" {
			continue
		}
		vv[mnemonic] = strings.TrimSpace(desc.Text)
	}

	return vv
}

func TestHelp_OnlyTheDestructiveGitKeysAreMarkedDangerous(t *testing.T) {
	// given
	ctx := makeCtx(t)
	uu := map[string]struct {
		gvr  resource.GVR
		want []string
	}{
		"commits":         {gvr: "git/commits"},
		"diff":            {gvr: "git/diff"},
		"status":          {gvr: "git/status", want: []string{"d"}},
		"branches":        {gvr: "git/branches", want: []string{"d"}},
		"remotes":         {gvr: "git/remotes"},
		"remote-branches": {gvr: "git/remote-branches"},
		"worktrees":       {gvr: "git/worktrees", want: []string{"d", "p"}},
		"tags":            {gvr: "git/tags", want: []string{"d"}},
		"stashes":         {gvr: "git/stashes", want: []string{"d"}},
		"reflog":          {gvr: "git/reflog", want: []string{"r"}},
		"tree":            {gvr: "git/tree"},
		"blob":            {gvr: "git/blob"},
		"blame":           {gvr: "git/blame"},
	}

	for name, u := range uu {
		t.Run(name, func(t *testing.T) {
			// when
			got := dangerousKeys(t, initGitView(t, ctx, u.gvr))

			// then
			assert.Equal(t, u.want, got)
		})
	}
}

var gitViews = map[resource.GVR]func(resource.GVR) view.ResourceViewer{
	"git/commits":         view.NewCommits,
	"git/diff":            view.NewDiff,
	"git/status":          view.NewStatus,
	"git/branches":        view.NewBranches,
	"git/remotes":         view.NewRemotes,
	"git/remote-branches": view.NewRemoteBranches,
	"git/tags":            view.NewTags,
	"git/stashes":         view.NewStashes,
	"git/reflog":          view.NewReflog,
	"git/tree":            view.NewTree,
	"git/blob":            view.NewBlob,
	"git/blame":           view.NewBlame,
	"git/worktrees":       view.NewWorktrees,
}

func initGitView(t *testing.T, ctx context.Context, gvr resource.GVR) view.ResourceViewer {
	t.Helper()
	v, ok := probeGitView(gvr)
	require.True(t, ok, "no git view wired for %s", gvr)
	require.NoError(t, v.Init(ctx))

	return v
}

// probeGitView builds the view its row reads hints from. The diff row is probed on a worktree diff because the staging
// keys only hint where they apply, and a bare Init leaves the view on a commit diff.
func probeGitView(gvr resource.GVR) (view.ResourceViewer, bool) {
	if gvr == "git/diff" {
		return view.NewWorktreeDiff(gvr, "a.txt"), true
	}
	build, ok := gitViews[gvr]
	if !ok {
		return nil, false
	}

	return build(gvr), true
}

func dangerousKeys(t *testing.T, v view.ResourceViewer) []string {
	t.Helper()
	var kk []string
	for _, h := range v.Hints() {
		if h.Dangerous {
			kk = append(kk, h.Mnemonic)
		}
	}

	return kk
}

func TestHelp_HintsCoverEveryGitViewBinding(t *testing.T) {
	// given
	ctx := makeCtx(t)
	uu := map[resource.GVR][]tcell.Key{
		"git/commits":         {ui.KeyZ, ui.KeyT, ui.KeyE, ui.KeyI, tcell.KeyEnter},
		"git/diff":            {tcell.KeyLeft, tcell.KeyRight, ui.KeyLeftBracket, ui.KeyRightBracket, ui.KeyW, ui.KeyShiftW, ui.KeyT, ui.KeyS, ui.KeyX, ui.KeyL},
		"git/status":          {ui.KeySpace, ui.KeyU, ui.KeyA, ui.KeyD, ui.KeyC, ui.KeyShiftA, ui.KeyS, tcell.KeyEnter},
		"git/branches":        {ui.KeySpace, ui.KeyN, ui.KeyD, ui.KeyShiftR, ui.KeyU, tcell.KeyEnter},
		"git/remotes":         {ui.KeyF, ui.KeyP, ui.KeyShiftF, tcell.KeyEnter, ui.KeyX},
		"git/remote-branches": {ui.KeySpace, ui.KeyF, ui.KeyShiftF, ui.KeyU, tcell.KeyEnter, ui.KeyX},
		"git/tags":            {ui.KeySpace, ui.KeyN, ui.KeyD, ui.KeyP, tcell.KeyEnter},
		"git/stashes":         {ui.KeySpace, ui.KeyG, ui.KeyD, ui.KeyN, tcell.KeyEnter},
		"git/reflog":          {ui.KeySpace, ui.KeyR, tcell.KeyEnter},
		"git/tree":            {tcell.KeyEnter},
		"git/blob":            {tcell.KeyEnter, ui.KeyX, ui.KeyL},
		"git/blame":           {tcell.KeyEnter},
		"git/worktrees":       {tcell.KeyEnter, ui.KeyA, ui.KeyD, ui.KeyP},
	}

	require.Len(t, uu, len(gitViews), "every git view needs a row in this gate")

	for gvr, kk := range uu {
		t.Run(string(gvr), func(t *testing.T) {
			// when
			got := hintMnemonics(t, initGitView(t, ctx, gvr))

			// then
			for _, k := range kk {
				assert.Contains(t, got, tcell.KeyNames[k], "%s binds %q but does not hint it", gvr, tcell.KeyNames[k])
			}
		})
	}
}

func hintMnemonics(t *testing.T, v view.ResourceViewer) []string {
	t.Helper()
	kk := make([]string, 0, len(v.Hints()))
	for _, h := range v.Hints() {
		kk = append(kk, h.Mnemonic)
	}

	return kk
}

func TestHelp_ListsTheGlobalKeysEveryGitViewKeeps(t *testing.T) {
	// given
	h := openGitHelp(t, "git/commits")

	// when
	general := helpColumn(t, h, 2)

	// then
	assert.Equal(t, map[string]string{
		"<?>":       "Help",
		"<ctrl-a>":  "Aliases",
		"<:cmd>":    "Command mode",
		"</term>":   "Filter mode",
		"<esc>":     "Back/Clear",
		"<q>":       "Back",
		"<tab>":     "Field Next",
		"<backtab>": "Field Previous",
		"<ctrl-r>":  "Redraw",
		"<ctrl-u>":  "Clear Filter",
		"<ctrl-e>":  "Toggle Header",
		"<ctrl-g>":  "Toggle Crumbs",
		"<z>":       "Undo",
		"<shift-z>": "Redo",
		"<:q>":      "Quit",
	}, general)
}

func TestHelp_ListsTheNavigationKeysTheGitTablesAnswer(t *testing.T) {
	// given
	h := openGitHelp(t, "git/commits")

	// when
	nav := helpColumn(t, h, 4)

	// then
	assert.Equal(t, map[string]string{
		"<up>":     "Up",
		"<down>":   "Down",
		"<ctrl-b>": "Page Up",
		"<ctrl-f>": "Page Down",
		"<home>":   "Goto Top",
		"<end>":    "Goto Bottom",
		"<[>":      "History Back",
		"<]>":      "History Forward",
		"<->":      "Last View",
	}, nav)
}

func openGitHelp(t *testing.T, gvr resource.GVR) *view.Help {
	t.Helper()
	ctx := makeCtx(t)
	app := ctx.Value(internal.KeyApp).(*view.App)
	v := initGitView(t, ctx, gvr)
	app.Content.Push(v)
	h := view.NewHelp(app)
	require.NoError(t, h.Init(ctx))

	return h
}

func TestHelp_ShowsTheTableKeysInTheViewColumn(t *testing.T) {
	// given
	h := openGitHelp(t, "git/commits")

	// when
	res := helpColumn(t, h, 0)

	// then
	assert.Equal(t, "Mark", res["<space>"])
	assert.Equal(t, "Mark Range", res["<ctrl-space>"])
	assert.Equal(t, "Marks Clear", res["<ctrl-\\>"])
	assert.Equal(t, "Save", res["<ctrl-s>"])
	assert.Equal(t, "Select Previous Column", res["<shift-left>"])
	assert.Equal(t, "Select Next Column", res["<shift-right>"])
}

func TestHelp_DoesNotRepeatAKeyTheViewRebound(t *testing.T) {
	// given
	h := openGitHelp(t, "git/status")

	// when
	space := helpKeyCount(t, h, 0, "<space>")

	// then
	assert.Equal(t, 1, space)
	assert.Equal(t, "Stage/Unstage", helpColumn(t, h, 0)["<space>"])
}

func helpKeyCount(t *testing.T, h *view.Help, col int, mnemonic string) int {
	t.Helper()
	var n int
	for row := 1; row < h.GetRowCount(); row++ {
		key := h.GetCell(row, col)
		if key != nil && strings.TrimSpace(key.Text) == mnemonic {
			n++
		}
	}

	return n
}

func TestHelp_ListsTheHotKeysBoundInTheView(t *testing.T) {
	// given
	ctx := makeCtx(t)
	app := ctx.Value(internal.KeyApp).(*view.App)
	v := initGitView(t, ctx, "git/commits")
	app.Content.Push(v)
	v.Actions().Add(tcell.KeyF5, ui.NewKeyActionWithOpts("View Status", nil, ui.ActionOpts{Shared: true, HotKey: true}))
	h := view.NewHelp(app)
	require.NoError(t, h.Init(ctx))

	// when
	hot := helpColumn(t, h, 6)

	// then
	assert.Equal(t, "View Status", hot["<f5>"])
	assert.NotContains(t, hot, "View Commit")
}

func TestHelp_TitleTakesItsColorFromTheSkin(t *testing.T) {
	// given
	ctx := makeCtx(t)
	a := ctx.Value(internal.KeyApp).(*view.App)
	v := view.NewStatus("git/status")
	require.NoError(t, v.Init(ctx))
	a.Content.Push(v)
	h := view.NewHelp(a)
	require.NoError(t, h.Init(ctx))
	a.Styles.G1t.Help.SectionColor = "#ff0000"

	// when
	h.StylesChanged(a.Styles)

	// then
	title := h.GetTitle()
	assert.Contains(t, title, "#ff0000")
	assert.NotContains(t, title, "aqua")
}
