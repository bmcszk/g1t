// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package git_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/git"
)

const fixtureDate = "1767312000 +0000"

type fixture struct {
	t    *testing.T
	dir  string
	repo git.Repo
}

// newFixture shells out to the real binary directly so a broken package cannot fake its own inputs.
func newFixture(t *testing.T) *fixture {
	t.Helper()

	f := &fixture{t: t, dir: t.TempDir()}
	f.repo = git.Repo{Path: f.dir}
	f.run("init", "-q")
	f.run("symbolic-ref", "HEAD", "refs/heads/main")
	f.run("config", "user.name", "G1t Test")
	f.run("config", "user.email", "test@example.com")
	f.run("commit", "--allow-empty", "-q", "-m", "root")

	return f
}

func (f *fixture) run(args ...string) string {
	f.t.Helper()

	cmd := exec.CommandContext(context.Background(), "git", args...)
	cmd.Dir = f.dir
	cmd.Env = append(os.Environ(),
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_AUTHOR_DATE="+fixtureDate,
		"GIT_COMMITTER_DATE="+fixtureDate,
		"GIT_PAGER=cat",
	)
	out, err := cmd.CombinedOutput()
	require.NoError(f.t, err, "git %v: %s", args, out)

	return string(out)
}

func (f *fixture) write(name, content string) {
	f.t.Helper()

	path := filepath.Join(f.dir, name)
	require.NoError(f.t, os.MkdirAll(filepath.Dir(path), 0o750))
	require.NoError(f.t, os.WriteFile(path, []byte(content), 0o600))
}

func (f *fixture) commitAll(message string) {
	f.t.Helper()

	f.run("add", "-A")
	f.run("commit", "-q", "--allow-empty", "-m", message)
}

// blockStatusOnHook makes git status wait on a child process that records its pid.
func (f *fixture) blockStatusOnHook(pidFile string) {
	f.t.Helper()

	script := filepath.Join(f.dir, "fsmonitor-hook.sh")
	hook := []byte("#!/bin/sh\necho $$ > " + pidFile + "\nsleep 60\n")
	require.NoError(f.t, os.WriteFile(script, hook, 0o600))
	require.NoError(f.t, os.Chmod(script, 0o700))
	f.run("config", "core.fsmonitor", script)
}

func (f *fixture) hookPID(pidFile string) int {
	f.t.Helper()

	raw, err := os.ReadFile(pidFile)
	require.NoError(f.t, err)

	pid := 0
	for _, ch := range string(raw) {
		if ch < '0' || ch > '9' {
			break
		}
		pid = pid*10 + int(ch-'0')
	}
	require.NotZero(f.t, pid, "hook pid file %q holds no pid", pidFile)

	return pid
}
