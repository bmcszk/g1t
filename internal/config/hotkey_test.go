// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/config"
)

func TestHotKeyLoad(t *testing.T) {
	h := config.NewHotKeys()
	require.NoError(t, h.LoadHotKeys("testdata/hotkeys/hotkeys.yaml"))
	assert.Len(t, h.HotKey, 1)

	k, ok := h.HotKey["pods"]
	assert.True(t, ok)
	assert.Equal(t, "shift-0", k.ShortCut)
	assert.Equal(t, "Launch pod view", k.Description)
	assert.Equal(t, "pods", k.Command)
	assert.True(t, k.KeepHistory)
}

func TestHotKeys_ShipTheViewJumpsOnOneThroughFive(t *testing.T) {
	// given a session with no hotkeys.yaml of its own
	prev := config.AppHotKeysFile
	config.AppHotKeysFile = ""
	t.Cleanup(func() { config.AppHotKeysFile = prev })
	h := config.NewHotKeys()

	// when
	require.NoError(t, h.Load(""))

	// then the embedded default binds 1-5 to the view jumps
	uu := map[string]string{
		"commits":  "1",
		"status":   "2",
		"branches": "3",
		"stashes":  "4",
		"reflog":   "5",
	}
	for name, shortcut := range uu {
		hk, ok := h.HotKey[name]
		require.Truef(t, ok, "no shipped hotkey %q", name)
		assert.Equal(t, shortcut, hk.ShortCut)
		assert.Equal(t, name, hk.Command)
	}
	assert.Len(t, h.HotKey, len(uu))
}

func TestHotKeys_LoadMergesAShippedDefaultUnderAUserFile(t *testing.T) {
	// given a user file that rebinds the commits jump
	prev := config.AppHotKeysFile
	config.AppHotKeysFile = ""
	t.Cleanup(func() { config.AppHotKeysFile = prev })
	path := filepath.Join(t.TempDir(), "hotkeys.yaml")
	require.NoError(t, os.WriteFile(path, []byte(`hotKeys:
  commits:
    shortCut: "9"
    description: Commits
    command: log
`), 0o600))
	h := config.NewHotKeys()

	// when
	require.NoError(t, h.Load(path))

	// then the user's binding wins and the other shipped defaults survive next to it
	assert.Equal(t, "9", h.HotKey["commits"].ShortCut)
	assert.Equal(t, "log", h.HotKey["commits"].Command)
	assert.Equal(t, "2", h.HotKey["status"].ShortCut)
	assert.Len(t, h.HotKey, 5)
}
