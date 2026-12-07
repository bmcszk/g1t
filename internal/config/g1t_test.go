// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package config_test

import (
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/config"
)

func newTestG1t(t *testing.T) *config.G1t {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, copyTree("../../internal/config/data/testdata/data/g1t", dir))
	config.AppContextsDir = dir

	return config.NewG1t()
}

func TestG1tReload(t *testing.T) {
	uu := map[string]struct {
		ct  string
		err error
	}{
		"no-context": {
			err: errors.New(`no active context available`),
		},
		"set-context": {
			ct: "ct-1-1",
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			k := newTestG1t(t)
			_, _ = k.ActivateContext(u.ct)

			// when
			err := k.Reload()

			// then
			assert.Equal(t, u.err, err)
			_, err = k.ActiveContext()
			assert.Equal(t, u.err, err)
		})
	}
}

func TestG1tLogoConcurrentMerge(t *testing.T) {
	// given
	k := newTestG1t(t)

	// when
	var wg sync.WaitGroup
	wg.Go(func() {
		for range 200 {
			k.Merge(&config.G1t{UI: config.UI{Logo: "GLOBAL"}})
		}
	})
	wg.Go(func() {
		for range 200 {
			assert.Contains(t, []string{"", "GLOBAL"}, k.Logo())
		}
	})
	wg.Wait()
}

func TestG1tLogoConcurrentReload(t *testing.T) {
	// given
	k := newTestG1t(t)
	k.UI.Logo = "GLOBAL"
	_, err := k.ActivateContext("ct-1-1")
	require.NoError(t, err)

	// when
	var wg sync.WaitGroup
	wg.Go(func() {
		for range 100 {
			assert.NoError(t, k.Reload())
		}
	})
	wg.Go(func() {
		for range 200 {
			assert.Equal(t, "GLOBAL", k.Logo())
		}
	})
	wg.Wait()
}

func TestG1tMerge(t *testing.T) {
	uu := map[string]struct {
		k1, k2 *config.G1t
		ek     *config.G1t
	}{
		"no-opt": {
			k1: config.NewG1t(),
			ek: config.NewG1t(),
		},
		"override": {
			k1: &config.G1t{
				LiveViewAutoRefresh: false,
				ScreenDumpDir:       "",
				RefreshRate:         0,
				MaxConnRetry:        0,
				ReadOnly:            false,
				NoExitOnCtrlC:       false,
				UI:                  config.UI{},
				SkipLatestRevCheck:  false,
				DisablePodCounting:  false,
				ImageScans:          config.ImageScans{},
				Logger:              config.Logger{},
				Thresholds:          nil,
			},
			k2: &config.G1t{
				LiveViewAutoRefresh: true,
				MaxConnRetry:        100,
			},
			ek: &config.G1t{
				LiveViewAutoRefresh: true,
				ScreenDumpDir:       "",
				RefreshRate:         0,
				MaxConnRetry:        100,
				ReadOnly:            false,
				NoExitOnCtrlC:       false,
				UI:                  config.UI{},
				SkipLatestRevCheck:  false,
				DisablePodCounting:  false,
				ImageScans:          config.ImageScans{},
				Logger:              config.Logger{},
				Thresholds:          nil,
			},
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			// when
			u.k1.Merge(u.k2)

			// then
			assert.Equal(t, u.ek, u.k1)
		})
	}
}

func TestContextScreenDumpDir(t *testing.T) {
	// given
	k := newTestG1t(t)
	_, err := k.ActivateContext("ct-1-1")
	require.NoError(t, err)

	// when
	dir := k.ContextScreenDumpDir()

	// then
	assert.Contains(t, dir, "ct-1-1")
}

func TestAppScreenDumpDir(t *testing.T) {
	// given
	k := newTestG1t(t)

	// when
	dir := k.AppScreenDumpDir()

	// then
	assert.Equal(t, config.AppDumpsDir, dir)
}

func TestG1tLogo(t *testing.T) {
	// given
	k := newTestG1t(t)
	k.UI.Logo = "GLOBAL\nLOGO"
	assert.Equal(t, "GLOBAL\nLOGO", k.Logo())

	// when
	ct, err := k.ActivateContext("ct-1-1")
	require.NoError(t, err)

	// then
	assert.Equal(t, "GLOBAL\nLOGO", k.Logo())

	ct.Logo = "CTX\nLOGO"
	assert.Equal(t, "CTX\nLOGO", k.Logo())

	ct.Logo = "  \n\t"
	assert.Equal(t, "GLOBAL\nLOGO", k.Logo())

	k.UI.Logo = ""
	assert.Empty(t, k.Logo())
}

func TestG1tNoIconsDefaultsOff(t *testing.T) {
	// when
	k := config.NewG1t()

	// then
	assert.True(t, k.IsNoIcons())
}

func TestG1tNoIconsConfigTurnsIconsOn(t *testing.T) {
	// given
	k := config.NewG1t()
	k.UI.NoIcons = false

	// then
	assert.False(t, k.IsNoIcons())
}

func TestG1tNoIconsFlagForcesIconsOff(t *testing.T) {
	// given
	k := config.NewG1t()
	k.UI.NoIcons = false
	flags := config.NewFlags()
	*flags.NoIcons = true

	// when
	k.Override(flags)

	// then
	assert.True(t, k.IsNoIcons())
}

func TestG1tNoIconsFlagLeavesTheConfigAlone(t *testing.T) {
	// given
	k := config.NewG1t()
	k.UI.NoIcons = false
	flags := config.NewFlags()

	// when
	k.Override(flags)

	// then
	assert.False(t, k.IsNoIcons())
}
