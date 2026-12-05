// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitpipe_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/git"
	"github.com/bmcszk/g1t/internal/gitpipe"
)

const fixtureDate = "2026-01-02T03:04:05Z"

func TestMain(m *testing.M) {
	for key, value := range map[string]string{
		"GIT_CONFIG_GLOBAL":   os.DevNull,
		"GIT_CONFIG_NOSYSTEM": "1",
		"GIT_AUTHOR_DATE":     fixtureDate,
		"GIT_COMMITTER_DATE":  fixtureDate,
	} {
		if err := os.Setenv(key, value); err != nil {
			fmt.Fprintf(os.Stderr, "set %s: %v\n", key, err)
			os.Exit(1)
		}
	}

	os.Exit(m.Run())
}

// fixture is one throwaway worktree with the pinned history every pipeline golden reads.
type fixture struct {
	t *testing.T

	dir  string
	repo git.Repo

	base       string
	second     string
	whitespace string
	empty      string
	merge      string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()

	f := &fixture{t: t, dir: t.TempDir()}
	f.repo = git.Repo{Path: f.dir}
	f.git("init", "-q")
	f.git("symbolic-ref", "HEAD", "refs/heads/main")
	f.configure()
	f.writeBase()
	f.base = f.commitAll("base commit")
	f.writeSecond()
	f.second = f.commitAll("second commit", "body one\nbody two")
	f.writeWhitespace()
	f.whitespace = f.commitAll("whitespace only")
	f.empty = f.commitAll("empty commit")
	f.mergeCommit()
	f.leaveWorktreeChanges()

	return f
}

func (f *fixture) configure() {
	f.git("config", "user.name", "G1t Test")
	f.git("config", "user.email", "test@example.com")
	f.git("config", "color.ui", "false")
	f.git("config", "diff.noprefix", "false")
	f.git("config", "core.abbrev", "7")
}

func (f *fixture) writeBase() {
	f.write("a.txt", numberedLines(20))
	f.write("b.txt", "one\ntwo")
	f.write("d.txt", "one\ntwo\nthree\nfour\n")
	f.write("s.txt", "s-one\n")
	f.write("w.txt", "w-one\n")
	f.write("raw.bin", "\x00alpha\x00beta\n")
}

func (f *fixture) writeSecond() {
	f.write("a.txt", replaceLines(numberedLines(20), map[int]string{2: "LINE02", 15: "LINE15"}))
	f.write("b.txt", "one\nTWO")
	f.write("d.txt", replaceLines("one\ntwo\nthree\nfour\n", map[int]string{2: "TWO"}))
}

func (f *fixture) writeWhitespace() {
	f.write("a.txt", replaceLines(f.read("a.txt"), map[int]string{4: "line04  "}))
}

func (f *fixture) mergeCommit() {
	f.git("checkout", "-q", "-b", "side")
	f.write("side.txt", "side\n")
	f.commitAll("side work")
	f.git("checkout", "-q", "main")
	f.write("main.txt", "main\n")
	f.commitAll("main work")
	f.git("merge", "-q", "--no-ff", "-m", "merge side", "side")
	f.merge = f.head()
}

// leaveWorktreeChanges leaves one staged and one unstaged change so the two worktree sources cannot pass for each other.
func (f *fixture) leaveWorktreeChanges() {
	f.write("s.txt", "s-two\n")
	f.git("add", "s.txt")
	f.write("w.txt", "w-two\n")
}

func (f *fixture) git(args ...string) {
	f.t.Helper()

	cmd := exec.CommandContext(context.Background(), "git", args...)
	cmd.Dir = f.dir
	out, err := cmd.CombinedOutput()
	require.NoError(f.t, err, "git %v: %s", args, out)
}

// output runs git and returns standard output only, for references a test compares against.
func (f *fixture) output(args ...string) string {
	f.t.Helper()

	cmd := exec.CommandContext(context.Background(), "git", args...)
	cmd.Dir = f.dir
	out, err := cmd.Output()
	require.NoError(f.t, err, "git %v", args)

	return string(out)
}

