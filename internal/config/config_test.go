// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package config_test

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/adrg/xdg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/config/data"
)

func init() {
	slog.SetDefault(slog.New(slog.DiscardHandler))
}

// mountTestContexts copies the shared context fixtures into a temp dir, points the
// config at it, and resets any previously activated context.
func mountTestContexts(t *testing.T) *config.Config {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, copyTree("../../internal/config/data/testdata/data/g1t/cl-1", dir))
	config.AppContextsDir = dir
	c := config.NewConfig()
	t.Cleanup(c.Reset)

	return c
}

// copyTree copies the fixture tree into dst. os.CopyFS picks its own modes (0666/0777 before umask);
// the fixtures are read-only inputs.
func copyTree(src, dst string) error {
	return os.CopyFS(dst, os.DirFS(src))
}

func TestConfigSave(t *testing.T) {
	config.AppConfigFile = "/tmp/g1t-test/g1t.yaml"
	sd := "/tmp/g1t-test/screen-dumps"
	_ = os.RemoveAll("/tmp/g1t-test")
	t.Cleanup(func() { _ = os.RemoveAll("/tmp/g1t-test") })

	// given
	xdg.Reload()
	c := mountTestContexts(t)
	_, err := c.G1t.ActivateContext("ct-1-1")
	require.NoError(t, err)
	c.G1t.Override(&config.Flags{ScreenDumpDir: &sd})

	// when
	err = c.Save(true)

	// then
	require.NoError(t, err)
	bb, err := os.ReadFile(config.AppConfigFile)
	require.NoError(t, err)
	ee, err := os.ReadFile("testdata/configs/default.yaml")
	require.NoError(t, err)
	assert.Equal(t, string(ee), string(bb))
}

func TestSetActiveView(t *testing.T) {
	uu := map[string]struct {
		ct   string
		view string
		e    string
	}{
		"empty": {
			view: data.DefaultView,
			e:    data.DefaultView,
		},
		"not-exists": {
			ct:   "fred",
			view: data.DefaultView,
			e:    data.DefaultView,
		},
		"happy": {
			ct:   "ct-1-1",
			view: "xray",
			e:    "xray",
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			c := mountTestContexts(t)
			_, _ = c.G1t.ActivateContext(u.ct)

			// when
			c.SetActiveView(u.view)

			// then
			assert.Equal(t, u.e, c.ActiveView())
		})
	}
}

func TestActiveContextName(t *testing.T) {
	// given
	c := mountTestContexts(t)
	_, err := c.G1t.ActivateContext("ct-1-1")
	require.NoError(t, err)

	// when
	name := c.ActiveContextName()

	// then
	assert.Equal(t, "ct-1-1", name)
}

func TestActiveView(t *testing.T) {
	uu := map[string]struct {
		ct string
		e  string
	}{
		"empty":      {e: data.DefaultView},
		"not-exists": {ct: "fred", e: data.DefaultView},
		// fixture context ct-1-1 pins the deployment view.
		"happy": {ct: "ct-1-1", e: "dp"},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			c := mountTestContexts(t)
			_, _ = c.G1t.ActivateContext(u.ct)

			// when
			view := c.ActiveView()

			// then
			assert.Equal(t, u.e, view)
		})
	}
}

func TestFavNamespaces(t *testing.T) {
	uu := map[string]struct {
		ct string
		e  []string
	}{
		"empty": {},
		// A context with no config on disk is generated, so it has the default favorite.
		"blank-context": {ct: "fred", e: []string{data.DefaultNamespace}},
		"happy":         {ct: "ct-1-1", e: []string{"default", "ns-1", "ns-2"}},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			c := mountTestContexts(t)
			_, _ = c.G1t.ActivateContext(u.ct)

			// when
			namespaces := c.FavNamespaces()

			// then
			assert.Equal(t, u.e, namespaces)
		})
	}
}

func TestContextAliasesPath(t *testing.T) {
	// given
	c := mountTestContexts(t)

	// when
	noContext := c.ContextAliasesPath()
	_, err := c.G1t.ActivateContext("ct-1-1")
	require.NoError(t, err)
	withContext := c.ContextAliasesPath()

	// then
	assert.Empty(t, noContext)
	assert.Equal(t, filepath.Join(config.AppContextsDir, "ct-1-1", "aliases.yaml"), withContext)
}

