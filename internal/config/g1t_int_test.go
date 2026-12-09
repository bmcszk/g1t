// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type g1tOverrideCase struct {
	k                  *G1t
	rate               float32
	ro, hl, cl, sl, ll bool
}

func Test_g1tOverrides(t *testing.T) {
	for k, u := range g1tOverrideCases() {
		t.Run(k, func(t *testing.T) {
			assert.InDelta(t, u.rate, u.k.GetRefreshRate(), 0.001)
			assert.Equal(t, u.ro, u.k.IsReadOnly())
			assert.Equal(t, u.cl, u.k.IsCrumbsless())
			assert.Equal(t, u.sl, u.k.IsSplashless())
			assert.Equal(t, u.hl, u.k.IsHeadless())
			assert.Equal(t, u.ll, u.k.IsLogoless())
		})
	}
}

func g1tOverrideCases() map[string]g1tOverrideCase {
	var (
		trueVal = true
		cmd     = "po"
		dir     = "/tmp/blee"
	)
	return map[string]g1tOverrideCase{
		"plain": {
			k: &G1t{
				LiveViewAutoRefresh: false,
				ScreenDumpDir:       "",
				RefreshRate:         10.0,
				MaxConnRetry:        0,
				ReadOnly:            false,
				NoExitOnCtrlC:       false,
				UI:                  UI{},
				SkipLatestRevCheck:  false,
				DisablePodCounting:  false,
			},
			rate: 10.0,
		},
		"sub-second": {
			k: &G1t{
				LiveViewAutoRefresh: false,
				ScreenDumpDir:       "",
				RefreshRate:         0.5,
				MaxConnRetry:        0,
				ReadOnly:            false,
				NoExitOnCtrlC:       false,
				UI:                  UI{},
				SkipLatestRevCheck:  false,
				DisablePodCounting:  false,
			},
			rate: 2.0, // minimum enforced
		},
		"set": {
			k: &G1t{
				LiveViewAutoRefresh: false,
				ScreenDumpDir:       "",
				RefreshRate:         10.0,
				MaxConnRetry:        0,
				ReadOnly:            true,
				NoExitOnCtrlC:       false,
				UI: UI{
					Headless:   true,
					Logoless:   true,
					Crumbsless: true,
					Splashless: true,
				},
				SkipLatestRevCheck: false,
				DisablePodCounting: false,
			},
			rate: 10.0,
			ro:   true,
			hl:   true,
			ll:   true,
			cl:   true,
			sl:   true,
		},
		"overrides": {
			k: &G1t{
				LiveViewAutoRefresh: false,
				ScreenDumpDir:       "",
				RefreshRate:         10.0,
				MaxConnRetry:        0,
				ReadOnly:            false,
				NoExitOnCtrlC:       false,
				UI: UI{
					Headless:         false,
					Logoless:         false,
					Crumbsless:       false,
					manualHeadless:   &trueVal,
					manualLogoless:   &trueVal,
					manualCrumbsless: &trueVal,
					manualSplashless: &trueVal,
				},
				SkipLatestRevCheck:  false,
				DisablePodCounting:  false,
				manualRefreshRate:   100.0,
				manualReadOnly:      &trueVal,
				manualCommand:       &cmd,
				manualScreenDumpDir: &dir,
			},
			rate: 100.0,
			ro:   true,
			hl:   true,
			ll:   true,
			cl:   true,
			sl:   true,
		},
	}
}

func Test_screenDumpDirOverride(t *testing.T) {
	uu := map[string]struct {
		dir string
		e   string
	}{
		"empty": {
			e: "/tmp/g1t-test/screen-dumps",
		},
		"override": {
			dir: "/tmp/g1t-test/sd",
			e:   "/tmp/g1t-test/sd",
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			cfg := NewConfig()
			require.NoError(t, cfg.Load("testdata/configs/g1t.yaml", true))

			cfg.G1t.manualScreenDumpDir = &u.dir
			assert.Equal(t, u.e, cfg.G1t.AppScreenDumpDir())
		})
	}
}
