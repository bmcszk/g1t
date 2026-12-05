// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package data_test

import (
	"log/slog"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/bmcszk/g1t/internal/config/data"
)

func init() {
	slog.SetDefault(slog.New(slog.DiscardHandler))
}

func TestDirLoad(t *testing.T) {
	uu := map[string]struct {
		dir string
		ct  string
		err error
		cfg *data.Config
	}{
		"happy-cl-1-ct-1": {
			dir: "testdata/data/g1t/cl-1",
			ct:  "ct-1-1",
			cfg: mustLoadConfig("testdata/configs/ct-1-1.yaml"),
		},

		"happy-cl-1-ct2": {
			dir: "testdata/data/g1t/cl-1",
			ct:  "ct-1-2",
			cfg: mustLoadConfig("testdata/configs/ct-1-2.yaml"),
		},

		"happy-cl-2": {
			dir: "testdata/data/g1t/cl-2",
			ct:  "ct-2-1",
			cfg: mustLoadConfig("testdata/configs/ct-2-1.yaml"),
		},

		"toast": {
			dir: "/tmp/data/g1t",
			ct:  "ct-test-1",
			cfg: mustLoadConfig("testdata/configs/def_ct.yaml"),
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			assert.NotNil(t, u.cfg, "test config must not be nil")
			if u.cfg == nil {
				return
			}

			if strings.Index(u.dir, "/tmp") == 0 {
				require.NoError(t, ensureDir(u.dir))
			}

			// when
			cfg, err := data.NewDir(u.dir).Load(u.ct)

			// then
			assert.Equal(t, u.err, err)
			if u.err == nil {
				assert.Equal(t, u.cfg, cfg)
			}
		})
	}
}

// Helpers...

func ensureDir(d string) error {
	if _, err := os.Stat(d); err == nil {
		if e := os.RemoveAll(d); e != nil {
			return e
		}
	}

	return os.MkdirAll(d, 0o700)
}

func mustLoadConfig(cfg string) *data.Config {
	bb, err := os.ReadFile(cfg)
	if err != nil {
		return nil
	}
	var ct data.Config
	if err = yaml.Unmarshal(bb, &ct); err != nil {
		return nil
	}

	return &ct
}
