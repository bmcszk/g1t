// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/resource"
)

func TestCommand_RegistersTheSecondaryViewsAndTheirShortNames(t *testing.T) {
	// given
	dir := t.TempDir()
	c := NewCommand(newViewApp(t))

	// when
	err := c.Init(filepath.Join(dir, "aliases.yaml"))

	// then
	require.NoError(t, err)
	for short, gvr := range map[string]resource.GVR{
		"branches":        branchesCmd,
		"remotes":         remotesCmd,
		"remote-branches": remoteBranchesCmd,
		"tags":            tagsCmd,
		"stashes":         stashesCmd,
		"reflog":          reflogCmd,
		"tree":            treeCmd,
		"blob":            blobCmd,
		"blame":           blameCmd,
		"worktrees":       worktreesCmd,
	} {
		target, ok := c.alias.Resolve(short)
		require.Truef(t, ok, "%q must resolve", short)
		require.Equal(t, gvr, resource.GVR(target))
		require.NotNil(t, customViewers[gvr], "%s needs a registered viewer", gvr)
	}
}