func (f *fixture) head() string {
	f.t.Helper()

	return strings.TrimSpace(f.output("rev-parse", "HEAD"))
}

func (f *fixture) write(name, content string) {
	f.t.Helper()

	path := filepath.Join(f.dir, name)
	require.NoError(f.t, os.MkdirAll(filepath.Dir(path), 0o750))
	require.NoError(f.t, os.WriteFile(path, []byte(content), 0o600))
}

func (f *fixture) read(name string) string {
	f.t.Helper()

	raw, err := os.ReadFile(filepath.Join(f.dir, name))
	require.NoError(f.t, err)

	return string(raw)
}

// commitAll commits every change and returns the new commit; each extra message part becomes a paragraph.
func (f *fixture) commitAll(message string, body ...string) string {
	f.t.Helper()

	args := []string{"commit", "-q", "--allow-empty", "-m", message}
	for _, part := range body {
		args = append(args, "-m", part)
	}
	f.git("add", "-A")
	f.git(args...)

	return f.head()
}

func numberedLines(count int) string {
	var out strings.Builder
	for i := 1; i <= count; i++ {
		fmt.Fprintf(&out, "line%02d\n", i)
	}

	return out.String()
}

// replaceLines rewrites the numbered 1-based lines listed in changes, keeping every other line and the trailing newline.
func replaceLines(content string, changes map[int]string) string {
	lines := strings.Split(strings.TrimRight(content, "\n"), "\n")
	for number, text := range changes {
		lines[number-1] = text
	}

	return strings.Join(lines, "\n") + "\n"
}

// bodyRows renders body rows as their display line, so an assertion reads like the diff body.
func bodyRows(lines []gitpipe.DiffLine) []string {
	rows := make([]string, 0, len(lines))
	for _, line := range lines {
		if line.Kind == gitpipe.DiffFileHdr || line.Kind == gitpipe.DiffHunkHdr {
			continue
		}
		rows = append(rows, line.Raw())
	}

	return rows
}

// hunkHeaders renders the hunk header rows, the only rows that carry hunk boundaries.
func hunkHeaders(lines []gitpipe.DiffLine) []string {
	headers := make([]string, 0, len(lines))
	for _, line := range lines {
		if line.Kind == gitpipe.DiffHunkHdr {
			headers = append(headers, line.Text)
		}
	}

	return headers
}

// fileHeaders renders the file header rows, the only rows that name a path.
func fileHeaders(lines []gitpipe.DiffLine) []string {
	headers := make([]string, 0, len(lines))
	for _, line := range lines {
		if line.Kind == gitpipe.DiffFileHdr {
			headers = append(headers, line.Text)
		}
	}

	return headers
}

// repo is a throwaway worktree whose bytes a test writes directly, for the payloads the pinned fixture cannot carry:
// CRLF content, a binary blob, and files that end without a newline.
type repo struct {
	t   *testing.T
	dir string
}

func newRepo(t *testing.T) *repo {
	t.Helper()
	r := &repo{t: t, dir: t.TempDir()}
	for _, args := range [][]string{
		{"init", "-q"},
		{"symbolic-ref", "HEAD", "refs/heads/main"},
		{"config", "user.name", "G1t Test"},
		{"config", "user.email", "test@example.com"},
		{"config", "commit.gpgsign", "false"},
	} {
		r.git(args...)
	}

	return r
}

func (r *repo) git(args ...string) string {
	r.t.Helper()

	cmd := exec.CommandContext(context.Background(), "git", args...)
	cmd.Dir = r.dir
	out, err := cmd.Output()
	require.NoError(r.t, err, "git %v: %s", args, out)

	return string(out)
}

func (r *repo) write(name, content string) {
	r.t.Helper()
	require.NoError(r.t, os.WriteFile(filepath.Join(r.dir, name), []byte(content), 0o600))
}

func (r *repo) commitAll() {
	r.t.Helper()
	r.git("add", "-A")
	r.git("commit", "-q", "--allow-empty", "-m", "base commit")
}
