// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package render_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/render"
)

const wrapIndent = "  \u21b3"

func TestWrapRows_KeepsALineThatFitsOnOneRow(t *testing.T) {
	// given one line narrower than the column
	lines := []string{"short line"}

	// when
	rows := render.WrapRows(lines, 20, wrapIndent)

	// then it stays one row, untouched
	require.Len(t, rows, 1)
	assert.Equal(t, []string{"short line"}, rows[0])
}

func TestWrapRows_KeepsALineThatIsExactlyTheColumnWidthOnOneRow(t *testing.T) {
	// given one line as wide as the column allows for a continuation
	lines := []string{strings.Repeat("x", 67)}

	// when
	rows := render.WrapRows(lines, 70, wrapIndent)

	// then it is not split at all
	require.Len(t, rows, 1)
	assert.Equal(t, lines[0], rows[0][0])
}

func TestWrapRows_IndentsEachContinuationOfALongLine(t *testing.T) {
	// given a 200-cell line, no spaces, in a column that holds 67 cells per row
	line := strings.Repeat("abcde", 40)
	require.Len(t, line, 200)

	// when
	rows := render.WrapRows([]string{line}, 70, wrapIndent)

	// then it is three physical rows whose every cell fits the column
	require.Len(t, rows, 1)
	physical := rows[0]
	require.Len(t, physical, 3)
	assert.Equal(t, line[:67], physical[0])
	assert.Equal(t, wrapIndent+line[67:134], physical[1])
	assert.Equal(t, wrapIndent+line[134:], physical[2])
	for i, row := range physical {
		assert.LessOrEqual(t, len([]rune(row)), 70, "physical row %d overflows the column", i)
	}
	// and nothing of the line is lost: every cell survives, indents aside
	assert.Equal(t, line, physical[0]+strings.TrimPrefix(physical[1], wrapIndent)+strings.TrimPrefix(physical[2], wrapIndent))
}

func TestWrapRows_PrefersAWordBoundaryOverAPlainCut(t *testing.T) {
	// given a line of words in a column that holds 7 cells of text
	lines := []string{"one two three"}

	// when
	rows := render.WrapRows(lines, 10, wrapIndent)

	// then no word is cut in half
	require.Len(t, rows, 1)
	require.Len(t, rows[0], 3)
	assert.Equal(t, "one ", rows[0][0])
	assert.Equal(t, wrapIndent+"two ", rows[0][1])
	assert.Equal(t, wrapIndent+"three", rows[0][2])
}

func TestWrapRows_PaintsOneRowPerLineWhenTheColumnCannotHoldTheIndent(t *testing.T) {
	// given a column narrower than the continuation indent
	lines := []string{"alpha", "beta"}

	// when
	rows := render.WrapRows(lines, 3, wrapIndent)

	// then every line stays on its own single row rather than becoming empty pieces
	assert.Equal(t, [][]string{{"alpha"}, {"beta"}}, rows)
}

func TestWrapRows_KeepsTheRowsOfEachLineTogether(t *testing.T) {
	// given two lines, only the second long enough to wrap
	lines := []string{"head", strings.Repeat("y", 80)}

	// when
	rows := render.WrapRows(lines, 70, wrapIndent)

	// then each line gets its own group of physical rows, in order
	require.Len(t, rows, 2)
	require.Len(t, rows[0], 1)
	require.Len(t, rows[1], 2)
	assert.Equal(t, wrapIndent+strings.Repeat("y", 13), rows[1][1])
}
