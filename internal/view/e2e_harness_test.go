// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/model"
)

const (
	recordedWidth   = 200
	recordedHeight  = 40
	recordedTimeout = 20 * time.Second
	recordedPoll    = 2 * time.Millisecond
)

// e2eSelection is the cursor of the view on top: its row number and the row identity the view resolves.
type e2eSelection struct {
	Row  int
	Item string
}

// recordedApp boots the real application on a simulation screen. Keys go in through the screen, so every step walks
// tview's own dispatch (Application input capture -> App.keyboard -> HasAction -> the focused view's bindings) instead
// of calling an action directly. A script drives it with Run/Command and reads the repository and the drawn screen back
// through the await/expect helpers.
type recordedApp struct {
	t      *testing.T
	app    *App
	screen tcell.SimulationScreen
	runErr chan error
}

// newRecordedApp starts the application loop on a simulation screen; the session's repository is the working directory,
// so the caller chdirs into the fixture first.
func newRecordedApp(t *testing.T) *recordedApp {
	t.Helper()
	dir := t.TempDir()
	config.AppConfigDir, config.AppContextsDir = dir, dir
	cfg := config.NewConfig()
	cfg.G1t.UI.Splashless = true
	cfg.G1t.UI.Reactive = false

	a := NewApp(cfg)
	require.NoError(t, a.Init("recorded", 1))
	screen := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, screen.Init())
	screen.SetSize(recordedWidth, recordedHeight)
	a.SetScreen(screen)

	e := &recordedApp{t: t, app: a, screen: screen, runErr: make(chan error, 1)}
	go func() { e.runErr <- a.Run() }()
	t.Cleanup(e.stop)

	return e
}

// Run injects the recorded keystrokes, in order, through the screen's event queue.
func (e *recordedApp) Run(keys ...*tcell.EventKey) {
	e.t.Helper()
	for _, key := range keys {
		e.screen.InjectKey(key.Key(), key.Rune(), key.Modifiers())
	}
}

// Command types a `:command` line and accepts it, which is the command port's keyboard path. It first releases a
// commit preview the status view left armed: previewCommit parks the new subject in the app's command buffer without
// focusing the prompt, and until something clears it `:` never reaches the prompt (the t3_8 bug, reproduced in every
// recording that commits before it commands). Clearing it is the app's own ResetCmd, so the keystrokes that follow land
// where a user would expect them to.
func (e *recordedApp) Command(line string) {
	e.t.Helper()
	e.releaseCommitPreview()
	e.Run(append(typedKeys(":"+line), keyEvent(tcell.KeyEnter))...)
}

// releaseCommitPreview clears the command buffer the status view armed without giving the prompt the focus.
func (e *recordedApp) releaseCommitPreview() {
	onLoopValue(e.t, e.app, func() bool {
		if e.app.CmdBuff().IsActive() && !e.app.Prompt().HasFocus() {
			e.app.ResetCmd()
		}

		return true
	})
}

// viewName reports the name of the view on top of the page stack.
func (e *recordedApp) viewName() string {
	return onLoopValue(e.t, e.app, func() string {
		top := e.app.Content.Top()
		if top == nil {
			return ""
		}

		return top.Name()
	})
}

// rows reports the row count of the view on top, its header included.
func (e *recordedApp) rows() int {
	return onLoopValue(e.t, e.app, func() int {
		viewer, ok := e.app.Content.Top().(TableViewer)
		if !ok {
			return -1
		}

		return viewer.GetTable().GetRowCount()
	})
}

// selection reports the cursor row of the view on top and the identity of the row under it.
func (e *recordedApp) selection() e2eSelection {
	return onLoopValue(e.t, e.app, func() e2eSelection {
		viewer, ok := e.app.Content.Top().(TableViewer)
		if !ok {
			return e2eSelection{Row: -1}
		}
		table := viewer.GetTable()

		return e2eSelection{Row: table.GetSelectedRowIndex(), Item: table.GetSelectedItem()}
	})
}

