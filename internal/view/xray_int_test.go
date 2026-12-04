// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestXrayNew(t *testing.T) {
	v, ok := NewXray("deployments").(*Xray)
	assert.True(t, ok)

	// when
	v.CmdBuff().SetActive(true)
	v.resetCmd(nil)

	// then
	assert.False(t, v.CmdBuff().IsActive())
}
