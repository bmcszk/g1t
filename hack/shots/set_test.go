package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// committedShots is the directory the README and the owner review read the set from.
const committedShots = "../../testdata/screenshots"

// TestShotSet_HoldsEveryNamedCapture fails when the tool names a capture that is not committed, which is how a new
// view or skin cannot reach the set without landing its PNG beside it.
func TestShotSet_HoldsEveryNamedCapture(t *testing.T) {
	// given the captures the tool renders

	// when the committed set is read back
	for _, c := range captures() {
		// then every named capture is there, decodes, and carries the recorded frame
		requireCommittedShot(t, c)
	}
}

// TestShotSet_NamesEachCaptureOnce keeps two captures from writing the same file.
func TestShotSet_NamesEachCaptureOnce(t *testing.T) {
	// given the captures the tool renders
	seen := make(map[string]bool, len(captures()))

	// when they are collected by name
	for _, c := range captures() {
		require.NotEmpty(t, c.name)
		require.Falsef(t, seen[c.name], "capture %q is named twice", c.name)
		seen[c.name] = true
	}

	// then every name is unique, which the loop above proved by failing on a repeat
}

// requireCommittedShot asserts that one named capture is on disk as a PNG of the frame it was drawn on.
func requireCommittedShot(t *testing.T, c *capture) {
	t.Helper()

	path := filepath.Join(committedShots, c.name+".png")
	file, err := os.Open(path)
	require.NoErrorf(t, err, "capture %q has no committed PNG at %s", c.name, path)
	defer file.Close()

	width, height := c.frameSize()
	img, err := png.Decode(file)
	require.NoErrorf(t, err, "capture %q does not decode", c.name)
	assert.Equalf(t, width*cellWidth, img.Bounds().Dx(), "capture %q width", c.name)
	assert.Equalf(t, height*cellHeight, img.Bounds().Dy(), "capture %q height", c.name)
}
