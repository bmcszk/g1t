// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package resource_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bmcszk/g1t/internal/resource"
)

func TestGVR_IsGitOnlyForTheRepositoryGroup(t *testing.T) {
	uu := map[resource.GVR]bool{
		"git/commits": true,
		"git/tree":    true,
		"dir":         false,
		"aliases":     false,
		"":            false,
	}
	for gvr, want := range uu {
		assert.Equal(t, want, gvr.IsGit(), string(gvr))
	}
}