func TestContextPluginsPath(t *testing.T) {
	// given
	c := mountTestContexts(t)

	// when
	_, noContextErr := c.ContextPluginsPath()
	_, err := c.G1t.ActivateContext("ct-1-1")
	require.NoError(t, err)
	withContext, err := c.ContextPluginsPath()

	// then
	require.EqualError(t, noContextErr, "no active context available")
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(config.AppContextsDir, "ct-1-1", "plugins.yaml"), withContext)
}

func TestConfigLoader(t *testing.T) {
	uu := map[string]struct {
		f   string
		err string
	}{
		"happy": {
			f: "testdata/configs/g1t.yaml",
		},
		"toast": {
			f: "testdata/configs/g1t_toast.yaml",
			err: `g1t config file "testdata/configs/g1t_toast.yaml" load failed:
Additional property disablePodCounts is not allowed
Additional property shellPods is not allowed
Invalid type. Expected: boolean, given: string`,
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			cfg := config.NewConfig()

			// when
			err := cfg.Load(u.f, true)

			// then
			if u.err != "" {
				assert.Equal(t, u.err, err.Error())
			}
		})
	}
}

func TestConfigActivateContext(t *testing.T) {
	uu := map[string]struct {
		ct string
		e  string
	}{
		"happy": {
			ct: "ct-1-2",
			e:  "ct-1-2",
		},
		// An unknown context gets a generated config: nothing k8s-bound can reject it any more.
		"generated": {
			ct: "fred",
			e:  "fred",
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			cfg := mountTestContexts(t)

			// when
			_, err := cfg.ActivateContext(u.ct)

			// then
			require.NoError(t, err)
			assert.Equal(t, u.e, cfg.ActiveContextName())
		})
	}
}

func TestConfigCurrentContext(t *testing.T) {
	// given
	cfg := mountTestContexts(t)
	_, err := cfg.ActivateContext("ct-1-2")
	require.NoError(t, err)

	// when
	ct, err := cfg.CurrentContext()

	// then
	require.NoError(t, err)
	assert.Equal(t, "ct-1-2", cfg.ActiveContextName())
	assert.Equal(t, "default", ct.Namespace.Active)
}

func TestConfigValidate(t *testing.T) {
	cfg := mountTestContexts(t)
	require.NoError(t, cfg.Load("testdata/configs/g1t.yaml", true))
	_, err := cfg.ActivateContext("ct-1-1")
	require.NoError(t, err)

	// when
	cfg.Validate()

	// then
	assert.Equal(t, "ct-1-1", cfg.ActiveContextName())
}

func TestConfigLoad(t *testing.T) {
	cfg := config.NewConfig()

	// when
	require.NoError(t, cfg.Load("testdata/configs/g1t.yaml", true))

	// then
	assert.InDelta(t, 2.0, cfg.G1t.RefreshRate, 0.001)
	assert.Equal(t, int64(200), cfg.G1t.Logger.TailCount)
	assert.Equal(t, 2000, cfg.G1t.Logger.BufferSize)
}

func TestConfigLoadCrap(t *testing.T) {
	cfg := config.NewConfig()

	// when
	err := cfg.Load("testdata/configs/g1t_not_there.yaml", true)

	// then
	assert.Error(t, err)
}

func TestConfigSaveFile(t *testing.T) {
	// given
	cfg := config.NewConfig()
	require.NoError(t, cfg.Load("testdata/configs/g1t.yaml", true))
	cfg.G1t.RefreshRate = 100
	cfg.G1t.GPUVendors = map[string]string{
		"bozo": "bozo/gpu.com",
	}
	cfg.G1t.APIServerTimeout = "30s"
	cfg.G1t.ReadOnly = true
	cfg.G1t.Logger.TailCount = 500
	cfg.G1t.Logger.BufferSize = 800
	cfg.G1t.UI.UseFullGVRTitle = true
	cfg.Validate()

	// when
	path := filepath.Join(os.TempDir(), "g1t.yaml")
	require.NoError(t, cfg.SaveFile(path))

	// then
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	ee, err := os.ReadFile("testdata/configs/expected.yaml")
	require.NoError(t, err)
	assert.Equal(t, string(ee), string(raw))
}

