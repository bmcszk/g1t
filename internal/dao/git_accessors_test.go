// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/resource"
)

func TestAccessorFor_ResolvesEveryGitAddress(t *testing.T) {
	for _, address := range gitAddresses() {
		t.Run(address, func(t *testing.T) {
			// when
			acc, err := dao.AccessorFor(nil, resource.GVR(address))

			// then
			require.NoError(t, err)
			assert.Equal(t, resource.GVR(address), acc.GVR())
			_, generic := acc.(*dao.Resource)
			assert.False(t, generic, "%s fell back to the generic reader", address)
		})
	}
}

func TestAccessorFor_FallsBackToGenericForUnregistered(t *testing.T) {
	// when
	acc, err := dao.AccessorFor(nil, resource.GVR("git/unknown"))

	// then
	require.NoError(t, err)
	_, generic := acc.(*dao.Resource)
	assert.True(t, generic)
}

func TestGitAccessors_RejectEmptyWorktree(t *testing.T) {
	for _, address := range gitAddresses() {
		t.Run(address, func(t *testing.T) {
			// when
			_, err := gitAccessor(t, address).List(t.Context(), "  ")

			// then
			require.Error(t, err)
			assert.Contains(t, err.Error(), "empty worktree path")
		})
	}
}

func gitAddresses() []string {
	return []string{"git/branches", "git/remotes", "git/tags", "git/commits", "git/status", "git/stashes", "git/reflog", "git/tree", "git/blob", "git/worktrees"}
}
