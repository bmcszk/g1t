// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/view"
)

func TestDir(t *testing.T) {
	v := view.NewDir("/fred")

	require.NoError(t, v.Init(makeCtx(t)))
	assert.Equal(t, "dir", v.Name())
	// The apply/delete manifest actions died with the k8s exec path, and the phantom sort keys left the shared table.
	assert.Len(t, v.Hints(), 3)
}
