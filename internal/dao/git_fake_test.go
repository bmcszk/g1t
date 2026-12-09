// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/git"
)

// fakeGit puts a recording git wrapper first on PATH; it can also answer `--version` with a made-up release.
type fakeGit struct {
	logPath string
}

func newFakeGit(t *testing.T, version string) *fakeGit {
	t.Helper()

	realGit, err := exec.LookPath("git")
	require.NoError(t, err)

	dir := t.TempDir()
	fake := &fakeGit{logPath: filepath.Join(dir, "calls.log")}
	script := "#!/bin/sh\n" +
		"printf '%s\\n' \"$*\" >> \"$G1T_FAKE_GIT_LOG\"\n" +
		"if [ \"$1\" = \"--version\" ] && [ -n \"$G1T_FAKE_GIT_VERSION\" ]; then\n" +
		"  echo \"git version $G1T_FAKE_GIT_VERSION\"\n" +
		"  exit 0\n" +
		"fi\n" +
		"exec \"$G1T_REAL_GIT\" \"$@\"\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0o600))
	require.NoError(t, os.Chmod(filepath.Join(dir, "git"), 0o700))

	t.Setenv("G1T_FAKE_GIT_LOG", fake.logPath)
	t.Setenv("G1T_FAKE_GIT_VERSION", version)
	t.Setenv("G1T_REAL_GIT", realGit)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	_, err = git.ResolveBinary(filepath.Join(dir, "git"))
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := git.ResolveBinary(realGit)
		require.NoError(t, err)
	})

	return fake
}

func (f *fakeGit) count(t *testing.T, prefix string) int {
	t.Helper()

	raw, err := os.ReadFile(f.logPath)
	if err != nil {
		if os.IsNotExist(err) {
			return 0
		}
		require.NoError(t, err)
	}

	count := 0
	for line := range strings.SplitSeq(string(raw), "\n") {
		if strings.HasPrefix(line, prefix) {
			count++
		}
	}

	return count
}
