// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package git

import (
	"context"
	"fmt"
	"os"
	"slices"
	"strings"
)

// baseEnv keeps git headless and lock-free; GIT_PAGER beats a --no-pager flag because it also reaches git's children.
var baseEnv = []string{
	"GIT_PAGER=cat",
	"GIT_TERMINAL_PROMPT=0",
	"GIT_OPTIONAL_LOCKS=0",
}

// Repo is one git worktree; every command runs with it as the working directory.
type Repo struct {
	Path string
}

// Command starts a git invocation in the repo.
func (r Repo) Command(args ...string) *Command {
	cmd := &Command{path: r.Path}

	return cmd.Append(args...)
}

// Version probes the git binary the repo would run.
func (r Repo) Version(ctx context.Context) (Version, error) {
	out, err := r.Command("--version").Output(ctx)
	if err != nil {
		return Version{}, err
	}

	return ParseVersion(string(out))
}

// Command is one assembled git invocation.
type Command struct {
	path  string
	args  []string
	env   []string
	stdin []byte
	err   error
}

// Stdin feeds bytes to the command's standard input, which is how a patch reaches `git apply` on its standard input
// instead of a file named on the command line.
func (c *Command) Stdin(data []byte) *Command {
	c.stdin = data

	return c
}

// Append adds arguments verbatim: no shell is involved, and empty or NUL-bearing arguments are rejected as unusable.
func (c *Command) Append(args ...string) *Command {
	for _, arg := range args {
		switch {
		case arg == "":
			c.reject(fmt.Errorf("git argument: empty argument"))
		case strings.ContainsRune(arg, 0):
			c.reject(fmt.Errorf("git argument %q: NUL byte", arg))
		default:
			c.args = append(c.args, arg)
		}
	}

	return c
}

// Env adds KEY=VALUE pairs to the invocation environment, overriding the load-bearing set by key.
func (c *Command) Env(vars ...string) *Command {
	for _, pair := range vars {
		if key, _, ok := strings.Cut(pair, "="); !ok || key == "" {
			c.reject(fmt.Errorf("git env %q: want KEY=VALUE", pair))
		} else if strings.ContainsRune(pair, 0) {
			c.reject(fmt.Errorf("git env %q: NUL byte", key))
		} else {
			c.env = append(c.env, pair)
		}
	}

	return c
}

// Args returns the assembled git arguments.
func (c *Command) Args() []string {
	return slices.Clone(c.args)
}

// Environ returns the full environment the invocation hands to git, with one entry per key.
func (c *Command) Environ() []string {
	env := append(os.Environ(), baseEnv...)

	return dedupeEnv(append(env, c.env...))
}

// PorcelainV2 selects status porcelain v2 with branch headers and NUL-terminated records.
func (c *Command) PorcelainV2() *Command {
	return c.Append("--porcelain=v2", "--branch", "-z")
}

// Nul selects NUL-terminated records in place of newline-terminated ones.
func (c *Command) Nul() *Command {
	return c.Append("-z")
}

func (c *Command) reject(err error) {
	if c.err == nil {
		c.err = err
	}
}

func (c *Command) line() string {
	return strings.Join(append([]string{"git"}, c.args...), " ")
}

func dedupeEnv(env []string) []string {
	seen := make(map[string]struct{}, len(env))
	unique := make([]string, 0, len(env))
	for i := len(env) - 1; i >= 0; i-- {
		key, _, _ := strings.Cut(env[i], "=")
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		unique = append(unique, env[i])
	}
	slices.Reverse(unique)

	return unique
}
