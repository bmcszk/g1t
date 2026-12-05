// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/view"
)

func TestAppNew(t *testing.T) {
	// The app writes aliases/context configs relative to the config dirs.
	t.Setenv(config.K9sEnvConfigDir, t.TempDir())
	require.NoError(t, config.InitLocs())
	a := view.NewApp(config.NewConfig())
	_ = a.Init("blee", 10)

	// 12 bindings up to t4_3 plus the app-level Undo and Redo this wave adds.
	assert.Equal(t, 16, a.GetActions().Len())
}
