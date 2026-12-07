// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitpipe_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/gitpipe"
)

func TestBlame_ParsesEveryLine(t *testing.T) {
	// given
	f := newFixture(t)

	// when
	rows, err := gitpipe.Blame(context.Background(), f.repo, f.second, "d.txt")

	// then
	require.NoError(t, err)
	want := []gitpipe.BlameRow{
		{LineNo: 1, SHA: f.base, Author: "G1t Test", Date: fixtureTime(), Text: "one"},
		{LineNo: 2, SHA: f.second, Author: "G1t Test", Date: fixtureTime(), Text: "TWO"},
		{LineNo: 3, SHA: f.base, Author: "G1t Test", Date: fixtureTime(), Text: "three"},
		{LineNo: 4, SHA: f.base, Author: "G1t Test", Date: fixtureTime(), Text: "four"},
	}
	assert.Equal(t, want, rows)
}

func TestBlame_ReportsUnknownPath(t *testing.T) {
	// given
	f := newFixture(t)

	// when
	_, err := gitpipe.Blame(context.Background(), f.repo, f.second, "no-such-file.txt")

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no-such-file.txt")
}

func TestBlame_ReportsUnknownRev(t *testing.T) {
	// given
	f := newFixture(t)

	// when
	_, err := gitpipe.Blame(context.Background(), f.repo, "no-such-rev", "d.txt")

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no-such-rev")
}

func fixtureTime() time.Time {
	return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
}
