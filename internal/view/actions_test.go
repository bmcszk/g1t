// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/ui"
	"github.com/bmcszk/g1t/internal/view/cmd"
)

func init() {
	slog.SetDefault(slog.New(slog.DiscardHandler))
}

func TestHasAll(t *testing.T) {
	uu := map[string]struct {
		scopes []string
		e      bool
	}{
		"empty": {},

		"all": {
			scopes: []string{"blee", "duh", AllScopes},
			e:      true,
		},

		"none": {
			scopes: []string{"blee", "duh", "alla"},
		},
	}

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			assert.Equal(t, u.e, hasAll(u.scopes))
		})
	}
}

func TestIncludes(t *testing.T) {
	uu := map[string]struct {
		s  string
		ss []string
		e  bool
	}{
		"empty": {},

		"yes": {
			s:  "blee",
			ss: []string{"yo", "duh", "blee"},
			e:  true,
		},

		"no": {
			s:  "blue",
			ss: []string{"yo", "duh", "blee"},
		},
	}

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			assert.Equal(t, u.e, includes(u.ss, u.s))
		})
	}
}

func TestInScope(t *testing.T) {
	uu := map[string]struct {
		ss []string
		aa []string
		e  bool
	}{
		"empty": {},

		"yes": {
			e:  true,
			ss: []string{"blee", "duh", "fred"},
			aa: []string{"blee", "fred", "duh"},
		},

		"no": {
			ss: []string{"blee", "duh", "fred"},
			aa: []string{"blee1", "fred1"},
		},

		"no-scopes": {
			aa: []string{"aa", "blee1", "fred1"},
		},

		"no-aliases": {
			ss: []string{"blee1", "fred1"},
		},

		"all": {
			e:  true,
			ss: []string{AllScopes},
			aa: []string{"blee1", "fred1"},
		},
	}

	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			assert.Equal(t, u.e, inScope(u.ss, u.aa))
		})
	}
}

func TestHotKeyActions_ShipTheViewJumpsOnOneThroughFive(t *testing.T) {
	// given a session in a repository with no hotkeys.yaml of its own
	sandboxHotKeys(t, "")
	t.Chdir(buildCommitRepo(t, 1))
	a := newViewApp(t)
	require.NoError(t, a.command.run(cmd.NewInterpreter(commitShortCmd), "", true, true))
	v, ok := a.Content.Current().(*Commits)
	require.True(t, ok)
	refreshActions(t, v)

	// when the status jump fires
	pressKey(t, v.Actions(), ui.Key2)

	// then the status view is on top
	require.NotNil(t, a.Content.Current())
	assert.Equal(t, string(statusCmd), a.Content.Current().Name())
}

func TestRefreshActions_RebindsTheHotKeysOnEveryRefresh(t *testing.T) {
	// given two hotkeys files binding different strokes
	dir := t.TempDir()
	first := filepath.Join(dir, "first.yaml")
	second := filepath.Join(dir, "second.yaml")
	writeHotKeys(t, first, "6")
	t.Chdir(buildCommitRepo(t, 1))
	a := newViewApp(t)
	require.NoError(t, a.command.run(cmd.NewInterpreter(commitShortCmd), "", true, true))
	v, ok := a.Content.Current().(*Commits)
	require.True(t, ok)
	refreshActions(t, v)
	_, bound := v.Actions().Get(ui.Key6)
	require.True(t, bound)

	// when the session points at the other file and the view refreshes its actions again
	writeHotKeys(t, second, "7")
	refreshActions(t, v)

	// then the old stroke is gone and the new one is live
	_, stale := v.Actions().Get(ui.Key6)
	assert.False(t, stale)
	_, fresh := v.Actions().Get(ui.Key7)
	assert.True(t, fresh)
}

// refreshActions drives the browser's own action refresh, the hook a data reload runs.
func refreshActions(t *testing.T, v ResourceViewer) {
	t.Helper()
	browser, ok := v.(*Commits).ResourceViewer.(*Browser)
	require.True(t, ok)
	browser.refreshActions()
}

func sandboxHotKeys(t *testing.T, file string) {
	t.Helper()
	prev := config.AppHotKeysFile
	config.AppHotKeysFile = file
	t.Cleanup(func() { config.AppHotKeysFile = prev })
}

func writeHotKeys(t *testing.T, path, shortcut string) {
	t.Helper()
	sandboxHotKeys(t, path)
	body := "hotKeys:\n  jump:\n    shortCut: \"" + shortcut + "\"\n    description: Status\n    command: status\n"
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
}

func TestHotKeys_AreBoundWhenTheViewOpens(t *testing.T) {
	// given a session in a repository with no hotkeys.yaml of its own
	sandboxHotKeys(t, "")
	t.Chdir(buildCommitRepo(t, 1))
	a := newViewApp(t)

	// when the commits view opens and no data refresh has run yet
	require.NoError(t, a.command.run(cmd.NewInterpreter(commitShortCmd), "", true, true))
	v, ok := a.Content.Current().(*Commits)
	require.True(t, ok)

	// then the shipped jump is already bound: a pty session presses it before any load finishes
	_, bound := v.Actions().Get(ui.Key2)
	assert.True(t, bound)
}
