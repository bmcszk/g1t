// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package sequence_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/sequence"
)

// todoFixture is the shape git writes: the instruction lines, then the comment block.
const todoFixture = `pick aaa1111 one
pick bbb2222 two
fixup ccc3333 fixup! one

# Rebase aaa1111..ccc3333 onto aaa1111 (3 commands)
#
# Commands:
# p, pick <commit> = use commit
`

func TestParse_RoundTripsGitTodo(t *testing.T) {
	// given
	todo := sequence.Parse(todoFixture)

	// when
	steps := todo.Steps()

	// then
	require.Len(t, steps, 3)
	assert.Equal(t, sequence.ActionPick, steps[0].Action)
	assert.Equal(t, "aaa1111", steps[0].Commit)
	assert.Equal(t, "one", steps[0].Subject)
	assert.Equal(t, sequence.ActionFixup, steps[2].Action)
	assert.True(t, steps[2].ReadOnly, "an autosquash marker line is read-only")
	assert.False(t, steps[0].ReadOnly)
	assert.Equal(t, todoFixture, todo.String())
}

func TestSetAction_RewritesThePickedLine(t *testing.T) {
	// given
	todo := sequence.Parse(todoFixture)

	// when
	require.NoError(t, todo.SetAction(1, sequence.ActionSquash))

	// then
	assert.Equal(t, `pick aaa1111 one
squash bbb2222 two
fixup ccc3333 fixup! one
`+commentBlock(), todo.String())
	assert.Equal(t, sequence.ActionSquash, todo.Steps()[1].Action)
}

func TestSetAction_RefusesTheAutosquashMarkerLine(t *testing.T) {
	// given
	todo := sequence.Parse(todoFixture)

	// when
	err := todo.SetAction(2, sequence.ActionPick)

	// then
	require.ErrorIs(t, err, sequence.ErrReadOnlyStep)
	assert.Equal(t, todoFixture, todo.String())
}

func TestSetAction_RefusesAnUnknownAction(t *testing.T) {
	// given
	todo := sequence.Parse(todoFixture)

	// when
	err := todo.SetAction(0, sequence.Action("rebase"))

	// then
	require.ErrorIs(t, err, sequence.ErrUnknownAction)
	assert.Equal(t, todoFixture, todo.String())
}

func TestSetAction_ReportsAMissingStep(t *testing.T) {
	// given
	todo := sequence.Parse(todoFixture)

	// when
	err := todo.SetAction(3, sequence.ActionDrop)

	// then
	require.ErrorIs(t, err, sequence.ErrNoStep)
}

func TestMoveUp_SwapsTheLineWithItsPredecessor(t *testing.T) {
	// given
	todo := sequence.Parse(todoFixture)

	// when
	require.NoError(t, todo.MoveUp(1))

	// then
	assert.Equal(t, `pick bbb2222 two
pick aaa1111 one
fixup ccc3333 fixup! one
`+commentBlock(), todo.String())
}

func TestMoveUp_AtTheTopKeepsTheList(t *testing.T) {
	// given
	todo := sequence.Parse(todoFixture)

	// when
	err := todo.MoveUp(0)

	// then
	require.ErrorIs(t, err, sequence.ErrNoNeighbor)
	assert.Equal(t, todoFixture, todo.String())
}

func TestMoveDown_SwapsTheLineWithItsSuccessor(t *testing.T) {
	// given
	todo := sequence.Parse(todoFixture)

	// when
	require.NoError(t, todo.MoveDown(0))

	// then
	assert.Equal(t, `pick bbb2222 two
pick aaa1111 one
fixup ccc3333 fixup! one
`+commentBlock(), todo.String())
}

func TestMoveDown_AtTheEndKeepsTheList(t *testing.T) {
	// given
	todo := sequence.Parse(todoFixture)

	// when
	err := todo.MoveDown(2)

	// then
	require.ErrorIs(t, err, sequence.ErrNoNeighbor)
	assert.Equal(t, todoFixture, todo.String())
}

func TestMove_RefusesTheAutosquashMarkerLine(t *testing.T) {
	// given
	todo := sequence.Parse(todoFixture)

	// when
	err := todo.MoveUp(2)

	// then
	require.ErrorIs(t, err, sequence.ErrReadOnlyStep)
	assert.Equal(t, todoFixture, todo.String())
}

func TestParse_KeepsOtherInstructionsVerbatim(t *testing.T) {
	// given
	todo := sequence.Parse("pick aaa1111 one\nexec make test\npick bbb2222 two\n")

	// when
	require.NoError(t, todo.MoveUp(1))

	// then
	require.Len(t, todo.Steps(), 2)
	assert.Equal(t, "pick bbb2222 two\npick aaa1111 one\nexec make test\n", todo.String())
}

// commentBlock is the trailing comment block of the fixture, blank separator line included, which every edit leaves alone.
func commentBlock() string {
	for i, line := range strings.Split(todoFixture, "\n") {
		if line == "" {
			return strings.Join(strings.Split(todoFixture, "\n")[i:], "\n")
		}
	}

	return ""
}