// awaitView waits for the given view to reach the top of the page stack.
func (e *recordedApp) awaitView(name string) {
	e.t.Helper()
	e.await("the "+name+" view", func() bool { return e.viewName() == name })
}

// awaitRows waits for the view on top to hold exactly n rows.
func (e *recordedApp) awaitRows(n int) {
	e.t.Helper()
	e.await("the loaded page", func() bool { return e.rows() == n })
}

// awaitDialog waits for a modal dialog to be the front page and to hold the focus, so the next keystroke reaches the
// dialog rather than the view underneath it.
func (e *recordedApp) awaitDialog() {
	e.t.Helper()
	e.await("the dialog to take focus", func() bool {
		return onLoopValue(e.t, e.app, func() bool { return e.app.Content.IsTopDialog() && dialogHasFocus(e.app) })
	})
}

// awaitNoDialog waits for the front modal to go away. A confirm's own callback removes the page and only then returns,
// so a command typed straight after accepting it can reach the modal that is still being torn down.
func (e *recordedApp) awaitNoDialog() {
	e.t.Helper()
	e.await("the dialog to close", func() bool {
		return onLoopValue(e.t, e.app, func() bool { return !e.app.Content.IsTopDialog() })
	})
}

// dialogHasFocus reports whether the focused primitive sits inside the front page.
func dialogHasFocus(a *App) bool {
	focused := a.GetFocus()
	if focused == nil {
		return false
	}
	_, front := a.Content.GetFrontPage()

	return front == focused || front.HasFocus()
}

// await waits for cond to hold, polling the running application; on a timeout it reports where the session stood.
func (e *recordedApp) await(what string, cond func() bool) {
	e.t.Helper()
	deadline := time.Now().Add(recordedTimeout)
	for !cond() {
		if time.Now().After(deadline) {
			e.t.Fatalf("waiting for %s\n%s", what, e.state())
		}
		time.Sleep(recordedPoll)
	}
}

// state reports what the session holds right now, which is what a failed wait needs to be actionable.
func (e *recordedApp) state() string {
	return onLoopValue(e.t, e.app, func() string {
		name, front := e.app.Content.GetFrontPage()
		return fmt.Sprintf("front=%s(%T) dialog=%t flash=%q", name, front, e.app.Content.IsTopDialog(), e.app.Flash().Last().Text)
	})
}

// screenText reads the drawn screen back, line by line.
func (e *recordedApp) screenText() string {
	return onLoopValue(e.t, e.app, func() string {
		lines := make([]string, 0, recordedHeight)
		for y := range recordedHeight {
			var line strings.Builder
			for x := range recordedWidth {
				r, _, _, _ := e.screen.GetContent(x, y)
				line.WriteRune(r)
			}
			lines = append(lines, strings.TrimRight(line.String(), " "))
		}

		return strings.Join(lines, "\n")
	})
}

// awaitScreen waits until the drawn screen shows every part, which is how a step reads a repaint that follows a filter.
func (e *recordedApp) awaitScreen(parts ...string) {
	e.t.Helper()
	e.await("the screen to show "+strings.Join(parts, " "), func() bool {
		text := e.screenText()
		for _, part := range parts {
			if !strings.Contains(text, part) {
				return false
			}
		}

		return true
	})
}

// expectScreen asserts that the drawn screen shows every part.
func (e *recordedApp) expectScreen(parts ...string) {
	e.t.Helper()
	text := e.screenText()
	for _, part := range parts {
		require.Containsf(e.t, text, part, "the drawn screen must show %q", part)
	}
}

// stop halts the application loop and waits for it to return.
func (e *recordedApp) stop() {
	e.app.Stop()
	select {
	case err := <-e.runErr:
		require.NoError(e.t, err)
	case <-time.After(recordedTimeout):
		e.t.Error("the application loop did not stop")
	}
}

// topValue runs f on the event loop with the view on top, so a step reads view state where the loop owns it.
func topValue[T any](t *testing.T, e *recordedApp, f func(model.Component) T) T {
	t.Helper()

	return onLoopValue(t, e.app, func() T { return f(e.app.Content.Top()) })
}

