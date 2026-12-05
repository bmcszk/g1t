// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package git_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCommandRunAttached_ReturnsNilOnSuccess(t *testing.T) {
	// given
	f := newFixture(t)
	f.write("a.txt", "content\n")

	// when
	err := f.repo.Command("add", "a.txt").RunAttached(context.Background())

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"a.txt"}, strings.Split(strings.TrimSpace(f.run("diff", "--cached", "--name-only")), "\n"))
}

func TestCommandRunAttached_ReportsExitErrorWithStderr(t *testing.T) {
	// given
	f := newFixture(t)

	// when
	err := f.repo.Command("rev-parse", "--verify", "refs/heads/no-such-branch").RunAttached(context.Background())

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "rev-parse")
	assert.Contains(t, err.Error(), "fatal")
}
