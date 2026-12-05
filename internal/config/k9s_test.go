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

func newTestK9s(t *testing.T) *config.K9s {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, copyTree("../../internal/config/data/testdata/data/k9s", dir))
	config.AppContextsDir = dir

	return config.NewK9s()
}

func TestK9sReload(t *testing.T) {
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
			k := newTestK9s(t)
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

func TestK9sLogoConcurrentMerge(t *testing.T) {
	// given
	k := newTestK9s(t)

	// when
	var wg sync.WaitGroup
	wg.Go(func() {
		for range 200 {
			k.Merge(&config.K9s{UI: config.UI{Logo: "GLOBAL"}})
		}
	})
	wg.Go(func() {
		for range 200 {
			assert.Contains(t, []string{"", "GLOBAL"}, k.Logo())
		}
	})
	wg.Wait()
}

func TestK9sLogoConcurrentReload(t *testing.T) {
	// given
	k := newTestK9s(t)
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

func TestK9sMerge(t *testing.T) {
	uu := map[string]struct {
		k1, k2 *config.K9s
		ek     *config.K9s
	}{
		"no-opt": {
			k1: config.NewK9s(),
			ek: config.NewK9s(),
		},
		"override": {
			k1: &config.K9s{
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
			k2: &config.K9s{
				LiveViewAutoRefresh: true,
				MaxConnRetry:        100,
			},
			ek: &config.K9s{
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
	k := newTestK9s(t)
	_, err := k.ActivateContext("ct-1-1")
	require.NoError(t, err)

	// when
	dir := k.ContextScreenDumpDir()

	// then
	assert.Contains(t, dir, "ct-1-1")
}

func TestAppScreenDumpDir(t *testing.T) {
	// given
	k := newTestK9s(t)

	// when
	dir := k.AppScreenDumpDir()

	// then
	assert.Equal(t, config.AppDumpsDir, dir)
}

func TestK9sLogo(t *testing.T) {
	// given
	k := newTestK9s(t)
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

func TestK9sNoIconsDefaultsOff(t *testing.T) {
	// when
	k := config.NewK9s()

	// then
	assert.True(t, k.IsNoIcons())
}

func TestK9sNoIconsConfigTurnsIconsOn(t *testing.T) {
	// given
	k := config.NewK9s()
	k.UI.NoIcons = false

	// then
	assert.False(t, k.IsNoIcons())
}

func TestK9sNoIconsFlagForcesIconsOff(t *testing.T) {
	// given
	k := config.NewK9s()
	k.UI.NoIcons = false
	flags := config.NewFlags()
	*flags.NoIcons = true

	// when
	k.Override(flags)

	// then
	assert.True(t, k.IsNoIcons())
}

func TestK9sNoIconsFlagLeavesTheConfigAlone(t *testing.T) {
	// given
	k := config.NewK9s()
	k.UI.NoIcons = false
	flags := config.NewFlags()

	// when
	k.Override(flags)

	// then
	assert.False(t, k.IsNoIcons())
}
