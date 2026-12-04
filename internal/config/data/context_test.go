// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package data_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bmcszk/g1t/internal/config/data"
)

func TestClusterValidate(t *testing.T) {
	// given
	c := data.NewContext()
	c.ClusterName = "cl-1"

	// when
	c.Validate()

	// then
	assert.Equal(t, data.DefaultView, c.View.Active)
	assert.Equal(t, "default", c.Namespace.Active)
	assert.Len(t, c.Namespace.Favorites, 1)
	assert.Equal(t, []string{"default"}, c.Namespace.Favorites)
}

func TestClusterValidateFillsBlanks(t *testing.T) {
	// given
	c := data.NewContext()
	c.Namespace, c.View = nil, nil

	// when
	c.Validate()

	// then
	assert.NotNil(t, c.Namespace)
	assert.NotNil(t, c.View)
	assert.Equal(t, "default", c.Namespace.Active)
}
