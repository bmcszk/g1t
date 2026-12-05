// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package ui

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/config"
)

func Test_activeConfig(t *testing.T) {
	require.NoError(t, os.Setenv(config.G1tEnvConfigDir, "/tmp/test-config"))
	require.NoError(t, config.InitLocs())

	ct := "ct-1-1"
	uu := map[string]struct {
		cfg *Configurator
		ct  string
		ok  bool
	}{
		"empty": {
			cfg: &Configurator{},
		},

		"plain": {
			cfg: &Configurator{Config: config.NewConfig()},
			ct:  ct,
			ok:  true,
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			cfg := u.cfg
			if cfg.Config != nil {
				_, err := cfg.Config.K9s.ActivateContext(ct)
				require.NoError(t, err)
			}
			ct, ok := cfg.activeConfig()
			assert.Equal(t, u.ok, ok)
			if ok {
				assert.Equal(t, u.ct, ct)
			}
		})
	}
}
