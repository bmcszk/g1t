// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/view"
)

func TestScreenDumpNew(t *testing.T) {
	po := view.NewScreenDump("screendump")

	require.NoError(t, po.Init(makeCtx(t)))
	assert.Equal(t, "screendump", po.Name())
	// The directory listing keeps Help and Toggle Wide; the phantom sort and fault keys left the shared table.
	assert.Len(t, po.Hints(), 2)
}
