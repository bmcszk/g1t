// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/adrg/xdg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/config/data"
)

func Test_initXDGLocs(t *testing.T) {
	tmp, err := UserTmpDir()
	require.NoError(t, err)

	require.NoError(t, os.Unsetenv("XDG_CONFIG_HOME"))
	require.NoError(t, os.Unsetenv("XDG_CACHE_HOME"))
	require.NoError(t, os.Unsetenv("XDG_STATE_HOME"))
	require.NoError(t, os.Unsetenv("XDG_DATA_HOME"))

	require.NoError(t, os.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, "g1t-xdg", "config")))
	require.NoError(t, os.Setenv("XDG_CACHE_HOME", filepath.Join(tmp, "g1t-xdg", "cache")))
	require.NoError(t, os.Setenv("XDG_STATE_HOME", filepath.Join(tmp, "g1t-xdg", "state")))
	require.NoError(t, os.Setenv("XDG_DATA_HOME", filepath.Join(tmp, "g1t-xdg", "data")))
	xdg.Reload()

	uu := map[string]struct {
		configDir          string
		configFile         string
		benchmarksDir      string
		contextsDir        string
		contextHotkeysFile string
		contextConfig      string
		dumpsDir           string
		benchDir           string
		hkFile             string
	}{
		"check-env": {
			configDir:          filepath.Join(tmp, "g1t-xdg", "config", "g1t"),
			configFile:         filepath.Join(tmp, "g1t-xdg", "config", "g1t", data.MainConfigFile),
			benchmarksDir:      filepath.Join(tmp, "g1t-xdg", "state", "g1t", "benchmarks"),
			contextsDir:        filepath.Join(tmp, "g1t-xdg", "data", "g1t", "clusters"),
			contextHotkeysFile: filepath.Join(tmp, "g1t-xdg", "data", "g1t", "clusters", "ct-1-1", "hotkeys.yaml"),
			contextConfig:      filepath.Join(tmp, "g1t-xdg", "data", "g1t", "clusters", "ct-1-1", data.MainConfigFile),
			dumpsDir:           filepath.Join(tmp, "g1t-xdg", "state", "g1t", "screen-dumps", "ct-1-1"),
			benchDir:           filepath.Join(tmp, "g1t-xdg", "state", "g1t", "benchmarks", "ct-1-1"),
			hkFile:             filepath.Join(tmp, "g1t-xdg", "config", "g1t", "hotkeys.yaml"),
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			require.NoError(t, initXDGLocs())
			assert.Equal(t, u.configDir, AppConfigDir)
			assert.Equal(t, u.configFile, AppConfigFile)
			assert.Equal(t, u.benchmarksDir, AppBenchmarksDir)
			assert.Equal(t, u.contextsDir, AppContextsDir)
			assert.Equal(t, u.contextHotkeysFile, AppContextHotkeysFile("ct-1-1"))
			assert.Equal(t, u.contextConfig, AppContextConfig("ct-1-1"))
			dir, err := DumpsDir("ct-1-1")
			require.NoError(t, err)
			assert.Equal(t, u.dumpsDir, dir)
			bdir, err := EnsureBenchmarksDir("ct-1-1")
			require.NoError(t, err)
			assert.Equal(t, u.benchDir, bdir)
			hk, err := EnsureHotkeysCfgFile()
			require.NoError(t, err)
			assert.Equal(t, u.hkFile, hk)
		})
	}
}