// keyEvent is one named key stroke, e.g. the down arrow or the enter key.
func keyEvent(key tcell.Key) *tcell.EventKey {
	return tcell.NewEventKey(key, 0, tcell.ModNone)
}

// runeEvent is one printable key stroke; the application folds it back onto its own key table through ui.AsKey.
func runeEvent(key tcell.Key) *tcell.EventKey {
	return tcell.NewEventKey(tcell.KeyRune, rune(key), tcell.ModNone)
}

// typedKeys turns text into the printable strokes a user would type.
func typedKeys(text string) []*tcell.EventKey {
	keys := make([]*tcell.EventKey, 0, len(text))
	for _, r := range text {
		keys = append(keys, tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone))
	}

	return keys
}

// buildRecordedRepo lays out the disposable repository the recorded script drives: three commits on main and one
// unstaged change for the staging step.
func buildRecordedRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q"},
		{"symbolic-ref", "HEAD", "refs/heads/main"},
		{"config", "user.name", "G1t Test"},
		{"config", "user.email", "test@example.com"},
		{"config", "commit.gpgsign", "false"},
		{"config", "tag.gpgSign", "false"},
	} {
		runGit(t, dir, args...)
	}
	for _, commit := range []struct{ name, content, subject string }{
		{"a.txt", "base\n", "base commit"},
		{"b.txt", "second\n", "second commit"},
		{"a.txt", "third\n", "third commit"},
	} {
		writeFile(t, dir, commit.name, commit.content)
		runGit(t, dir, "add", commit.name)
		runGit(t, dir, "commit", "-q", "-m", commit.subject)
	}
	writeFile(t, dir, "a.txt", "dirty\n")

	return dir
}

// fixedMessageEditor answers the Editor seam with a shell one-liner that rewrites git's COMMIT_EDITMSG argument to one
// fixed message: git runs the editor command it resolves, so the commit step goes through the real seam.
func fixedMessageEditor(t *testing.T, message string) string {
	t.Helper()

	return "sh -c 'printf \"%s\\n\" \"" + message + "\" > \"$1\"' sh"
}

// revParse reads one revision from the repository.
func revParse(t *testing.T, dir, rev string) string {
	t.Helper()
	sha, ok := tryGit(t, dir, "rev-parse", rev)
	require.Truef(t, ok, "git rev-parse %s", rev)

	return sha
}

// tryGit runs one read-only git command and reports whether it succeeded, which is how a wait probes for a ref that
// does not exist yet without failing the test.
func tryGit(t *testing.T, dir string, args ...string) (string, bool) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()

	return strings.TrimSpace(string(out)), err == nil
}

// stagedPaths names the paths in the index.
func stagedPaths(t *testing.T, dir string) string {
	t.Helper()

	return strings.TrimSpace(runGit(t, dir, "diff", "--cached", "--name-only"))
}

// writeTree writes the index out as a tree, which is the tree the next commit would record.
func writeTree(t *testing.T, dir string) string {
	t.Helper()

	return strings.TrimSpace(runGit(t, dir, "write-tree"))
}

// branchOf reports the checked-out branch.
func branchOf(t *testing.T, dir string) string {
	t.Helper()

	return strings.TrimSpace(runGit(t, dir, "rev-parse", "--abbrev-ref", "HEAD"))
}

// stashEntries lists the stash entries.
func stashEntries(t *testing.T, dir string) []string {
	t.Helper()
	out := strings.TrimSpace(runGit(t, dir, "stash", "list"))
	if out == "" {
		return nil
	}

	return strings.Split(out, "\n")
}

// stagedBlob reads the index copy of one path, which is what a partial stage has to show.
func stagedBlob(t *testing.T, dir, path string) string {
	t.Helper()

	return strings.TrimSpace(runGit(t, dir, "show", ":"+path))
}

// showAt renders one commit's patch at zero context, the shape a partial-stage assertion reads.
func showAt(t *testing.T, dir, rev string) string {
	t.Helper()

	return runGit(t, dir, "show", "--no-color", "--format=", "--unified=0", rev)
}
