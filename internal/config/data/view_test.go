// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package data_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bmcszk/g1t/internal/config/data"
)

func TestViewValidate(t *testing.T) {
	v := data.NewView()

	v.Validate()
	assert.Equal(t, "commits", v.Active)

	v.Active = "fred"
	v.Validate()
	assert.Equal(t, "fred", v.Active)
}

func TestViewValidateBlank(t *testing.T) {
	var v data.View
	v.Validate()
	assert.Equal(t, "commits", v.Active)
}
