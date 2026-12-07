// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/ui"
	"github.com/bmcszk/g1t/internal/view/cmd"
)

func TestDrillChain_CommitTreeBlobBlame(t *testing.T) {
	// given a commit with a file in it
	dir := buildTreeRepo(t)
	sha := commitSHA(t, dir, "HEAD")
	t.Chdir(dir)
	a := newViewApp(t)
	require.NoError(t, a.command.run(cmd.NewInterpreter(commitShortCmd), "", true, true))
	commits, ok := a.Content.Current().(*Commits)
	require.True(t, ok)
	selectGitRow(t, commits, 1, sha[:7])

	// when the chain runs commit -> tree -> blob -> blame
	pressKey(t, commits.Actions(), ui.KeyT)
	tree, ok := a.Content.Current().(*Tree)
	require.True(t, ok)
	selectGitRow(t, tree, 0, "src/")
	pressKey(t, tree.Actions(), tcell.KeyEnter)
	sub, ok := a.Content.Current().(*Tree)
	require.True(t, ok)
	selectGitRow(t, sub, 0, "main.go")
	pressKey(t, sub.Actions(), tcell.KeyEnter)
	blob, ok := a.Content.Current().(*Blob)
	require.True(t, ok)
	pressKey(t, blob.Actions(), tcell.KeyEnter)
	blame, ok := a.Content.Current().(*Blame)
	require.True(t, ok)

	// then every hop carried the revision and the path forward
	assert.Equal(t, sha+":src", sub.GetTable().Extras)
	assert.Equal(t, sha+":src/main.go", blob.GetTable().Extras)
	assert.Equal(t, sha+":src/main.go", blame.GetTable().Extras)
	assert.Equal(t, sha[:7], blameCells(t, blame)[1])
}

func TestDrillChain_BlobTitleNamesTheFile(t *testing.T) {
	// given a tree one level above a text file
	dir := buildTreeRepo(t)
	sha := commitSHA(t, dir, "HEAD")
	t.Chdir(dir)
	a := newViewApp(t)
	require.NoError(t, a.command.run(cmd.NewInterpreter(treeShortCmd), sha+":src", true, true))
	tree, ok := a.Content.Current().(*Tree)
	require.True(t, ok)
	selectGitRow(t, tree, 0, "main.go")

	// when the tree drills into the file
	pressKey(t, tree.Actions(), tcell.KeyEnter)
	blob, ok := a.Content.Current().(*Blob)
	require.True(t, ok)

	// then the title names a file, while the view address stays git/blob
	title := blob.GetTable().GetTitle()
	assert.Contains(t, title, "git/file")
	assert.Contains(t, title, sha+":src/main.go")
	assert.NotContains(t, title, "git/blob")
	assert.Equal(t, blobCmd, blob.GVR())
}

func TestDrillChain_BlameEntersTheCommitOfTheLine(t *testing.T) {
	// given
	dir := buildTreeRepo(t)
	sha := commitSHA(t, dir, "HEAD")
	t.Chdir(dir)
	a := newViewApp(t)
	v := launchBlameIn(t, a, sha+":src/main.go")

	// when
	pressKey(t, v.Actions(), tcell.KeyEnter)

	// then
	diff, ok := a.Content.Current().(*Diff)
	require.True(t, ok)
	assert.Equal(t, sha, diff.rev)
	assert.Contains(t, diff.subject(), sha[:7])
}

func TestDrillChain_OpensEachSecondaryViewByItsShortName(t *testing.T) {
	// given
	dir := buildTreeRepo(t)
	sha := commitSHA(t, dir, "HEAD")
	t.Chdir(dir)
	a := newViewApp(t)

	// when the command port opens the views, with a tree instance naming one directory
	require.NoError(t, a.command.run(cmd.NewInterpreter(stashesShortCmd), "", true, true))
	stashes, ok := a.Content.Current().(*Stashes)
	require.True(t, ok)
	require.NoError(t, a.command.run(cmd.NewInterpreter(reflogShortCmd), "", true, true))
	reflog, ok := a.Content.Current().(*Reflog)
	require.True(t, ok)
	require.NoError(t, a.command.run(cmd.NewInterpreter(treeShortCmd), sha+":src", true, true))
	tree, ok := a.Content.Current().(*Tree)
	require.True(t, ok)
	require.NoError(t, a.command.run(cmd.NewInterpreter(blobShortCmd), sha+":README.md", true, true))
	blob, ok := a.Content.Current().(*Blob)
	require.True(t, ok)
	require.NoError(t, a.command.run(cmd.NewInterpreter(blameShortCmd), sha+":README.md", true, true))
	blame, ok := a.Content.Current().(*Blame)
	require.True(t, ok)

	// then
	assert.Equal(t, string(stashesCmd), stashes.Name())
	assert.Equal(t, string(reflogCmd), reflog.Name())
	assert.Equal(t, []string{"main.go", "util.go"}, treeColumn(tree, 0))
	assert.Equal(t, "base", strings.TrimSpace(blob.GetTable().GetCell(1, 1).Text))
	assert.Equal(t, "base", blameCells(t, blame)[4])
}
