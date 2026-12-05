// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package config_test

import (
	"maps"
	"os"
	"path"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/config/data"
)

func TestAliasClear(t *testing.T) {
	a := testAliases()
	a.Clear()

	assert.Empty(t, slices.Collect(maps.Keys(a.Alias)))
}

func TestAliasKeys(t *testing.T) {
	a := testAliases()
	kk := maps.Keys(a.Alias)

	assert.Equal(t, []string{"a1", "a11", "a2", "a3"}, slices.Sorted(kk))
}

func TestAliasShortNames(t *testing.T) {
	a := testAliases()
	ess := config.ShortNames{
		"one":   []string{"a1", "a11"},
		"two":   []string{"a2"},
		"three": []string{"a3"},
	}
	ss := a.ShortNames()
	assert.Len(t, ss, len(ess))
	for k, v := range ss {
		v1, ok := ess[k]
		assert.True(t, ok, "missing: %q", k)
		slices.Sort(v)
		assert.Equal(t, v1, v)
	}
}

func TestAliasDefine(t *testing.T) {
	type aliasDef struct {
		target  string
		aliases []string
	}

	uu := map[string]struct {
		aliases            []aliasDef
		registeredCommands map[string]string
	}{
		"simple": {
			aliases: []aliasDef{
				{
					target:  "one",
					aliases: []string{"blee", "duh"},
				},
			},
			registeredCommands: map[string]string{
				"blee": "one",
				"duh":  "one",
			},
		},
		"duplicates": {
			aliases: []aliasDef{
				{
					target:  "one",
					aliases: []string{"blee", "duh"},
				}, {
					target:  "two",
					aliases: []string{"blee", "duh", "fred", "zorg"},
				},
			},
			registeredCommands: map[string]string{
				"blee": "one",
				"duh":  "one",
				"fred": "two",
				"zorg": "two",
			},
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			configAlias := config.NewAliases()
			for _, aliases := range u.aliases {
				for _, a := range aliases.aliases {
					configAlias.Define(aliases.target, a)
				}
			}
			for alias, target := range u.registeredCommands {
				v, ok := configAlias.Get(alias)
				assert.True(t, ok)
				assert.Equal(t, target, v, "Wrong command for alias "+alias)
			}
		})
	}
}

func TestAliasesLoad(t *testing.T) {
	config.AppConfigDir = "testdata/aliases"
	a := config.NewAliases()
	require.NoError(t, a.Load(path.Join(config.AppConfigDir, "plain.yaml")))

	// The built-in k8s alias table died with the resource model; only file entries remain.
	assert.Len(t, a.Alias, 9)
}

func TestAliasesLoadFileInvalidYAML(t *testing.T) {
	f := path.Join(t.TempDir(), "aliases.yaml")
	require.NoError(t, os.WriteFile(f, []byte("aliases: [\n"), 0o600))

	a := testAliases()
	require.Error(t, a.LoadFile(f))

	done := make(chan struct{})
	go func() {
		defer close(done)
		_, ok := a.Get("a1")
		assert.True(t, ok)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("aliases are still locked after a failed load")
	}
}

func TestAliasesSave(t *testing.T) {
	require.NoError(t, data.EnsureFullPath("/tmp/test-aliases", data.DefaultDirMod))
	defer require.NoError(t, os.RemoveAll("/tmp/test-aliases"))

	config.AppAliasesFile = "/tmp/test-aliases/aliases.yaml"
	a := testAliases()
	c := len(a.Alias)

	assert.Len(t, a.Alias, c)
	require.NoError(t, a.Save())
	require.NoError(t, a.LoadFile(config.AppAliasesFile))
	assert.Len(t, a.Alias, c)
}

// TestAliasResolve covers plain alias resolution; the chained GVR/namespace resolver
// died with the k8s resource model (delete-only strip, t1_2).
func TestAliasResolve(t *testing.T) {
	// given
	a := config.NewAliases()
	a.Define("v1/pods", "po")

	// when
	target, ok := a.Resolve("po")

	// then
	require.True(t, ok)
	assert.Equal(t, "v1/pods", target)

	_, ok = a.Resolve("unknown")
	assert.False(t, ok)
}

// Helpers...

func testAliases() *config.Aliases {
	a := config.NewAliases()
	a.Alias["a1"] = "one"
	a.Alias["a11"] = "one"
	a.Alias["a2"] = "two"
	a.Alias["a3"] = "three"

	return a
}
