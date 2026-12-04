// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package model_test

import (
	"testing"

	"github.com/bmcszk/g1t/internal/model"
	"github.com/stretchr/testify/assert"
)

func TestFQN(t *testing.T) {
	// when
	allNS, namespaced := model.FQN("", "fred"), model.FQN("blee", "fred")

	// then
	assert.Equal(t, "fred", allNS)
	assert.Equal(t, "blee/fred", namespaced)
}
