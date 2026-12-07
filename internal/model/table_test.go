// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bmcszk/g1t/internal/model"
)

func TestTable_LabelSelector(t *testing.T) {
	// given
	tbl := model.NewTable("git/commits")

	// when
	tbl.SetLabelSelector(model.LabelQuery("app=web"))

	// then
	assert.Equal(t, model.Matcher(model.LabelQuery("app=web")), tbl.GetLabelSelector())
}

func TestTable_LabelSelectorCleared(t *testing.T) {
	// given
	tbl := model.NewTable("git/commits")
	tbl.SetLabelSelector(model.LabelQuery("app=web"))

	// when
	tbl.SetLabelSelector(nil)

	// then
	assert.Nil(t, tbl.GetLabelSelector())
}
