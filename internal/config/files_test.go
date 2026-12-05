// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/adrg/xdg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/config/data"
)

func TestInitLogLoc(t *testing.T) {
	tmp, err := config.UserTmpDir()
	require.NoError(t, err)

	uu := map[string]struct {
		dir string
		e   string
	}{
		"log-env": {
			dir: "/tmp/test/g1t/logs",
			e:   "/tmp/test/g1t/logs/g1t.log",
		},
		"xdg-env": {
			dir: "/tmp/test/xdg-state",
			e:   "/tmp/test/xdg-state/g1t/g1t.log",
		},
		"cfg-env": {
			dir: "/tmp/test/g1t-test",
			e:   filepath.Join(tmp, "g1t.log"),
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			require.NoError(t, os.Unsetenv(config.G1tEnvLogsDir))
			require.NoError(t, os.Unsetenv("XDG_STATE_HOME"))
			require.NoError(t, os.Unsetenv(config.G1tEnvConfigDir))
			switch k {
			case "log-env":
				require.NoError(t, os.Setenv(config.G1tEnvLogsDir, u.dir))
			case "xdg-env":
				require.NoError(t, os.Setenv("XDG_STATE_HOME", u.dir))
				xdg.Reload()
			case "cfg-env":
				require.NoError(t, os.Setenv(config.G1tEnvConfigDir, u.dir))
			}
			err := config.InitLogLoc()
			require.NoError(t, err)
			assert.Equal(t, u.e, config.AppLogFile)
			require.NoError(t, os.RemoveAll(config.AppLogFile))
		})
	}
}

func TestInitLocs_SetsACreatableLogFileUnderTheXDGStateHome(t *testing.T) {
	// given
	isolateLocations(t)

	// when
	require.NoError(t, config.InitLocs())

	// then
	assert.Equal(t, filepath.Join(os.Getenv("XDG_STATE_HOME"), "g1t", "g1t.log"), config.AppLogFile)
	require.NoError(t, openLogFile(config.AppLogFile))
}

func TestInitLocs_SetsACreatableLogFileUnderTheLogsEnvDir(t *testing.T) {
	// given
	isolateLocations(t)
	logsDir := t.TempDir()
	t.Setenv(config.G1tEnvLogsDir, logsDir)

	// when
	require.NoError(t, config.InitLocs())

	// then
	assert.Equal(t, filepath.Join(logsDir, "g1t.log"), config.AppLogFile)
	require.NoError(t, openLogFile(config.AppLogFile))
}

func TestInitLocs_FallsBackToATmpLogFileUnderTheConfigEnvDir(t *testing.T) {
	// given
	isolateLocations(t)
	t.Setenv("TMPDIR", t.TempDir())
	t.Setenv(config.G1tEnvConfigDir, t.TempDir())
	tmpDir, err := config.UserTmpDir()
	require.NoError(t, err)

	// when
	require.NoError(t, config.InitLocs())

	// then
	assert.Equal(t, filepath.Join(tmpDir, "g1t.log"), config.AppLogFile)
	require.NoError(t, openLogFile(config.AppLogFile))
}

// isolateLocations points every XDG root and both loc env vars at fresh temp dirs, so a test reads no real HOME.
func isolateLocations(t *testing.T) {
	t.Helper()
	t.Cleanup(xdg.Reload)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv(config.G1tEnvConfigDir, "")
	t.Setenv(config.G1tEnvLogsDir, "")
	xdg.Reload()
}

func openLogFile(path string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, data.DefaultFileMod)
	if err != nil {
		return err
	}

	return f.Close()
}

func TestSkinFileFromName(t *testing.T) {
	config.AppSkinsDir = "/tmp/g1t-test/skins"
	defer require.NoError(t, os.RemoveAll("/tmp/g1t-test/skins"))

	uu := map[string]struct {
		n string
		e string
	}{
		"empty": {
			e: "/tmp/g1t-test/skins/stock.yaml",
		},
		"happy": {
			n: "fred-blee",
			e: "/tmp/g1t-test/skins/fred-blee.yaml",
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			assert.Equal(t, u.e, config.SkinFileFromName(u.n))
		})
	}
}
