// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view_test

import (
	"context"
	"path/filepath"
	"slices"
	"sort"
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
	// 15 rows: 13 reviewed GENERAL entries and the Undo and Redo pair this wave binds app-wide, more than any other
	// column holds. 5 columns: the view's own keys, the keys every table answers, GENERAL, NAVIGATION, the hotkeys.
	assert.Equal(t, 16, v.GetRowCount())
	assert.Equal(t, 10, v.GetColumnCount())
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
	assert.Equal(t, "! Discard", vv["<shift-d>"])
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
		"commits":         {gvr: "git/commits", want: []string{"Shift-D", "Shift-F", "Shift-G", "Shift-H"}},
		"diff":            {gvr: "git/diff"},
		"status":          {gvr: "git/status", want: []string{"Shift-D", "Shift-E"}},
		"branches":        {gvr: "git/branches", want: []string{"Shift-D"}},
		"remotes":         {gvr: "git/remotes", want: []string{"Shift-D", "Shift-E"}},
		"remote-branches": {gvr: "git/remote-branches", want: []string{"Shift-D"}},
		"worktrees":       {gvr: "git/worktrees", want: []string{"Shift-D", "Shift-E"}},
		"tags":            {gvr: "git/tags", want: []string{"Shift-D"}},
		"stashes":         {gvr: "git/stashes", want: []string{"Shift-D"}},
		"reflog":          {gvr: "git/reflog", want: []string{"Shift-D"}},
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

// TestHelp_ShippedPluginsStayOutOfTheDangerRegion pins the collision fix: a plugin bound inside the Shift-D … Shift-H
// region loses its key to the built-in destructive action and the session warns that the plugin file failed to load, so
// the shipped examples stay outside that region.
func TestHelp_ShippedPluginsStayOutOfTheDangerRegion(t *testing.T) {
	// given every shipped plugin example
	paths, err := filepath.Glob("../../plugins/*.yaml")
	require.NoError(t, err)
	require.NotEmpty(t, paths)

	for _, path := range paths {
		plugins := config.NewPlugins()
		require.NoError(t, plugins.Load(path, false), path)

		// when
		for name, p := range plugins.Plugins {
			// then
			assert.Falsef(t, inDangerRegion(p.ShortCut), "%s: %s binds %s inside the danger region", path, name, p.ShortCut)
		}
	}
}

// inDangerRegion reports whether a shortcut falls in the Shift-D … Shift-H keys that destroy work.
func inDangerRegion(shortCut string) bool {
	const prefix = "Shift-"
	if len(shortCut) != len(prefix)+1 || !strings.HasPrefix(shortCut, prefix) {
		return false
	}
	letter := shortCut[len(prefix)]

	return letter >= 'D' && letter <= 'H'
}

// TestHelp_EveryDestructiveBindingIsAShiftKeyInOneCluster pins the owner rule on every git view: a key that destroys
// work carries a Shift or Ctrl modifier, a view's destructive keys live inside the one shared danger band, that band is
// the same region in every view, and it is grouped together at the end of the menu/hint order. A new destructive
// binding therefore cannot land on a bare letter, cannot scatter, and cannot hide among the clean keys.
func TestHelp_EveryDestructiveBindingIsAShiftKeyInOneCluster(t *testing.T) {
	// given one session holding every git view
	ctx := makeCtx(t)

	for gvr := range gitViews {
		t.Run(string(gvr), func(t *testing.T) {
			// when
			v := initGitView(t, ctx, gvr)
			kk := dangerousKeyCodes(t, v)

			// then
			requireDangerCluster(t, gvr, kk)
			requireDangerHintsGrouped(t, gvr, v, len(kk))
		})
	}
}

// dangerousKeyCodes lists the keys bound to a destructive action of the view, ascending.
func dangerousKeyCodes(t *testing.T, v view.ResourceViewer) []tcell.Key {
	t.Helper()
	var kk []tcell.Key
	v.Actions().Range(func(k tcell.Key, a ui.KeyAction) {
		if a.Opts.Dangerous && !a.Opts.Shared && !a.Opts.Plugin {
			kk = append(kk, k)
		}
	})
	slices.Sort(kk)

	return kk
}

// requireDangerCluster refuses a destructive key outside the Shift/Ctrl bands, a cluster that starts anywhere but
// Shift-D, and a destructive key outside the danger band that ends at Shift-H. The band, not an unbroken run, is the
// bound: the commits view freed Shift-E when the rebase alias was dropped and no destructive action took it back, so
// the run there has exactly one hole by design. The band is the same Shift-D … Shift-H region a plugin may not bind in.
func requireDangerCluster(t *testing.T, gvr resource.GVR, kk []tcell.Key) {
	t.Helper()
	if len(kk) == 0 {
		return
	}
	for _, k := range kk {
		shifted := k >= ui.KeyShiftA && k <= ui.KeyShiftZ
		controlled := k >= ui.KeyCtrlSpace && k <= ui.KeyCtrlBackslash
		if !shifted && !controlled {
			t.Fatalf("%s binds a destructive action to <%s>: it needs a Shift or Ctrl modifier", gvr, tcell.KeyNames[k])
		}
	}
	if kk[0] != ui.KeyShiftD {
		t.Fatalf("%s starts its destructive cluster at <%s>, want <Shift-D>", gvr, tcell.KeyNames[kk[0]])
	}
	if last := kk[len(kk)-1]; last > ui.KeyShiftH {
		t.Fatalf("%s binds a destructive action to <%s>: the danger band ends at <Shift-H>",
			gvr, tcell.KeyNames[last])
	}
}

// requireDangerHintsGrouped refuses a listing where a clean key sits between two destructive ones, or where the group
// is listed out of key order, which is what the menu and the help view column both draw.
func requireDangerHintsGrouped(t *testing.T, gvr resource.GVR, v view.ResourceViewer, want int) {
	t.Helper()
	hh := v.Hints()
	sort.Sort(hh)
	first := len(hh)
	for i, h := range hh {
		if h.Dangerous {
			first = i

			break
		}
	}
	if got := len(hh) - first; got != want {
		t.Fatalf("%s lists %d destructive hints, %d bound: the group is split", gvr, got, want)
	}
	for i := first + 1; i < len(hh); i++ {
		if hh[i].Mnemonic < hh[i-1].Mnemonic {
			t.Fatalf("%s lists its destructive cluster out of order: <%s> before <%s>",
				gvr, hh[i-1].Mnemonic, hh[i].Mnemonic)
		}
	}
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
		"git/commits":         {ui.KeyZ, ui.KeyT, ui.KeyShiftD, ui.KeyShiftF, ui.KeyShiftG, ui.KeyShiftH, ui.KeyShiftC, ui.KeyShiftV, ui.KeyP, ui.KeyShiftP, tcell.KeyEnter},
		"git/diff":            {tcell.KeyLeft, tcell.KeyRight, ui.KeyLeftBracket, ui.KeyRightBracket, ui.KeyW, ui.KeyShiftW, ui.KeyT, ui.KeyS, ui.KeyX, ui.KeyL},
		"git/status":          {ui.KeySpace, ui.KeyU, ui.KeyA, ui.KeyC, ui.KeyP, ui.KeyShiftP, ui.KeyS, ui.KeyR, ui.KeyShiftR, ui.KeyM, tcell.KeyEnter, ui.KeyShiftD, ui.KeyShiftE},
		"git/branches":        {ui.KeySpace, ui.KeyN, ui.KeyShiftN, ui.KeyP, ui.KeyShiftP, ui.KeyShiftD, ui.KeyShiftR, ui.KeyU, ui.KeyShiftM, tcell.KeyEnter},
		"git/remotes":         {ui.KeyA, ui.KeyE, ui.KeyF, ui.KeyP, ui.KeyShiftD, ui.KeyShiftE, tcell.KeyEnter, ui.KeyX},
		"git/remote-branches": {ui.KeySpace, ui.KeyF, ui.KeyP, ui.KeyShiftP, ui.KeyShiftD, ui.KeyU, tcell.KeyEnter, ui.KeyX},
		"git/tags":            {ui.KeySpace, ui.KeyN, ui.KeyShiftD, ui.KeyP, tcell.KeyEnter},
		"git/stashes":         {ui.KeySpace, ui.KeyG, ui.KeyShiftD, ui.KeyN, tcell.KeyEnter},
		"git/reflog":          {ui.KeySpace, ui.KeyShiftD, tcell.KeyEnter},
		"git/tree":            {tcell.KeyEnter},
		"git/blob":            {tcell.KeyEnter, ui.KeyX, ui.KeyL},
		"git/blame":           {tcell.KeyEnter},
		"git/worktrees":       {tcell.KeyEnter, ui.KeyA, ui.KeyShiftD, ui.KeyShiftE},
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

// TestHelp_ListsEachGitViewHintsInTaskOrder pins the order the menu column and the Help view column draw: the keys
// of one task sit together, the blocks follow the view's own task order, the chrome hints the table binds trail them, and
// the danger cluster still ends the listing. Alphabetical-by-description sort scattered these keys (the status stage
// family came out as Stage All / Stage/Unstage / Stash four rows apart); the keys themselves are untouched.
func TestHelp_ListsEachGitViewHintsInTaskOrder(t *testing.T) {
	// given every view whose keys carry a task rank
	ctx := makeCtx(t)
	ww := map[resource.GVR][]string{
		"git/commits": {
			tcell.KeyNames[tcell.KeyEnter], tcell.KeyNames[ui.KeyT],
			tcell.KeyNames[ui.KeyShiftC], tcell.KeyNames[ui.KeyShiftV],
			tcell.KeyNames[ui.KeyP], tcell.KeyNames[ui.KeyShiftP],
			tcell.KeyNames[ui.KeyZ],
			tcell.KeyNames[ui.KeyHelp],
			tcell.KeyNames[ui.KeyShiftD], tcell.KeyNames[ui.KeyShiftF],
			tcell.KeyNames[ui.KeyShiftG], tcell.KeyNames[ui.KeyShiftH],
		},
		"git/status": {
			tcell.KeyNames[ui.KeySpace], tcell.KeyNames[ui.KeyU],
			tcell.KeyNames[ui.KeyA], tcell.KeyNames[ui.KeyC],
			tcell.KeyNames[ui.KeyP], tcell.KeyNames[ui.KeyShiftP],
			tcell.KeyNames[ui.KeyS],
			tcell.KeyNames[ui.KeyR], tcell.KeyNames[ui.KeyShiftR],
			tcell.KeyNames[ui.KeyM],
			tcell.KeyNames[tcell.KeyEnter],
			tcell.KeyNames[ui.KeyHelp],
			tcell.KeyNames[ui.KeyShiftD], tcell.KeyNames[ui.KeyShiftE],
		},
		"git/branches": {
			tcell.KeyNames[ui.KeySpace], tcell.KeyNames[tcell.KeyEnter],
			tcell.KeyNames[ui.KeyN], tcell.KeyNames[ui.KeyShiftN],
			tcell.KeyNames[ui.KeyShiftR],
			tcell.KeyNames[ui.KeyU],
			tcell.KeyNames[ui.KeyP], tcell.KeyNames[ui.KeyShiftP],
			tcell.KeyNames[ui.KeyShiftM],
			tcell.KeyNames[ui.KeyHelp],
			tcell.KeyNames[ui.KeyShiftD],
		},
		"git/diff": {
			tcell.KeyNames[tcell.KeyLeft], tcell.KeyNames[tcell.KeyRight],
			tcell.KeyNames[ui.KeyLeftBracket], tcell.KeyNames[ui.KeyRightBracket],
			tcell.KeyNames[ui.KeySpace], tcell.KeyNames[ui.KeyA],
			tcell.KeyNames[ui.KeyV], tcell.KeyNames[ui.KeyT],
			tcell.KeyNames[ui.KeyX], tcell.KeyNames[ui.KeyShiftW],
			tcell.KeyNames[ui.KeyS], tcell.KeyNames[ui.KeyW], tcell.KeyNames[ui.KeyL],
			tcell.KeyNames[ui.KeyHelp],
		},
	}

	for gvr, want := range ww {
		t.Run(string(gvr), func(t *testing.T) {
			// when
			got := visibleMnemonics(t, initGitView(t, ctx, gvr))

			// then
			assert.Equal(t, want, got)
		})
	}
}

// visibleMnemonics lists the mnemonics the view draws in the menu and in the Help view column, in listing order.
func visibleMnemonics(t *testing.T, v view.ResourceViewer) []string {
	t.Helper()
	hh := v.Hints()
	sort.Sort(hh)
	kk := make([]string, 0, len(hh))
	for _, h := range hh {
		if h.Visible {
			kk = append(kk, h.Mnemonic)
		}
	}

	return kk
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
	general := helpColumn(t, h, 4)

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
	nav := helpColumn(t, h, 6)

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

// TestHelp_NamesTheViewColumnAfterTheView pins the first heading: it names the view whose keys the column lists, so a
// diff user reads GIT/DIFF over the staging keys instead of the constant RESOURCE that named nothing.
func TestHelp_NamesTheViewColumnAfterTheView(t *testing.T) {
	// given every view whose own keys the first column holds
	ww := map[resource.GVR]string{
		"git/commits": "GIT/COMMITS",
		"git/diff":    "GIT/DIFF",
		"git/status":  "GIT/STATUS",
	}

	for gvr, want := range ww {
		t.Run(string(gvr), func(t *testing.T) {
			// when
			h := openGitHelp(t, gvr)

			// then
			assert.Equal(t, want, strings.TrimSpace(h.GetCell(0, 0).Text))
		})
	}
}

// TestHelp_ShowsTheEveryTableKeysUnderTheirOwnHeading pins the split the clutter cleanup asked for: the keys every table
// answers leave the view's column for their own EVERY TABLE column, so the view column holds only the view's own keys.
func TestHelp_ShowsTheEveryTableKeysUnderTheirOwnHeading(t *testing.T) {
	// given
	h := openGitHelp(t, "git/commits")

	// when
	every := helpColumn(t, h, 2)
	viewColumn := helpColumn(t, h, 0)

	// then
	assert.Equal(t, "EVERY TABLE", strings.TrimSpace(h.GetCell(0, 2).Text))
	assert.Equal(t, map[string]string{
		"<space>":       "Mark",
		"<ctrl-space>":  "Mark Range",
		"<ctrl-\\>":     "Marks Clear",
		"<ctrl-s>":      "Save",
		"<shift-left>":  "Select Previous Column",
		"<shift-right>": "Select Next Column",
	}, every)
	for _, mnemonic := range []string{"<space>", "<ctrl-space>", "<ctrl-\\>", "<ctrl-s>", "<shift-left>", "<shift-right>"} {
		assert.NotContains(t, viewColumn, mnemonic)
	}
}

// TestHelp_LeadsGeneralWithTheDiscoveryKeys pins the GENERAL order: the three keys that open the command bar, the filter
// and this help lead the column, and the rest read by task instead of by description.
func TestHelp_LeadsGeneralWithTheDiscoveryKeys(t *testing.T) {
	// given
	h := openGitHelp(t, "git/commits")

	// when
	general := helpKeys(t, h, 4)

	// then
	assert.Equal(t, []string{
		"<:cmd>", "</term>", "<?>",
		"<q>", "<esc>", "<:q>",
		"<ctrl-a>", "<ctrl-u>", "<ctrl-r>", "<ctrl-g>", "<ctrl-e>",
		"<tab>", "<backtab>",
		"<z>", "<shift-z>",
	}, general)
}

// TestHelp_NoGitViewBindsAPhantomSortOrFaultKey pins the clutter cleanup: the k8s sort and fault keys left the shared
// table. They were bound on every git view at once, they sorted columns most views do not carry, and no menu, help
// column or README line named them, so each one captured a stroke nobody could discover.
func TestHelp_NoGitViewBindsAPhantomSortOrFaultKey(t *testing.T) {
	// given every git view, and the descriptions the phantom keys carried
	ctx := makeCtx(t)
	phantom := []string{"Toggle Faults", "Sort Name", "Sort Age", "Sort Status", "Sort Selected Column"}

	for gvr := range gitViews {
		t.Run(string(gvr), func(t *testing.T) {
			// when
			v := initGitView(t, ctx, gvr)
			bound := boundKeyNames(v)

			// then
			for _, desc := range phantom {
				assert.NotContainsf(t, bound, desc, "%s still binds %q", gvr, desc)
			}
		})
	}
}

// boundKeyNames lists the descriptions of the keys the view's table answers, whatever stroke carries them.
func boundKeyNames(v view.ResourceViewer) []string {
	var dd []string
	v.GetTable().Actions().Range(func(_ tcell.Key, a ui.KeyAction) {
		dd = append(dd, a.Description)
	})

	return dd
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

// helpKeys lists the mnemonics one column draws, in the order it draws them.
func helpKeys(t *testing.T, h *view.Help, col int) []string {
	t.Helper()
	kk := make([]string, 0, h.GetRowCount())
	for row := 1; row < h.GetRowCount(); row++ {
		key := h.GetCell(row, col)
		if key == nil {
			continue
		}
		if mnemonic := strings.TrimSpace(key.Text); mnemonic != "" {
			kk = append(kk, mnemonic)
		}
	}

	return kk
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
	hot := helpColumn(t, h, 8)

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
