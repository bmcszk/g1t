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
