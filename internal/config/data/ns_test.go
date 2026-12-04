// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package data_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/config/data"
)

func TestNewNamespace(t *testing.T) {
	// when
	ns := data.NewNamespace()

	// then
	assert.Equal(t, "default", ns.Active)
	assert.Equal(t, []string{"default"}, ns.Favorites)
}

func TestNewActiveNamespaceBlank(t *testing.T) {
	// when
	ns := data.NewActiveNamespace(data.BlankNamespace)

	// then
	assert.Equal(t, "default", ns.Active)
	assert.Equal(t, []string{"default"}, ns.Favorites)
}

func TestNsTrimFavorites(t *testing.T) {
	// given
	ns := data.NewNamespace()
	allNS := []string{"ns9", "ns8", "ns7", "ns6", "ns5", "ns4", "ns3", "ns2", "ns1", "all", "default"}
	ns.Favorites = allNS

	// when
	require.NoError(t, ns.SetActive("brand-new"))

	// then
	assert.LessOrEqual(t, len(ns.Favorites), data.MaxFavoritesNS)
}

func TestNSSetActive(t *testing.T) {
	allNS := []string{"ns4", "ns3", "ns2", "ns1", "all", "default"}
	uu := []struct {
		ns  string
		fav []string
	}{
		{"all", []string{"all", "default"}},
		{"ns1", []string{"ns1", "all", "default"}},
		{"ns2", []string{"ns2", "ns1", "all", "default"}},
		{"ns3", []string{"ns3", "ns2", "ns1", "all", "default"}},
		{"ns4", allNS},
	}

	ns := data.NewNamespace()
	for _, u := range uu {
		// when
		err := ns.SetActive(u.ns)

		// then
		require.NoError(t, err)
		assert.Equal(t, u.ns, ns.Active)
		assert.Equal(t, u.fav, ns.Favorites)
	}
}

func TestNSSetActiveBlank(t *testing.T) {
	// given
	ns := data.NewNamespace()

	// when
	require.NoError(t, ns.SetActive(data.BlankNamespace))

	// then
	assert.Equal(t, data.NamespaceAll, ns.Active)
}
