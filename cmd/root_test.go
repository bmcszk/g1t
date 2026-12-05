// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package cmd

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRootVersionString(t *testing.T) {
	// given
	oldVersion := version
	t.Cleanup(func() {
		version = oldVersion
		rootCmd.Version = oldVersion
		rootCmd.SetArgs(nil)
		rootCmd.SetOut(nil)
	})
	version = "v1.2.3"
	rootCmd.Version = version
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetArgs([]string{"--version"})

	// when
	err := rootCmd.Execute()

	// then
	require.NoError(t, err)
	assert.Equal(t, "g1t version v1.2.3\n", out.String())
}

func TestRootRegistersTheNoIconsFlag(t *testing.T) {
	// given
	oldNoIcons := *k9sFlags.NoIcons
	t.Cleanup(func() {
		require.NoError(t, rootCmd.Flags().Set("no-icons", "false"))
		*k9sFlags.NoIcons = oldNoIcons
	})

	// when
	err := rootCmd.Flags().Set("no-icons", "true")

	// then
	require.NoError(t, err)
	require.NotNil(t, k9sFlags.NoIcons)
	assert.True(t, *k9sFlags.NoIcons)
}
