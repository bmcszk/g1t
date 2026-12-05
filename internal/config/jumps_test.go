// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/config"
)

func TestCustomJumpsLoadsTheGitSamples(t *testing.T) {
	// given
	samples := []struct {
		file   string
		key    string
		target string
	}{
		{file: "commits.yaml", key: "git/commits", target: "git/tree"},
		{file: "status.yaml", key: "git/status", target: "git/blame"},
	}

	for _, s := range samples {
		t.Run(s.file, func(t *testing.T) {
			jumps := config.NewCustomJumps()

			// when
			require.NoError(t, jumps.Load("../../jumps/"+s.file))

			// then
			rule, ok := jumps.GetRule(s.key)
			require.True(t, ok)
			assert.Equal(t, s.target, rule.TargetGVR)
			assert.NotEmpty(t, rule.FieldSelector)
		})
	}
}

func TestCustomJumpsKeepsARuleItCannotValidate(t *testing.T) {
	// given a rule with no target, which v1 only warns about
	path := filepath.Join(t.TempDir(), "jumps.yaml")
	require.NoError(t, os.WriteFile(path, []byte("jumps:\n  git/commits:\n    fieldSelector: \"{{.id}}\"\n"), 0o600))
	jumps := config.NewCustomJumps()

	// when
	err := jumps.Load(path)

	// then
	require.NoError(t, err)
	rule, ok := jumps.GetRule("git/commits")
	require.True(t, ok)
	assert.Empty(t, rule.TargetGVR)
}