func TestConfigReset(t *testing.T) {
	// given
	cfg := config.NewConfig()
	require.NoError(t, cfg.Load("testdata/configs/g1t.yaml", true))

	// when
	cfg.Reset()
	cfg.Validate()
	path := filepath.Join(os.TempDir(), "g1t.yaml")
	require.NoError(t, cfg.SaveFile(path))

	// then
	bb, err := os.ReadFile(path)
	require.NoError(t, err)
	ee, err := os.ReadFile("testdata/configs/g1t.yaml")
	require.NoError(t, err)
	assert.Equal(t, string(ee), string(bb))
}

func TestConfigLoadReadsTheG1tRoot(t *testing.T) {
	// given
	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte("g1t:\n  refreshRate: 5\n"), data.DefaultFileMod))
	c := mountTestContexts(t)

	// when
	err := c.Load(path, false)

	// then
	require.NoError(t, err)
	assert.InDelta(t, 5.0, c.G1t.RefreshRate, 0.001)
}

func TestConfigLoadRejectsTheLegacyRoot(t *testing.T) {
	// given the root the config file carried before the g1t rename
	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte("k9s:\n  refreshRate: 5\n"), data.DefaultFileMod))
	c := mountTestContexts(t)

	// when
	err := c.Load(path, false)

	// then
	require.Error(t, err)
	assert.Equal(t, fmt.Sprintf("g1t config file %q load failed:\nAdditional property k9s is not allowed\ng1t is required", path), err.Error())
}

func TestConfigLoadKeepsIconsOffWhenTheDocumentOmitsNoIcons(t *testing.T) {
	// given a config document that never names ui.noIcons
	path := filepath.Join(t.TempDir(), "g1t.yaml")
	require.NoError(t, os.WriteFile(path, []byte("g1t:\n  ui:\n    headless: true\n"), data.DefaultFileMod))
	c := mountTestContexts(t)

	// when
	err := c.Load(path, false)

	// then
	require.NoError(t, err)
	assert.True(t, c.G1t.IsNoIcons())
}

func TestConfigLoadHonoursAnExplicitNoIconsFalse(t *testing.T) {
	// given a config document that opts into nerd-font icons
	path := filepath.Join(t.TempDir(), "g1t.yaml")
	require.NoError(t, os.WriteFile(path, []byte("g1t:\n  ui:\n    noIcons: false\n"), data.DefaultFileMod))
	c := mountTestContexts(t)

	// when
	err := c.Load(path, false)

	// then
	require.NoError(t, err)
	assert.False(t, c.G1t.IsNoIcons())
}

func TestConfigLoadRepoOverrideMergesTheWorktreeDocument(t *testing.T) {
	// given a worktree holding its own g1t.yml
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "g1t.yml"),
		[]byte("g1t:\n  refreshRate: 7\n  readOnly: true\n"), data.DefaultFileMod))
	c := config.NewConfig()

	// when
	err := c.LoadRepoOverride(dir)

	// then
	require.NoError(t, err)
	assert.InDelta(t, 7.0, c.G1t.RefreshRate, 0.001)
	assert.True(t, c.G1t.ReadOnly)
}

func TestConfigLoadRepoOverrideIgnoresAWorktreeWithoutTheDocument(t *testing.T) {
	// given a worktree with no g1t.yml
	c := config.NewConfig()

	// when
	err := c.LoadRepoOverride(t.TempDir())

	// then
	require.NoError(t, err)
	assert.InDelta(t, config.NewConfig().G1t.RefreshRate, c.G1t.RefreshRate, 0.001)
}

func TestConfigLoadRepoOverrideRejectsABadDocument(t *testing.T) {
	// given a worktree document the schema rejects
	dir := t.TempDir()
	path := filepath.Join(dir, "g1t.yml")
	require.NoError(t, os.WriteFile(path, []byte("g1t:\n  shellPods:\n    image: busybox\n"), data.DefaultFileMod))
	c := config.NewConfig()

	// when
	err := c.LoadRepoOverride(dir)

	// then
	require.Error(t, err)
	assert.Equal(t, fmt.Sprintf("g1t config file %q load failed:\nAdditional property shellPods is not allowed", path), err.Error())
}
