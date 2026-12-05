// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package sequence_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/sequence"
)

const editorTimeout = 10 * time.Second

// plainTodoFixture is a todo list without autosquash marker lines, so every line can travel.
const plainTodoFixture = `pick aaa1111 one
pick bbb2222 two
pick ccc3333 three
`

// edited is one sequence editor session: the todo git handed over, the keys the user pressed, and what came back out.
type edited struct {
	text string
	err  error
}

func TestRun_AcceptsTheListUnchanged(t *testing.T) {
	// given
	todo := sequence.Parse(todoFixture)

	// when
	got := runEditor(t, todoFixture, keyEvent(tcell.KeyCtrlS))

	// then
	require.NoError(t, got.err)
	assert.Equal(t, todo.String(), got.text)
}

func TestRun_DropKeyMarksTheSelectedLine(t *testing.T) {
	// when
	got := runEditor(t, todoFixture, keyEvent(tcell.KeyDown), runeEvent('d'), keyEvent(tcell.KeyCtrlS))

	// then
	require.NoError(t, got.err)
	assert.Equal(t, `pick aaa1111 one
drop bbb2222 two
fixup ccc3333 fixup! one
`+commentBlock(), got.text)
}

func TestRun_RewordKeyMarksTheSelectedLine(t *testing.T) {
	// when
	got := runEditor(t, todoFixture, runeEvent('r'), keyEvent(tcell.KeyCtrlS))

	// then
	require.NoError(t, got.err)
	assert.Equal(t, `reword aaa1111 one
pick bbb2222 two
fixup ccc3333 fixup! one
`+commentBlock(), got.text)
}

func TestRun_EditKeyMarksTheSelectedLine(t *testing.T) {
	// when
	got := runEditor(t, todoFixture, runeEvent('e'), keyEvent(tcell.KeyCtrlS))

	// then
	require.NoError(t, got.err)
	assert.Equal(t, `edit aaa1111 one
pick bbb2222 two
fixup ccc3333 fixup! one
`+commentBlock(), got.text)
}

func TestRun_SquashKeyMarksTheSelectedLine(t *testing.T) {
	// when
	got := runEditor(t, todoFixture, keyEvent(tcell.KeyDown), runeEvent('s'), keyEvent(tcell.KeyCtrlS))

	// then
	require.NoError(t, got.err)
	assert.Equal(t, `pick aaa1111 one
squash bbb2222 two
fixup ccc3333 fixup! one
`+commentBlock(), got.text)
}

func TestRun_FixupKeyMarksTheSelectedLine(t *testing.T) {
	// when
	got := runEditor(t, todoFixture, keyEvent(tcell.KeyDown), runeEvent('f'), keyEvent(tcell.KeyCtrlS))

	// then
	require.NoError(t, got.err)
	assert.Equal(t, `pick aaa1111 one
fixup bbb2222 two
fixup ccc3333 fixup! one
`+commentBlock(), got.text)
}

func TestRun_PickKeyRestoresAPreviouslyMarkedLine(t *testing.T) {
	// given
	marked := `edit aaa1111 one
pick bbb2222 two
` + commentBlock()

	// when
	got := runEditor(t, marked, runeEvent('p'), keyEvent(tcell.KeyCtrlS))

	// then
	require.NoError(t, got.err)
	assert.Equal(t, `pick aaa1111 one
pick bbb2222 two
`+commentBlock(), got.text)
}

func TestRun_ReorderKeysSwapTheSelectedLine(t *testing.T) {
	// when
	got := runEditor(t, todoFixture, keyEvent(tcell.KeyDown), keyEvent(tcell.KeyCtrlK), keyEvent(tcell.KeyCtrlS))

	// then
	require.NoError(t, got.err)
	assert.Equal(t, `pick bbb2222 two
pick aaa1111 one
fixup ccc3333 fixup! one
`+commentBlock(), got.text)
}

func TestRun_ReorderKeyKeepsTheCursorOnTheMovedLine(t *testing.T) {
	// when the cursor lifts the second line and drops it back down
	got := runEditor(t, plainTodoFixture, keyEvent(tcell.KeyDown),
		keyEvent(tcell.KeyCtrlK), keyEvent(tcell.KeyCtrlJ), keyEvent(tcell.KeyCtrlS))

	// then the same line traveled both ways: a cursor left behind would have moved the neighbor instead
	require.NoError(t, got.err)
	assert.Equal(t, plainTodoFixture, got.text)
}

func TestRun_RefusesToDropAnAutosquashMarkerLine(t *testing.T) {
	// when
	got := runEditor(t, todoFixture, keyEvent(tcell.KeyDown), keyEvent(tcell.KeyDown),
		runeEvent('d'), keyEvent(tcell.KeyCtrlS))

	// then
	require.NoError(t, got.err)
	assert.Equal(t, todoFixture, got.text)
}

func TestRun_CancelLeavesGitsTodoUntouched(t *testing.T) {
	// when
	got := runEditor(t, todoFixture, runeEvent('d'), keyEvent(tcell.KeyEscape))

	// then
	require.ErrorIs(t, got.err, sequence.ErrCanceled)
	assert.Empty(t, got.text, "git's own todo file stays as it was")
}

// runEditor writes the todo git would hand over, boots the real editor on a simulation screen, and returns what it
// wrote back once it exits.
func runEditor(t *testing.T, todo string, keys ...*tcell.EventKey) edited {
	t.Helper()
	dir := t.TempDir()
	in, out := filepath.Join(dir, "git-rebase-todo"), filepath.Join(dir, "git-rebase-todo.out")
	require.NoError(t, os.WriteFile(in, []byte(todo), 0o600))
	screen := tcell.NewSimulationScreen("UTF-8")
	require.NoError(t, screen.Init())
	screen.SetSize(120, 24)

	done := make(chan error, 1)
	go func() { done <- sequence.Run(in, out, screen) }()
	awaitEditorDrawn(t, screen)
	for _, key := range keys {
		screen.InjectKey(key.Key(), key.Rune(), key.Modifiers())
	}

	var err error
	select {
	case err = <-done:
	case <-time.After(editorTimeout):
		require.FailNow(t, "the sequence editor did not exit")
	}
	raw, readErr := os.ReadFile(out)
	if readErr != nil {
		return edited{err: err}
	}

	return edited{text: string(raw), err: err}
}

// awaitEditorDrawn waits for the first paint: the application owns the screen from then on, and an event injected
// before it would land in a queue the application does not poll.
func awaitEditorDrawn(t *testing.T, screen tcell.SimulationScreen) {
	t.Helper()
	deadline := time.Now().Add(editorTimeout)
	for !strings.Contains(screenText(screen), "rebase todo") {
		if time.Now().After(deadline) {
			require.FailNow(t, "the sequence editor did not draw")
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func screenText(screen tcell.SimulationScreen) string {
	cells, width, height := screen.GetContents()
	var text strings.Builder
	for _, cell := range cells[:width*height] {
		text.WriteString(string(cell.Runes))
	}

	return text.String()
}

func keyEvent(key tcell.Key) *tcell.EventKey {
	return tcell.NewEventKey(key, 0, tcell.ModNone)
}

func runeEvent(r rune) *tcell.EventKey {
	return tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone)
}
