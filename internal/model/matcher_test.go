// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package model_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bmcszk/g1t/internal/model"
)

func TestLabelQuery_MatchesEmpty(t *testing.T) {
	// given
	q := model.LabelQuery("")

	// when
	matched := q.Matches("git/commits@main")

	// then
	assert.True(t, matched)
}

func TestLabelQuery_MatchesSet(t *testing.T) {
	// given
	q := model.LabelQuery("app=web")

	// when
	matched := q.Matches("git/commits@main")

	// then
	assert.False(t, matched)
}
