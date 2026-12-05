// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/model1"
)

func TestColumnSpecsValues_JQExpressionComputesOnACommitRow(t *testing.T) {
	// given
	specs := parseSpecs(t, "UP:.subject|ascii_upcase||")
	row := model1.RowValues(commitRowHeader(), &model1.Row{
		ID:     "4f2a1c9",
		Fields: []string{"*", "4f2a1c9", "commit two", "HEAD -> main", "G1t Test", "2026-01-02 00:00"},
	})

	// when
	vals := specs.values(row)

	// then
	require.Equal(t, []string{"COMMIT TWO"}, vals)
}

func TestColumnSpecsValues_JQExpressionReadsTheRowIdentity(t *testing.T) {
	// given
	specs := parseSpecs(t, "SHA:.id[0:7]||")
	row := model1.RowValues(commitRowHeader(), &model1.Row{
		ID:     "4f2a1c9beef",
		Fields: []string{"*", "4f2a1c9", "commit two", "HEAD -> main", "G1t Test", "2026-01-02 00:00"},
	})

	// when
	vals := specs.values(row)

	// then
	assert.Equal(t, []string{"4f2a1c9"}, vals)
}

func TestColumnSpecsValues_PlainNameCopiesThatColumn(t *testing.T) {
	// given
	specs := parseSpecs(t, "AUTHOR")
	row := model1.RowValues(commitRowHeader(), &model1.Row{
		ID:     "4f2a1c9",
		Fields: []string{"*", "4f2a1c9", "commit two", "HEAD -> main", "G1t Test", "2026-01-02 00:00"},
	})

	// when
	vals := specs.values(row)

	// then
	assert.Equal(t, []string{"G1t Test"}, vals)
}

func TestColumnSpecsValues_PlainNameMissingFromTheRowIsNA(t *testing.T) {
	// given
	specs := parseSpecs(t, "BRANCH")
	row := model1.RowValues(commitRowHeader(), &model1.Row{
		Fields: []string{"*", "4f2a1c9", "commit two", "HEAD -> main", "G1t Test", "2026-01-02 00:00"},
	})

	// when
	vals := specs.values(row)

	// then
	assert.Equal(t, []string{NAValue}, vals)
}

func TestColumnSpecsValues_UnmarkedSpecHasNoValue(t *testing.T) {
	// given a spec without the two-pipe jq marker, which v1 does not evaluate as a path
	specs := parseSpecs(t, "DUH:.subject")
	row := model1.RowValues(commitRowHeader(), &model1.Row{
		Fields: []string{"*", "4f2a1c9", "commit two", "HEAD -> main", "G1t Test", "2026-01-02 00:00"},
	})

	// when
	vals := specs.values(row)

	// then
	assert.Equal(t, []string{NAValue}, vals)
}

func TestColumnSpecsValues_BadJQExpressionIsNA(t *testing.T) {
	// given
	specs := parseSpecs(t, "DUH:.subject|((||")
	row := model1.RowValues(commitRowHeader(), &model1.Row{
		Fields: []string{"*", "4f2a1c9", "commit two", "HEAD -> main", "G1t Test", "2026-01-02 00:00"},
	})

	// when
	vals := specs.values(row)

	// then
	assert.Equal(t, []string{NAValue}, vals)
}

func commitRowHeader() model1.Header {
	return model1.Header{
		{Name: "GRAPH"},
		{Name: "COMMIT"},
		{Name: "SUBJECT"},
		{Name: "REFS"},
		{Name: "AUTHOR"},
		{Name: "DATE"},
	}
}

func parseSpecs(t *testing.T, cols ...string) ColumnSpecs {
	t.Helper()
	specs, err := NewColsSpecs(cols...).parseSpecs()
	require.NoError(t, err)

	return specs
}
