// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package git_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/git"
)

func TestVersionCache_ProbesRepoOnce(t *testing.T) {
	// given
	f := newFixture(t)
	probes := newProbeCounter(t)
	cache := new(git.VersionCache)

	// when
	first, err := cache.Version(context.Background(), f.repo)
	require.NoError(t, err)
	second, err := cache.Version(context.Background(), f.repo)

	// then
	require.NoError(t, err)
	assert.Equal(t, first, second)
	assert.Equal(t, 1, probes.count(t))
}

func TestVersionCache_RetriesFailedProbe(t *testing.T) {
	// given
	f := newFixture(t)
	probes := newProbeCounter(t)
	t.Setenv("G1T_FAKE_GIT_BROKEN", "1")
	cache := new(git.VersionCache)

	// when
	_, firstErr := cache.Version(context.Background(), f.repo)
	_, secondErr := cache.Version(context.Background(), f.repo)

	// then
	require.Error(t, firstErr)
	require.Error(t, secondErr)
	assert.Equal(t, 2, probes.count(t))
}

// probeCounter puts a counting git wrapper first on PATH; every git invocation appends its arguments to one log file.
type probeCounter struct {
	logPath string
}

func newProbeCounter(t *testing.T) *probeCounter {
	t.Helper()

	realGit, err := exec.LookPath("git")
	require.NoError(t, err)

	dir := t.TempDir()
	logPath := filepath.Join(dir, "calls.log")
	script := "#!/bin/sh\n" +
		"printf '%s\\n' \"$*\" >> \"$G1T_FAKE_GIT_LOG\"\n" +
		"if [ \"$1\" = \"--version\" ] && [ -n \"$G1T_FAKE_GIT_BROKEN\" ]; then\n" +
		"  echo 'fake git is broken' >&2\n" +
		"  exit 1\n" +
		"fi\n" +
		"exec \"$G1T_REAL_GIT\" \"$@\"\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0o600))
	require.NoError(t, os.Chmod(filepath.Join(dir, "git"), 0o700))

	t.Setenv("G1T_FAKE_GIT_LOG", logPath)
	t.Setenv("G1T_REAL_GIT", realGit)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	_, err = git.ResolveBinary(filepath.Join(dir, "git"))
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := git.ResolveBinary(realGit)
		require.NoError(t, err)
	})

	return &probeCounter{logPath: logPath}
}

func (p *probeCounter) count(t *testing.T) int {
	t.Helper()

	raw, err := os.ReadFile(p.logPath)
	if err != nil {
		if os.IsNotExist(err) {
			return 0
		}
		require.NoError(t, err)
	}

	lines := strings.Count(string(raw), "\n")

	return lines
}
