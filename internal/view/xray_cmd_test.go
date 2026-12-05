// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/view/cmd"
)

func TestXrayCmd_OpensTheCommitDAG(t *testing.T) {
	// given
	t.Chdir(buildCommitRepo(t, 2))
	a := newViewApp(t)

	// when
	err := a.command.run(cmd.NewInterpreter("xray"), "", true, true)

	// then
	require.NoError(t, err)
	require.NotNil(t, a.Content.Current())
	assert.Equal(t, xrayTitle, a.Content.Current().Name())
}

func TestXrayCmd_ScopesTheTreeToAPathArgument(t *testing.T) {
	// given
	t.Chdir(buildCommitRepo(t, 2))
	a := newViewApp(t)

	// when
	err := a.command.run(cmd.NewInterpreter("xray README.md"), "", true, true)

	// then
	require.NoError(t, err)
	xray, ok := a.Content.Current().(*Xray)
	require.True(t, ok)
	assert.Equal(t, "README.md", xray.instance)
}
