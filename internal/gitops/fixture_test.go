// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/git"
	"github.com/bmcszk/g1t/internal/gitops"
)

const fixtureDate = "2026-01-02T03:04:05Z"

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

	os.Exit(m.Run())
}

// prompt is one question the ops layer asked the injected Confirmer or Acker.
type prompt struct {
	title  string
	body   string
	phrase string
}

// harness is one throwaway repository, its bare origin, and the answers the injected dialogs give.
type harness struct {
	repo
	bare      string
	confirm   bool
	ack       bool
	prompts   []prompt
	editor    func(path string) error
	suspend   func(run func() error) error
	suspended int
}

func newHarness(t *testing.T) *harness {
	t.Helper()

	root := t.TempDir()
	h := &harness{
		repo: repo{t: t, dir: filepath.Join(root, "work")},
		bare: filepath.Join(root, "origin.git"),
	}
	require.NoError(t, os.MkdirAll(h.dir, 0o750))
	h.gitIn(root, "init", "-q", "--bare", h.bare)
	h.gitIn(h.bare, "symbolic-ref", "HEAD", "refs/heads/main")
	h.git("init", "-q")
	h.git("symbolic-ref", "HEAD", "refs/heads/main")
	h.git("config", "user.name", "G1t Test")
	h.git("config", "user.email", "test@example.com")
	h.git("config", "commit.gpgsign", "false")
	h.write("README.md", "base\n")
	h.commitAll("base")
	h.git("remote", "add", "origin", h.bare)
	h.git("push", "-q", "-u", "origin", "main")

	return h
}

func (h *harness) ops() *gitops.Ops {
	return gitops.New(git.Repo{Path: h.dir}, gitops.Deps{
		Confirm: func(title, body string) bool {
			h.prompts = append(h.prompts, prompt{title: title, body: body})

			return h.confirm
		},
		Ack: func(title, body, phrase string) bool {
			h.prompts = append(h.prompts, prompt{title: title, body: body, phrase: phrase})

			return h.ack
		},
		Editor: func(path string) error {
			if h.editor == nil {
				return errors.New("test: no editor configured")
			}

			return h.editor(path)
		},
		Suspend: h.suspend,
	})
}

// clone makes a second worktree of the same origin, standing in for another developer pushing to it.
func (h *harness) clone() repo {
	h.t.Helper()

	dir := filepath.Join(h.t.TempDir(), "clone")
	h.gitIn(h.t.TempDir(), "clone", "-q", h.bare, dir)
	other := repo{t: h.t, dir: dir}
	other.git("config", "user.name", "G1t Other")
	other.git("config", "user.email", "other@example.com")
	other.git("config", "commit.gpgsign", "false")

	return other
}

// conflict leaves the worktree mid-merge with an unmerged path.
func (h *harness) conflict() {
	h.t.Helper()

	h.diverged()
	require.Error(h.t, h.failing("merge", "side"))
}

// diverged puts a conflicting commit on a side branch and another on main.
func (h *harness) diverged() {
	h.t.Helper()

	h.git("checkout", "-q", "-b", "side")
	h.write("README.md", "side\n")
	h.commitAll("side")
	h.git("checkout", "-q", "main")
	h.write("README.md", "main\n")
	h.commitAll("main")
}

// failing runs the command that is expected to stop with a conflict.
func (h *harness) failing(args ...string) error {
	h.t.Helper()

	cmd := exec.CommandContext(context.Background(), "git", args...)
	cmd.Dir = h.dir

	return cmd.Run()
}

// cherryPick starts a cherry-pick that conflicts, leaving the index unmerged.
func (h *harness) cherryPick(rev string) error {
	h.t.Helper()

	return h.failing("cherry-pick", rev)
}

type repo struct {
	t   *testing.T
	dir string
}

func (r repo) git(args ...string) string {
	r.t.Helper()

	return r.gitIn(r.dir, args...)
}

