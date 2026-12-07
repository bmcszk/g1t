// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/model"
)

// TestRecordedScript_PulseAndXray replays the two dashboards through the real application: the pulse charts read the
// repository health and follow the repo watcher, and the xray tree walks the commit DAG and drills into a commit.
func TestRecordedScript_PulseAndXray(t *testing.T) {
	// given a disposable repository with a merged branch and a booted application on it
	dir := buildPulseRepo(t)
	t.Chdir(dir)
	e := newRecordedApp(t)

	// when the session opens the pulse view
	e.Command("pulse")

	// then every series is charted with its reading
	e.awaitView(pulseTitle)
	e.expectScreen("dirty 1", "ahead n/a", "behind n/a", "stashes 0", "unpushed n/a", "commits/7d 4")

	// when a commit lands in the repository, which the repo watcher ticks
	commitFile(t, dir, "earlier.txt", "earlier\n", "earlier work")

	// then the pulse reading follows it without another command
	e.await("the commit rate to catch up", func() bool {
		return strings.Contains(e.screenText(), "commits/7d 5")
	})

	// when enter drills the focused chart into its source view
	e.Run(keyEvent(tcell.KeyEnter))

	// then the status view of the same repository is on top, with its rows loaded
	e.awaitView(string(statusCmd))
	e.await("the status rows", func() bool { return e.rows() > 1 })

	// when the session opens the xray tree
	e.Command("xray")

	// then the DAG opens on the newest commit with the merged branch folded under it
	e.awaitView(xrayTitle)
	e.expectScreen("earlier work", "merge side (merge)")

	// when enter lands on the newest commit
	e.await("the tree cursor", func() bool { return treeCursor(e) != nil })
	e.Run(keyEvent(tcell.KeyEnter))

	// then the drill seam opens that commit's patch
	e.awaitView(string(diffCmd))
	assert.Equal(t, revParse(t, dir, "HEAD"), topValue(t, e, func(c model.Component) string { return c.(*Diff).rev }))
}

// buildPulseRepo lays out a repository with a merge, which is the shape the xray tree expands.
func buildPulseRepo(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q"},
		{"symbolic-ref", "HEAD", "refs/heads/main"},
		{"config", "user.name", "G1t Test"},
		{"config", "user.email", "test@example.com"},
		{"config", "commit.gpgsign", "false"},
	} {
		gitIn(t, dir, args...)
	}
	commitFile(t, dir, "base.txt", "base\n", "base work")
	gitIn(t, dir, "checkout", "-q", "-b", "side")
	commitFile(t, dir, "side.txt", "side\n", "side work")
	gitIn(t, dir, "checkout", "-q", "main")
	commitFile(t, dir, "main.txt", "main\n", "main work")
	gitIn(t, dir, "merge", "-q", "--no-ff", "-m", "merge side", "side")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "dirty.txt"), []byte("dirty\n"), 0o600))

	return dir
}

func commitFile(t *testing.T, dir, name, content, message string) {
	t.Helper()

	require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600))
	gitIn(t, dir, "add", name)
	gitIn(t, dir, "commit", "-q", "-m", message)
}

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	require.NoErrorf(t, err, "git %v: %s", args, out)
}

// treeCursor reads the node under the tree cursor, which only the event loop may touch.
func treeCursor(e *recordedApp) *tview.TreeNode {
	return onLoopValue(e.t, e.app, func() *tview.TreeNode {
		xray, ok := e.app.Content.Top().(*Xray)
		if !ok {
			return nil
		}

		return xray.GetCurrentNode()
	})
}
