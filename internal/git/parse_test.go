// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package git_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/git"
)

func TestSplitRecords_SplitsNulTerminatedRecords(t *testing.T) {
	tests := []struct {
		name string
		out  string
		want []string
	}{
		{name: "empty output", out: "", want: nil},
		{name: "single record", out: "a.txt\x00", want: []string{"a.txt"}},
		{name: "many records", out: "a\x00b\x00c", want: []string{"a", "b", "c"}},
		{name: "keeps spaces inside a record", out: "1 .M N... path with spaces\x00", want: []string{"1 .M N... path with spaces"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// when
			got := git.SplitRecords(tt.out)

			// then
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSplitFields_SplitsNulSeparatedFields(t *testing.T) {
	// given
	record := "refs/heads/main\x00main\x0055f164c3\x00commit"

	// when
	got := git.SplitFields(record)

	// then
	assert.Equal(t, []string{"refs/heads/main", "main", "55f164c3", "commit"}, got)
}

func TestSplitFieldRecords_SplitsLinesThenFields(t *testing.T) {
	// given
	out := "refs/heads/main\x00main\x0055f164c3\x00commit\x001767312000\n" +
		"refs/tags/v1\x00v1\x00aa11bb22\x00tag\x001767312001\n"

	// when
	got := git.SplitFieldRecords(out)

	// then
	require.Len(t, got, 2)
	assert.Equal(t, []string{"refs/heads/main", "main", "55f164c3", "commit", "1767312000"}, got[0])
	assert.Equal(t, []string{"refs/tags/v1", "v1", "aa11bb22", "tag", "1767312001"}, got[1])
}

func TestParseStatus_ReadsBranchHeaders(t *testing.T) {
	// given
	out := "# branch.oid 55f164c31267bc3b9df7baa847c913e0b989e516\x00" +
		"# branch.head main\x00" +
		"# branch.upstream origin/main\x00" +
		"# branch.ab +1 -2\x00"

	// when
	status, err := git.ParseStatus(out)

	// then
	require.NoError(t, err)
	assert.Equal(t, "55f164c31267bc3b9df7baa847c913e0b989e516", status.Branch.OID)
	assert.Equal(t, "main", status.Branch.Head)
	assert.Equal(t, "origin/main", status.Branch.Upstream)
	assert.Equal(t, 1, status.Branch.Ahead)
	assert.Equal(t, 2, status.Branch.Behind)
	assert.False(t, status.Branch.Detached)
	assert.False(t, status.Branch.Initial)
}

func TestParseStatus_MarksDetachedHead(t *testing.T) {
	// given
	out := "# branch.oid 55f164c31267bc3b9df7baa847c913e0b989e516\x00# branch.head (detached)\x00"

	// when
	status, err := git.ParseStatus(out)

	// then
	require.NoError(t, err)
	assert.True(t, status.Branch.Detached)
	assert.Empty(t, status.Branch.Head)
}

func TestParseStatus_MarksInitialCommit(t *testing.T) {
	// given
	out := "# branch.oid (initial)\x00# branch.head main\x00"

	// when
	status, err := git.ParseStatus(out)

	// then
	require.NoError(t, err)
	assert.True(t, status.Branch.Initial)
	assert.Empty(t, status.Branch.OID)
}

func TestParseStatus_ReadsStashCount(t *testing.T) {
	// given
	out := "# branch.oid 55f164c3\x00# stash 3\x00"

	// when
	status, err := git.ParseStatus(out)

	// then
	require.NoError(t, err)
	assert.Equal(t, 3, status.Branch.Stash)
}

func TestParseStatus_IgnoresUnknownHeader(t *testing.T) {
	// given
	out := "# branch.head main\x00# unknown.header whatever 42\x00"

	// when
	status, err := git.ParseStatus(out)

	// then
	require.NoError(t, err)
	assert.Equal(t, "main", status.Branch.Head)
}

func TestParseStatus_ReadsOrdinaryChange(t *testing.T) {
	// given
	out := "1 .M N... 100644 100644 100644 " +
		"5626abf0f72e58d7a153368ba57db4c673c0e171 5626abf0f72e58d7a153368ba57db4c673c0e171 a.txt\x00"

	// when
	status, err := git.ParseStatus(out)

	// then
	require.NoError(t, err)
	require.Len(t, status.Changes, 1)
	change := status.Changes[0]
	assert.Equal(t, git.ChangeOrdinary, change.Kind)
	assert.Equal(t, ".M", change.XY)
	assert.Equal(t, "N...", change.Sub)
	assert.Equal(t, "100644", change.ModeHead)
	assert.Equal(t, "100644", change.ModeIndex)
	assert.Equal(t, "100644", change.ModeWorktree)
	assert.Equal(t, "5626abf0f72e58d7a153368ba57db4c673c0e171", change.OIDHead)
	assert.Equal(t, "5626abf0f72e58d7a153368ba57db4c673c0e171", change.OIDIndex)
	assert.Equal(t, "a.txt", change.Path)
	assert.Empty(t, change.OrigPath)
	assert.Empty(t, change.Score)
}

func TestParseStatus_ReadsRenamedChangeWithOrigPath(t *testing.T) {
	// given
	out := "2 R. N... 100644 100644 100644 " +
		"f719efd430d52bcfc8566a43b2eb655688d38871 f719efd430d52bcfc8566a43b2eb655688d38871 R100 c.txt\x00b.txt\x00"

	// when
	status, err := git.ParseStatus(out)

	// then
	require.NoError(t, err)
	require.Len(t, status.Changes, 1)
	change := status.Changes[0]
	assert.Equal(t, git.ChangeRenamed, change.Kind)
	assert.Equal(t, "R.", change.XY)
	assert.Equal(t, "R100", change.Score)
	assert.Equal(t, "c.txt", change.Path)
	assert.Equal(t, "b.txt", change.OrigPath)
}

func TestParseStatus_KeepsPathAfterRename(t *testing.T) {
	// given
	out := "2 R. N... 100644 100644 100644 " +
		"f719efd430d52bcfc8566a43b2eb655688d38871 f719efd430d52bcfc8566a43b2eb655688d38871 R100 c.txt\x00b.txt\x00" +
		"? untracked.txt\x00"

	// when
	status, err := git.ParseStatus(out)

	// then
	require.NoError(t, err)
	assert.Len(t, status.Changes, 1)
	assert.Equal(t, []string{"untracked.txt"}, status.Untracked)
}

func TestParseStatus_ReadsUnmergedChange(t *testing.T) {
	// given
	out := "u UU N... 100644 100644 100644 100644 " +
		"df967b96a579e45a18b8251732d16804b2e56a55 ba2906d0666cf726c7eaadd2cd3db615dedfdf3a " +
		"2299c37978265a95cbe835a4b0f0bbf15aad5549 f.txt\x00"

	// when
	status, err := git.ParseStatus(out)

	// then
	require.NoError(t, err)
	require.Len(t, status.Changes, 1)
	change := status.Changes[0]
	assert.Equal(t, git.ChangeUnmerged, change.Kind)
	assert.Equal(t, "UU", change.XY)
	assert.Equal(t, "100644", change.ModeWorktree)
	assert.Equal(t, "f.txt", change.Path)
	assert.Equal(t, [3]git.Stage{
		{Mode: "100644", OID: "df967b96a579e45a18b8251732d16804b2e56a55"},
		{Mode: "100644", OID: "ba2906d0666cf726c7eaadd2cd3db615dedfdf3a"},
		{Mode: "100644", OID: "2299c37978265a95cbe835a4b0f0bbf15aad5549"},
	}, change.Stages)
}

func TestParseStatus_ReadsIgnoredPaths(t *testing.T) {
	// given
	out := "! build/out.bin\x00"

	// when
	status, err := git.ParseStatus(out)

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"build/out.bin"}, status.Ignored)
}

func TestParseStatus_KeepsSpaceInPath(t *testing.T) {
	// given
	out := "1 .M N... 100644 100644 100644 " +
		"5626abf0f72e58d7a153368ba57db4c673c0e171 5626abf0f72e58d7a153368ba57db4c673c0e171 dir/a file.txt\x00"

	// when
	status, err := git.ParseStatus(out)

	// then
	require.NoError(t, err)
	require.Len(t, status.Changes, 1)
	assert.Equal(t, "dir/a file.txt", status.Changes[0].Path)
}

func TestParseStatus_RejectsUnknownRecordType(t *testing.T) {
	// given
	out := "x whatever\x00"

	// when
	_, err := git.ParseStatus(out)

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown record")
}

func TestParseStatus_RejectsTruncatedOrdinaryRecord(t *testing.T) {
	// given
	out := "1 .M N... 100644\x00"

	// when
	_, err := git.ParseStatus(out)

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "1")
}

func TestParseStatus_RejectsRenameWithoutOrigPath(t *testing.T) {
	// given
	out := "2 R. N... 100644 100644 100644 " +
		"f719efd430d52bcfc8566a43b2eb655688d38871 f719efd430d52bcfc8566a43b2eb655688d38871 R100 c.txt\x00"

	// when
	_, err := git.ParseStatus(out)

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "orig path")
}
