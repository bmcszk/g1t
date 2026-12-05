// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package sequence

import (
	"errors"
	"fmt"
	"os"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

const (
	helpLine = "p pick  r reword  e edit  s squash  f fixup  d drop  ctrl+k up  ctrl+j down  ctrl+s accept  esc cancel"

	colAction, colCommit, colSubject = 0, 1, 2
)

// actionKeys maps the lazygit commit keys onto the todo actions.
var actionKeys = map[rune]Action{
	'p': ActionPick,
	'r': ActionReword,
	'e': ActionEdit,
	's': ActionSquash,
	'f': ActionFixup,
	'd': ActionDrop,
}

// ErrCanceled reports that the user left the editor without accepting, which aborts the rebase.
var ErrCanceled = errors.New("sequence editor canceled")

// Run opens the sequence editor over the todo file git handed over and writes the accepted list to out.
func Run(todoPath, outPath string, screen tcell.Screen) error {
	raw, err := os.ReadFile(todoPath)
	if err != nil {
		return fmt.Errorf("sequence editor %s: %w", todoPath, err)
	}

	return newEditor(Parse(string(raw)), outPath).run(screen)
}

// editor is the todo list on screen, one row per instruction line.
type editor struct {
	app   *tview.Application
	table *tview.Table
	todo  Todo
	out   string

	cursor int
	err    error
}

func newEditor(todo Todo, out string) *editor {
	e := &editor{app: tview.NewApplication(), table: newTodoTable(), todo: todo, out: out}
	e.table.SetInputCapture(e.key)
	e.paint()

	return e
}

func newTodoTable() *tview.Table {
	table := tview.NewTable().SetSelectable(true, false).SetFixed(1, 0)
	table.SetBorder(true).SetTitle(" rebase todo ")
	for col, title := range []string{"ACTION", "COMMIT", "SUBJECT"} {
		table.SetCell(0, col, tview.NewTableCell(title).SetSelectable(false).SetAttributes(tcell.AttrBold))
	}

	return table
}

func (e *editor) run(screen tcell.Screen) error {
	page := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(e.table, 0, 1, true).
		AddItem(tview.NewTextView().SetText(helpLine), 1, 0, false)
	e.app.SetScreen(screen).SetRoot(page, true)
	if err := e.app.Run(); err != nil {
		return err
	}

	return e.err
}

// key applies one todo action or reorder to the line under the cursor; the accept and cancel paths are here too.
func (e *editor) key(event *tcell.EventKey) *tcell.EventKey {
	e.syncCursor()
	switch ctrlLetter(event) {
	case 's':
		e.accept()

		return nil
	case 'k':
		e.reorder(e.todo.MoveUp, -1)

		return nil
	case 'j':
		e.reorder(e.todo.MoveDown, +1)

		return nil
	}
	if event.Key() == tcell.KeyEscape {
		e.err = ErrCanceled
		e.app.Stop()

		return nil
	}
	if event.Key() == tcell.KeyRune {
		if action, ok := actionKeys[event.Rune()]; ok {
			e.apply(func(index int) error { return e.todo.SetAction(index, action) })

			return nil
		}
	}

	return event
}

// ctrlLetter reads the letter of a control chord: tcell spells one chord as KeyCtrlX and another as the upper-case
// rune, so the rune is the only part both spellings share.
func ctrlLetter(event *tcell.EventKey) rune {
	if event.Key() == tcell.KeyRune {
		return 0
	}
	if r := event.Rune(); r >= 'a' && r <= 'z' {
		return r
	}

	return 0
}

// reorder runs one move and keeps the cursor on the line that traveled, not on the row it left.
func (e *editor) reorder(move func(int) error, delta int) {
	from := e.cursor
	if err := move(from); err != nil {
		e.flash(err)

		return
	}
	e.cursor = from + delta
	e.paint()
}

// apply runs one edit and repaints the list; a refused edit leaves the row where the cursor found it.
func (e *editor) apply(edit func(int) error) {
	if err := edit(e.cursor); err != nil {
		e.flash(err)

		return
	}
	e.paint()
}

func (e *editor) accept() {
	if err := os.WriteFile(e.out, []byte(e.todo.String()), 0o600); err != nil {
		e.err = fmt.Errorf("sequence editor %s: %w", e.out, err)
	}
	e.app.Stop()
}

// paint redraws the steps and puts the cursor back on the step it was on.
func (e *editor) paint() {
	steps := e.todo.Steps()
	e.table.Clear()
	for col, title := range []string{"ACTION", "COMMIT", "SUBJECT"} {
		e.table.SetCell(0, col, tview.NewTableCell(title).SetSelectable(false).SetAttributes(tcell.AttrBold))
	}
	for i, step := range steps {
		attr := tcell.AttrNone
		if step.ReadOnly {
			attr = tcell.AttrDim
		}
		for col, text := range []string{string(step.Action), step.Commit, step.Subject} {
			e.table.SetCell(i+1, col, tview.NewTableCell(text).SetAttributes(attr))
		}
	}
	if len(steps) == 0 {
		return
	}
	if e.cursor >= len(steps) {
		e.cursor = len(steps) - 1
	}
	e.table.Select(e.cursor+1, colAction)
}

func (e *editor) syncCursor() {
	if row, _ := e.table.GetSelection(); row > 0 {
		e.cursor = row - 1
	}
}

// flash names a refused edit in the table border, which the next action repaints over.
func (e *editor) flash(err error) {
	e.app.SetAfterDrawFunc(func(tcell.Screen) { e.table.SetTitle(fmt.Sprintf(" %s ", err)) })
}
