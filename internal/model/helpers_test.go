// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bmcszk/g1t/internal/model"
)

func TestFQN(t *testing.T) {
	// when
	allNS, namespaced := model.FQN("", "fred"), model.FQN("blee", "fred")

	// then
	assert.Equal(t, "fred", allNS)
	assert.Equal(t, "blee/fred", namespaced)
}
