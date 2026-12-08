// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui_test

import (
	"context"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/config/data"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/model1"
	"github.com/bmcszk/g1t/internal/ui"
)

func TestSkinnedConfig(t *testing.T) {
	// given a config dir holding the black-and-wtf skin and a config file selecting it
	initConfigDir(t)
	installSkin(t, "black-and-wtf")
	writeConfigFile(t, "g1t:\n  ui:\n    skin: black-and-wtf\n    logo: CUSTOM\n")

	var cfg ui.Configurator
	cfg.Config = config.NewConfig()
	require.NoError(t, cfg.Config.Load(config.AppConfigFile, false))

	// when the configurator refreshes its styles
	cfg.Styles = config.NewStyles()
	s := newMockSynchronizer(cfg.Styles)
	cfg.RefreshStyles(s)

	// then the skin colors and its logo art are in effect
	assert.True(t, cfg.HasSkin())
	assert.Equal(t, tcell.ColorGhostWhite.TrueColor(), model1.StdColor)
	assert.Equal(t, tcell.ColorWhiteSmoke.TrueColor(), model1.ErrColor)
	screen := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, screen.Init())
	defer screen.Fini()
	s.logo.SetRect(0, 0, ui.LogoWidth, ui.LogoArtHeight+1)
	s.logo.Draw(screen)
	// the art is right-aligned (g1t-1gnc), so the six-column custom logo ends in the footprint's last column
	r, _, style, _ := screen.GetContent(ui.LogoWidth-len("CUSTOM"), 0)
	assert.Equal(t, 'C', r)
	last, _, _, _ := screen.GetContent(ui.LogoWidth-1, 0)
	assert.Equal(t, 'M', last)
	fg, _, _ := style.Decompose()
	assert.Equal(t, tcell.ColorWhite.TrueColor(), fg)
}

func TestRefreshStylesLogo(t *testing.T) {
	// given a config file with a global logo
	initConfigDir(t)
	writeConfigFile(t, "g1t:\n  ui:\n    logo: GLOBAL\n")
	cfg, s := newLoadedConfigurator(t)

	// when the configurator refreshes its styles
	cfg.RefreshStyles(s)

	// then the configured logo art is drawn
	assert.Contains(t, s.Logo().Logo().GetText(false), "GLOBAL")
}

func TestRefreshStylesPicksUpReloadedLogo(t *testing.T) {
	// given a configurator that has drawn the first logo
	initConfigDir(t)
	writeConfigFile(t, "g1t:\n  ui:\n    logo: GLOBAL\n")
	cfg, s := newLoadedConfigurator(t)
	cfg.RefreshStyles(s)

	// when the config file changes and is reloaded
	writeConfigFile(t, "g1t:\n  ui:\n    logo: RENAMED\n")
	require.NoError(t, cfg.Config.Load(config.AppConfigFile, false))
	cfg.RefreshStyles(s)

	// then the reloaded art is drawn, and a second refresh changes nothing
	assert.Contains(t, s.Logo().Logo().GetText(false), "RENAMED")
	assert.NotContains(t, s.Logo().Logo().GetText(false), "GLOBAL")
	cfg.RefreshStyles(s)
	assert.Contains(t, s.Logo().Logo().GetText(false), "RENAMED")
}

func TestRefreshStylesBlankLogoFallsBackToStockArt(t *testing.T) {
	// given a config whose logo is only whitespace
	initConfigDir(t)
	writeConfigFile(t, "g1t:\n  ui:\n    logo: \" \\n\\t\"\n")
	cfg, s := newLoadedConfigurator(t)

	// when the configurator refreshes its styles
	cfg.RefreshStyles(s)

	// then the stock banner is drawn instead
	stock := ui.NewLogo(ui.NewApp(config.NewConfig(), ""), cfg.Styles).Logo().GetText(false)
	assert.Equal(t, stock, s.Logo().Logo().GetText(false))
}

// Helpers...

func initConfigDir(t *testing.T) {
	t.Helper()
	require.NoError(t, os.Setenv(config.G1tEnvConfigDir, t.TempDir()))
	require.NoError(t, config.InitLocs())
}

func installSkin(t *testing.T, name string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "config", "testdata", "skins", name+".yaml"))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(config.AppSkinsDir, name+".yaml"), raw, data.DefaultFileMod))
}

func writeConfigFile(t *testing.T, content string) {
	t.Helper()
	require.NoError(t, os.WriteFile(config.AppConfigFile, []byte(content), data.DefaultFileMod))
}

func newLoadedConfigurator(t *testing.T) (*ui.Configurator, synchronizer) {
	t.Helper()
	cfg := &ui.Configurator{Config: config.NewConfig(), Styles: config.NewStyles()}
	require.NoError(t, cfg.Config.Load(config.AppConfigFile, false))

	return cfg, newMockSynchronizer(cfg.Styles)
}

type synchronizer struct {
	logo    *ui.Logo
	changes *atomic.Int32
}

func newMockSynchronizer(styles *config.Styles) synchronizer {
	return synchronizer{logo: ui.NewLogo(ui.NewApp(config.NewConfig(), ""), styles), changes: new(atomic.Int32)}
}

func (s synchronizer) ConfigChanged() { s.changes.Add(1) }
func (synchronizer) Flash() *model.Flash {
	return model.NewFlash(100 * time.Millisecond)
}
func (s synchronizer) Logo() *ui.Logo         { return s.logo }
func (synchronizer) QueueUpdateDraw(f func()) { f() }
func (synchronizer) QueueUpdate(f func())     { f() }

func TestConfigWatcher_AsksTheAppToReReadWhatItHolds(t *testing.T) {
	// given a configurator watching the config file
	initConfigDir(t)
	writeConfigFile(t, "g1t:\n  ui:\n    logo: GLOBAL\n")
	cfg, s := newLoadedConfigurator(t)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	require.NoError(t, cfg.ConfigWatcher(ctx, s))

	// when the config file changes
	writeConfigFile(t, "g1t:\n  ui:\n    logo: RENAMED\n")

	// then the app is told to re-read what it holds from the config dir
	require.Eventually(t, func() bool { return s.changes.Load() > 0 }, 2*time.Second, 20*time.Millisecond)
}

func TestSkinsDirWatcher_ReloadsTheActiveSkinOnEdit(t *testing.T) {
	// given a reactive configurator whose active skin is a file in the skins dir
	initConfigDir(t)
	writeSkinFile(t, "default", skinWithForeground("#111111"))
	writeConfigFile(t, "g1t:\n  ui:\n    skin: default\n    reactive: true\n")
	cfg, s := newLoadedConfigurator(t)
	cfg.RefreshStyles(s)
	require.True(t, cfg.HasSkin())
	require.Equal(t, tcell.NewHexColor(0x111111), tview.Styles.PrimaryTextColor)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	require.NoError(t, cfg.SkinsDirWatcher(ctx, s))

	// when the active skin file is edited
	writeSkinFile(t, "default", skinWithForeground("#222222"))

	// then the terminal styles take the new color with no restart
	require.Eventually(t,
		func() bool { return tview.Styles.PrimaryTextColor == tcell.NewHexColor(0x222222) },
		time.Second, 10*time.Millisecond,
	)
}

func skinWithForeground(c string) string {
	return "k9s:\n  body:\n    fgColor: \"" + c + "\"\n    bgColor: \"#000000\"\n"
}

func writeSkinFile(t *testing.T, name, content string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(config.AppSkinsDir, name+".yaml"), []byte(content), data.DefaultFileMod))
}