func (r repo) gitIn(dir string, args ...string) string {
	r.t.Helper()

	cmd := exec.CommandContext(context.Background(), "git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	require.NoError(r.t, err, "git %v: %s", args, out)

	return string(out)
}

func (r repo) write(name, content string) {
	r.t.Helper()

	path := filepath.Join(r.dir, name)
	require.NoError(r.t, os.MkdirAll(filepath.Dir(path), 0o750))
	require.NoError(r.t, os.WriteFile(path, []byte(content), 0o600))
}

func (r repo) read(name string) string {
	r.t.Helper()

	raw, err := os.ReadFile(filepath.Join(r.dir, name))
	require.NoError(r.t, err)

	return string(raw)
}

func (r repo) exists(name string) bool {
	r.t.Helper()

	_, err := os.Stat(filepath.Join(r.dir, name))

	return err == nil
}

func (r repo) commitAll(message string) {
	r.t.Helper()

	r.git("add", "-A")
	r.git("commit", "-q", "--allow-empty", "-m", message)
}

func (r repo) status() string {
	r.t.Helper()

	return strings.TrimRight(r.git("status", "--porcelain"), "\n")
}

func (r repo) head() string {
	r.t.Helper()

	return strings.TrimSpace(r.git("rev-parse", "HEAD"))
}

func (r repo) tree() string {
	r.t.Helper()

	return strings.TrimSpace(r.git("rev-parse", "HEAD^{tree}"))
}

func (r repo) indexTree() string {
	r.t.Helper()

	return strings.TrimSpace(r.git("write-tree"))
}

func (r repo) subject() string {
	r.t.Helper()

	return strings.TrimSpace(r.git("log", "-1", "--format=%s"))
}

func (r repo) branches() []string {
	r.t.Helper()

	return strings.Fields(r.git("branch", "--format=%(refname:short)"))
}

func (r repo) currentBranch() string {
	r.t.Helper()

	return strings.TrimSpace(r.git("symbolic-ref", "--short", "HEAD"))
}

func (r repo) remoteHead(branch string) string {
	r.t.Helper()

	fields := strings.Fields(r.git("ls-remote", "origin", branch))
	if len(fields) == 0 {
		return ""
	}

	return fields[0]
}

func (r repo) stashCount() int {
	r.t.Helper()

	return len(strings.Fields(r.git("stash", "list", "--format=%gd")))
}

// fakeGit puts a recording git wrapper first on PATH; it can also answer `--version` with a made-up release.
func fakeGit(t *testing.T, version string) {
	t.Helper()

	realGit, err := exec.LookPath("git")
	require.NoError(t, err)
	dir := t.TempDir()
	script := "#!/bin/sh\n" +
		"if [ \"$1\" = \"--version\" ] && [ -n \"$G1T_FAKE_GIT_VERSION\" ]; then\n" +
		"  echo \"git version $G1T_FAKE_GIT_VERSION\"\n" +
		"  exit 0\n" +
		"fi\n" +
		"exec \"$G1T_REAL_GIT\" \"$@\"\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "git"), []byte(script), 0o600))
	require.NoError(t, os.Chmod(filepath.Join(dir, "git"), 0o700))

	t.Setenv("G1T_FAKE_GIT_VERSION", version)
	t.Setenv("G1T_REAL_GIT", realGit)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	_, err = git.ResolveBinary(filepath.Join(dir, "git"))
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := git.ResolveBinary(realGit)
		require.NoError(t, err)
	})
}

// sideHistory builds a side branch of two commits that rewrite one file, and returns their object names oldest first.
// main is left where it was, so a pick of both lands on the base commit alone.
func (h *harness) sideHistory() (one, two string) {
	h.t.Helper()

	h.git("checkout", "-q", "-b", "side")
	h.write("a.txt", "one\n")
	h.commitAll("one commit")
	one = h.head()
	h.write("a.txt", "two\n")
	h.commitAll("two commit")
	two = h.head()
	h.git("checkout", "-q", "main")

	return one, two
}

// threeCommitSide builds a side branch of three commits that add one file each, so the middle one can be skipped
// without a conflict, and returns their object names oldest first.
func (h *harness) threeCommitSide() (first, second, third string) {
	h.t.Helper()

	h.git("checkout", "-q", "-b", "side")
	h.write("a.txt", "first\n")
	h.commitAll("first commit")
	first = h.head()
	h.write("b.txt", "second\n")
	h.commitAll("second commit")
	second = h.head()
	h.write("c.txt", "third\n")
	h.commitAll("third commit")
	third = h.head()
	h.git("checkout", "-q", "main")

	return first, second, third
}
