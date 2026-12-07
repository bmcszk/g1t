// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/gitops"
)

func TestParseConflicts_SplitsTextBlocksAndSkipsTheBaseSection(t *testing.T) {
	// given a diff3-style conflicted file with two blocks
	content := conflictedFile()

	// when
	parts, err := gitops.ParseConflicts(content)

	// then the literal text and both blocks come out in file order, and the base section is dropped
	require.NoError(t, err)
	require.Len(t, parts, 5)
	assert.Equal(t, []string{"top\n"}, parts[0].Lines)
	require.NotNil(t, parts[1].Block)
	assert.Equal(t, []string{"ours one\n"}, parts[1].Block.Ours)
	assert.Equal(t, []string{"theirs one\n"}, parts[1].Block.Theirs)
	assert.Equal(t, []string{"middle\n"}, parts[2].Lines)
	require.NotNil(t, parts[3].Block)
	assert.Equal(t, []string{"ours two\n"}, parts[3].Block.Ours)
	assert.Equal(t, []string{"theirs two\n"}, parts[3].Block.Theirs)
	assert.Equal(t, []string{"bottom\n"}, parts[4].Lines)
}

func TestParseConflicts_RefusesAFileWithoutMarkers(t *testing.T) {
	// given a file that is not in conflict
	// when
	_, err := gitops.ParseConflicts("plain\n")

	// then
	require.ErrorIs(t, err, gitops.ErrNoConflicts)
}

func TestParseConflicts_RefusesAnUnterminatedBlock(t *testing.T) {
	// given a block whose closing marker is missing
	// when
	_, err := gitops.ParseConflicts("<<<<<<< HEAD\nours\n=======\ntheirs\n")

	// then
	require.ErrorIs(t, err, gitops.ErrMalformedConflict)
}

func TestResolveConflicts_KeepsTheOursSide(t *testing.T) {
	// given
	parts := requireParts(t)

	// when
	resolved, err := gitops.ResolveConflicts(parts, []gitops.ConflictSide{gitops.SideOurs, gitops.SideOurs})

	// then
	require.NoError(t, err)
	assert.Equal(t, "top\nours one\nmiddle\nours two\nbottom\n", resolved)
}

func TestResolveConflicts_KeepsTheTheirsSide(t *testing.T) {
	// given
	parts := requireParts(t)

	// when
	resolved, err := gitops.ResolveConflicts(parts, []gitops.ConflictSide{gitops.SideTheirs, gitops.SideTheirs})

	// then
	require.NoError(t, err)
	assert.Equal(t, "top\ntheirs one\nmiddle\ntheirs two\nbottom\n", resolved)
}

func TestResolveConflicts_KeepsBothSidesOursFirst(t *testing.T) {
	// given
	parts := requireParts(t)

	// when
	resolved, err := gitops.ResolveConflicts(parts, []gitops.ConflictSide{gitops.SideBoth, gitops.SideBoth})

	// then
	require.NoError(t, err)
	assert.Equal(t, "top\nours one\ntheirs one\nmiddle\nours two\ntheirs two\nbottom\n", resolved)
}

func TestResolveConflicts_RefusesAMissingChoice(t *testing.T) {
	// given two blocks but one choice
	parts := requireParts(t)

	// when
	_, err := gitops.ResolveConflicts(parts, []gitops.ConflictSide{gitops.SideOurs})

	// then
	require.ErrorIs(t, err, gitops.ErrConflictChoiceCount)
}

func requireParts(t *testing.T) []gitops.ConflictPart {
	t.Helper()
	parts, err := gitops.ParseConflicts(conflictedFile())
	require.NoError(t, err)

	return parts
}

// conflictedFile is a diff3-style conflict: a text head, one block with a base section, a text middle, one block
// without it, and a text tail.
func conflictedFile() string {
	return "top\n" +
		"<<<<<<< HEAD\n" +
		"ours one\n" +
		"||||||| base\n" +
		"base one\n" +
		"=======\n" +
		"theirs one\n" +
		">>>>>>> side\n" +
		"middle\n" +
		"<<<<<<< HEAD\n" +
		"ours two\n" +
		"=======\n" +
		"theirs two\n" +
		">>>>>>> side\n" +
		"bottom\n"
}
