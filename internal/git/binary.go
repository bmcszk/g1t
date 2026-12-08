// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package git

import (
	"errors"
	"fmt"
	"os/exec"
	"sync"
)

// DefaultBinary is the executable a session runs when nothing names another.
const DefaultBinary = "git"

// ErrNoGitBinary reports a session that found no git executable: nothing git can run, so the session shows help.
var ErrNoGitBinary = errors.New("git binary not found in PATH")

// sessionBinary holds the one git executable the process runs, so the boot landing and every invocation share the same
// answer and a missing binary is asked of PATH once instead of once per invocation.
var sessionBinary = &binaryResolver{}

// binaryResolver remembers the name looked up and what the lookup found.
type binaryResolver struct {
	mx       sync.Mutex
	path     string
	err      error
	resolved bool
}

// ResolveBinary looks the named executable up once for the session and remembers the answer; the boot calls it with the
// session's configured name, and a name PATH does not answer leaves the session without a git binary.
func ResolveBinary(name string) (string, error) {
	return sessionBinary.resolve(name)
}

// BinaryPath answers the session's git executable, resolving DefaultBinary on first use so a caller that never booted
// the app, a tool or a test, still runs git.
func BinaryPath() (string, error) {
	return sessionBinary.binary()
}

func (b *binaryResolver) resolve(name string) (string, error) {
	if name == "" {
		name = DefaultBinary
	}

	b.mx.Lock()
	defer b.mx.Unlock()

	return b.lookupLocked(name)
}

func (b *binaryResolver) binary() (string, error) {
	b.mx.Lock()
	defer b.mx.Unlock()
	if b.resolved {
		return b.path, b.err
	}

	return b.lookupLocked(DefaultBinary)
}

func (b *binaryResolver) lookupLocked(name string) (string, error) {
	path, err := exec.LookPath(name)
	if err != nil {
		err = fmt.Errorf("%w: %q", ErrNoGitBinary, name)
	}
	b.path, b.err, b.resolved = path, err, true

	return path, err
}
