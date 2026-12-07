// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package dao_test

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/resource"
)

const fixtureDate = "2026-01-02T03:04:05Z"

var (
	fixtureRoot  string
	updateGolden = flag.Bool("update", false, "rewrite golden files")
)

func TestMain(m *testing.M) {
	for k, v := range map[string]string{
		"GIT_CONFIG_GLOBAL":   os.DevNull,
		"GIT_CONFIG_NOSYSTEM": "1",
		"GIT_AUTHOR_DATE":     fixtureDate,
		"GIT_COMMITTER_DATE":  fixtureDate,
	} {
		if err := os.Setenv(k, v); err != nil {
			fmt.Fprintf(os.Stderr, "set %s: %v\n", k, err)
			os.Exit(1)
		}
	}

	root, err := buildFixture()
	if err != nil {
		fmt.Fprintf(os.Stderr, "build git fixture: %v\n", err)
		os.Exit(1)
	}
	fixtureRoot = root

	code := m.Run()
	_ = os.RemoveAll(root)
	os.Exit(code)
}

func worktree() string {
	return filepath.Join(fixtureRoot, "work")
}

// buildFixture lays out one deterministic repository: two branches, a remote with a remote-only branch, one
// lightweight and one annotated tag, one stash entry, and a dirty worktree covering every status section.
func buildFixture() (string, error) {
	root, err := os.MkdirTemp("", "g1t-loaders-")
	if err != nil {
		return "", err
	}
	if err := populateFixture(root); err != nil {
		_ = os.RemoveAll(root)

		return "", err
	}

	return root, nil
}

func populateFixture(root string) error {
	g := &gitRunner{dir: filepath.Join(root, "work")}
	if err := os.MkdirAll(g.dir, 0o750); err != nil {
		return err
	}

	steps := []func() error{
		func() error { return g.initRepository() },
		func() error { return g.commitFile("README.md", "# g1t fixture\n", "add readme") },
		func() error { return g.commitFile("both.txt", "one\n", "add both") },
		func() error { return g.run("branch", "feature/x") },
		func() error { return g.tagReleases() },
		func() error { return g.wireRemote() },
		func() error { return g.addDevBranch() },
		func() error { return g.stashWork() },
		func() error { return g.dirtyWorktree() },
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}

	return nil
}

type gitRunner struct {
	dir string
}

func (g *gitRunner) initRepository() error {
	for _, args := range [][]string{
		{"init", "-q"},
		{"symbolic-ref", "HEAD", "refs/heads/main"},
		{"config", "user.name", "G1t Test"},
		{"config", "user.email", "test@example.com"},
		{"config", "commit.gpgsign", "false"},
		{"config", "tag.gpgSign", "false"},
		{"commit", "-q", "--allow-empty", "-m", "root commit"},
	} {
		if err := g.run(args...); err != nil {
			return err
		}
	}

	return nil
}

func (g *gitRunner) wireRemote() error {
	for _, args := range [][]string{
		{"init", "-q", "--bare", filepath.Join(g.dir, "..", "origin.git")},
		{"remote", "add", "origin", "../origin.git"},
		{"push", "-q", "-u", "origin", "main"},
		{"push", "-q", "origin", "main:release"},
		{"fetch", "-q", "origin"},
		{"remote", "set-head", "origin", "main"},
	} {
		if err := g.run(args...); err != nil {
			return err
		}
	}

	return nil
}

func (g *gitRunner) tagReleases() error {
	for _, args := range [][]string{
		{"tag", "v1.0.0"},
		{"tag", "-a", "v2.0.0", "-m", "release two"},
	} {
		if err := g.run(args...); err != nil {
			return err
		}
	}

	return nil
}

func (g *gitRunner) addDevBranch() error {
	for _, args := range [][]string{
		{"checkout", "-q", "-b", "dev", "origin/release"},
		{"branch", "--set-upstream-to", "origin/release", "dev"},
	} {
		if err := g.run(args...); err != nil {
			return err
		}
	}
	if err := g.commitFile("dev.txt", "dev work\n", "dev work"); err != nil {
		return err
	}

	return g.run("checkout", "-q", "main")
}

func (g *gitRunner) stashWork() error {
	if err := g.write("stash.txt", "stashed\n"); err != nil {
		return err
	}
	if err := g.run("add", "stash.txt"); err != nil {
		return err
	}
	if err := g.write("README.md", "# g1t fixture\nstashed\n"); err != nil {
		return err
	}

	return g.run("stash", "push", "-q", "-m", "wip")
}

func (g *gitRunner) dirtyWorktree() error {
	if err := g.write("staged.txt", "staged\n"); err != nil {
		return err
	}
	if err := g.run("add", "staged.txt"); err != nil {
		return err
	}
	if err := g.run("mv", "both.txt", "renamed.txt"); err != nil {
		return err
	}
	if err := g.write("README.md", "# g1t fixture\nstaged\n"); err != nil {
		return err
	}
	if err := g.run("add", "README.md"); err != nil {
		return err
	}
	if err := g.write("README.md", "# g1t fixture\nstaged\nunstaged\n"); err != nil {
		return err
	}

	return g.write("notes.txt", "untracked\n")
}

func (g *gitRunner) commitFile(name, content, message string) error {
	if err := g.write(name, content); err != nil {
		return err
	}
	if err := g.run("add", name); err != nil {
		return err
	}

	return g.run("commit", "-q", "-m", message)
}

func (g *gitRunner) write(name, content string) error {
	path := filepath.Join(g.dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}

	return os.WriteFile(path, []byte(content), 0o600)
}

func (g *gitRunner) run(args ...string) error {
	cmd := exec.CommandContext(context.Background(), "git", args...)
	cmd.Dir = g.dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git %v: %w: %s", args, err, out)
	}

	return nil
}

// initRepo returns a fresh empty repository at a temp path, for the edge cases the shared fixture cannot hold.
func initRepo(t *testing.T) *gitRunner {
	t.Helper()

	g := &gitRunner{dir: filepath.Join(t.TempDir(), "work")}
	require.NoError(t, os.MkdirAll(g.dir, 0o750))
	require.NoError(t, g.run("init", "-q"))
	require.NoError(t, g.run("symbolic-ref", "HEAD", "refs/heads/main"))
	require.NoError(t, g.run("config", "user.name", "G1t Test"))
	require.NoError(t, g.run("config", "user.email", "test@example.com"))
	require.NoError(t, g.run("config", "commit.gpgsign", "false"))

	return g
}

func gitAccessor(t *testing.T, address string) dao.Accessor {
	t.Helper()

	acc, err := dao.AccessorFor(nil, resource.GVR(address))
	require.NoError(t, err)

	return acc
}

func listRows(t *testing.T, address, ns string) []any {
	t.Helper()

	rows, err := gitAccessor(t, address).List(t.Context(), ns)
	require.NoError(t, err)
	require.NotEmpty(t, rows)

	return rows
}

func assertGolden(t *testing.T, name string, got any) {
	t.Helper()

	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	require.NoError(t, encoder.Encode(got))
	raw := buf.Bytes()

	path := filepath.Join("testdata", "git", name+".golden")
	if *updateGolden {
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
		require.NoError(t, os.WriteFile(path, raw, 0o600))
	}
	want, err := os.ReadFile(path)
	require.NoError(t, err, "golden %s is missing; rerun with -update", path)
	assert.Equal(t, string(want), string(raw))
}
