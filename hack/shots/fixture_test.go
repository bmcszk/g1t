package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestFixture_PinsEveryClockToTheHistoryTable pins the reproducibility the whole set rests on: the clocks come from the
// fixture table, not from the moment the tool ran, so the commit identities are the same on every build.
func TestFixture_PinsEveryClockToTheHistoryTable(t *testing.T) {
	// given a fixture repository built from scratch
	root := t.TempDir()
	require.NoError(t, buildFixture(root))

	// when its history is read back as the seconds each commit was made at
	seconds := gitOutput(t, root, "log", "--all", "--format=%at")

	// then every commit carries the clock the table pinned
	assert.ElementsMatch(t, pinnedSeconds(t), seconds)
}

// pinnedSeconds is the clock of every fixture commit, in the shape git reports a commit's time.
func pinnedSeconds(t *testing.T) []string {
	t.Helper()
	seconds := make([]string, 0, len(fixtureHistory()))
	for _, commit := range fixtureHistory() {
		when, err := time.Parse(time.RFC3339, commit.when)
		require.NoErrorf(t, err, "parse the clock of %q", commit.subject)
		seconds = append(seconds, strconv.FormatInt(when.Unix(), 10))
	}

	return seconds
}

// TestFixture_ReplaysTheSameRepository pins the rest of the fixture: two builds are the same history and the same
// worktree, so a rebuilt fixture cannot silently change what the captured views show.
func TestFixture_ReplaysTheSameRepository(t *testing.T) {
	// given two fixture repositories built from scratch
	first, second := t.TempDir(), t.TempDir()
	require.NoError(t, buildFixture(first))
	require.NoError(t, buildFixture(second))

	// when each one's history and worktree are read back
	// then the two are the same repository
	assert.Equal(t, fixtureHistoryText(t, first), fixtureHistoryText(t, second))
	assert.Equal(t, fixtureWorktreeText(t, first), fixtureWorktreeText(t, second))
}

// TestShotSet_IconPairDiffers pins the pair's point: the two captures must be different images, or the set shows the
// toggle without showing what it toggles.
func TestShotSet_IconPairDiffers(t *testing.T) {
	// given the two committed captures of the icon toggle
	on := readShot(t, "icons-on")
	off := readShot(t, "icons-off")

	// when they are compared
	// then they differ
	assert.False(t, bytes.Equal(on, off), "the icon pair must not be the same image")
}

// readShot reads one committed capture.
func readShot(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(committedShots, name+".png"))
	require.NoErrorf(t, err, "read capture %q", name)

	return raw
}

// fixtureHistoryText is the fixture's history with its identities and dates, which is what a replay has to reproduce.
func fixtureHistoryText(t *testing.T, root string) string {
	t.Helper()

	return gitText(t, root, "log", "--all", "--format=%H", "--format=%aI", "--format=%s")
}

// fixtureWorktreeText is the fixture's worktree state, which is what the status view sections.
func fixtureWorktreeText(t *testing.T, root string) string {
	t.Helper()

	return gitText(t, root, "status", "--porcelain=v1")
}

// gitOutput reads one git command's output, line by line.
func gitOutput(t *testing.T, root string, args ...string) []string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = root
	out, err := cmd.Output()
	require.NoErrorf(t, err, "git %v", args)

	return strings.Fields(string(out))
}

// gitText reads one git command's output as a block, which is what comparing two repositories needs.
func gitText(t *testing.T, root string, args ...string) string {
	t.Helper()

	return strings.Join(gitOutput(t, root, args...), "\n")
}
