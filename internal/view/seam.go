// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"context"
	"fmt"
	"strings"

	"github.com/bmcszk/g1t/internal/config"
	"github.com/bmcszk/g1t/internal/git"
	"github.com/bmcszk/g1t/internal/gitops"
	"github.com/bmcszk/g1t/internal/model"
	"github.com/bmcszk/g1t/internal/ui/dialog"
)

const (
	// undoThis is what a recorded write tells the user about the key that takes it back.
	undoThis = "z undoes this"

	// undoPointer is the suffix a write's own flash gains, so the words the view already wrote stay readable.
	undoPointer = " — " + undoThis

	// committedFormat names a write that left no message of its own by the commit the worktree stands on.
	committedFormat = "Committed %s — " + undoThis
)

// pickFunc answers the selection dialog; tests replace it to choose without a terminal.
type pickFunc func(title string, options []string) (int, bool)

// promptFunc answers the one-line prompt; tests replace it to type without a terminal.
type promptFunc func(title, label string) (string, bool)

// writeSeam runs a view's write operations off the event loop and answers the questions the ops layer asks.
type writeSeam struct {
	app      *App
	worktree func() (string, error)
	reload   func()

	ops    *gitops.Ops
	deps   gitops.Deps
	pick   pickFunc
	prompt promptFunc
}

func (w *writeSeam) dialogs() gitops.Deps {
	return gitops.Deps{
		Confirm: w.confirm,
		Ack:     w.acknowledge,
		Editor:  w.edit,
		Suspend: w.handOver,
	}
}

// write runs one write op off the event loop: the confirm, ack, and editor dialogs an op asks for are answered on the
// loop, so blocking there would freeze the view. Before the app runs, as in a test, the op runs inline.
func (w *writeSeam) write(work func(context.Context, *gitops.Ops) error) {
	if !w.app.IsRunning() {
		w.runWrite(work)
		return
	}
	go w.runWrite(work)
}

func (w *writeSeam) runWrite(work func(context.Context, *gitops.Ops) error) {
	before := w.app.Flash().Last()
	recorded, err := w.apply(work)
	w.onLoop(w.reload)
	if err != nil {
		w.app.Flash().Err(err)
		return
	}
	if recorded.Undoable {
		w.reportUndoable(&recorded, before)
	}
}

// apply runs one write op and returns the step it recorded, which is the one z would take back; an op the user
// declined, or one that wrote nothing, records no step.
func (w *writeSeam) apply(work func(context.Context, *gitops.Ops) error) (gitops.OpRecord, error) {
	ops, err := w.writeOps()
	if err != nil {
		return gitops.OpRecord{}, err
	}
	depth := len(ops.Journal())
	if err := work(context.Background(), ops); err != nil {
		return gitops.OpRecord{}, err
	}
	journal := ops.Journal()
	if len(journal) == depth {
		return gitops.OpRecord{}, nil
	}

	return journal[0], nil
}

// reportUndoable ends the flash the write left with the pointer to the key that takes it back, so the undo stack is
// known before it is pressed. A write that said nothing is named by the step it recorded; a write that shouted
// something louder, a stopped operation for one, keeps its own words.
func (w *writeSeam) reportUndoable(record *gitops.OpRecord, before model.LevelMessage) {
	last := w.app.Flash().Last()
	if last != before && !last.IsClear() {
		if last.Level == model.FlashInfo {
			w.onLoop(func() { w.app.Flash().Info(last.Text + undoPointer) })
		}

		return
	}
	message := w.recordMessage(record)
	w.onLoop(func() { w.app.Flash().Info(message) })
}

// recordMessage names a silent write: the commit it landed HEAD on, or the bare step when HEAD stayed where it was,
// because a stage must not read as the commit it never made.
func (w *writeSeam) recordMessage(record *gitops.OpRecord) string {
	if record.After.Head != record.Before.Head {
		if subject := w.headSubject(); subject != "" {
			return fmt.Sprintf(committedFormat, subject)
		}
	}

	return string(record.Kind) + undoPointer
}

// headSubject names the commit the worktree stands on; an unborn branch names nothing.
func (w *writeSeam) headSubject() string {
	path, err := w.worktree()
	if err != nil {
		return ""
	}
	out, err := git.Repo{Path: path}.Command("log", "-1", "--format=%s").Output(context.Background())
	if err != nil {
		return ""
	}

	return strings.TrimSpace(string(out))
}

// onLoop runs f on the event loop while the app runs, and inline before it, which is how the tests drive the views.
func (w *writeSeam) onLoop(f func()) {
	onEventLoop(w.app, f)
}

func (w *writeSeam) writeOps() (*gitops.Ops, error) {
	if w.ops != nil {
		return w.ops, nil
	}
	path, err := w.worktree()
	if err != nil {
		return nil, err
	}
	history, err := w.app.UndoHistory()
	if err != nil {
		return nil, err
	}
	w.ops = gitops.New(git.Repo{Path: path}, w.deps)
	w.ops.SetHistory(history)

	return w.ops, nil
}

// reloadRows re-reads the view's rows after an app-level operation moved the repository, on the event loop like any
// other reload.
func (w *writeSeam) reloadRows() {
	if w.reload == nil {
		return
	}
	w.onLoop(w.reload)
}

// reportOpState sends the user where a stopped operation can be finished: the status view, which owns the menu.
func (w *writeSeam) reportOpState(kind gitops.StateKind, state gitops.OpState) {
	if state.Kind == gitops.StateIdle {
		w.app.Flash().Infof("%s finished", kind)

		return
	}
	w.onLoop(func() {
		w.app.Flash().Warnf("%s stopped: %s", state.Kind, state.Step)
		w.app.gotoResource(statusShortCmd, "", false, true)
	})
}

// confirm asks on the event loop, because the write op that waits for the answer runs off it.
func (w *writeSeam) confirm(title, body string) bool {
	answer := make(chan bool, 1)
	w.onLoop(func() {
		d := w.app.Styles.Dialog()
		dialog.ShowConfirm(&d, w.app.Content.Pages, title, body, reply(answer, true), reply(answer, false))
	})

	return <-answer
}

// acknowledge asks for the phrase to be typed back before a sharp-edged operation runs.
func (w *writeSeam) acknowledge(title, body, phrase string) bool {
	answer := make(chan bool, 1)
	w.onLoop(func() {
		dialog.ShowConfirmAck(w.app.App, w.app.Content.Pages, phrase, true, title, body, reply(answer, true), reply(answer, false))
	})

	return <-answer
}

// choose shows the selection dialog and reports the picked index; without a terminal there is nothing to pick.
func (w *writeSeam) choose(title string, options []string) (int, bool) {
	if w.pick != nil {
		return w.pick(title, options)
	}
	if !w.app.IsRunning() {
		return 0, false
	}
	answer := make(chan int, 1)
	w.onLoop(func() {
		d := w.app.Styles.Dialog()
		dialog.ShowSelection(&d, w.app.Content.Pages, title, options, func(i int) {
			select {
			case answer <- i:
			default:
			}
		})
	})
	index := <-answer

	return index, index >= 0
}

// chooseThen reports the picked option to a callback instead of returning it: the dialog answers on a later keystroke,
// so a caller on the event loop must leave the loop free to deliver it. Without a terminal there is nothing to pick.
func (w *writeSeam) chooseThen(title string, options []string, done func(index int, picked bool)) {
	if w.pick != nil {
		done(w.pick(title, options))

		return
	}
	if !w.app.IsRunning() {
		done(-1, false)

		return
	}
	w.onLoop(func() {
		d := w.app.Styles.Dialog()
		dialog.ShowSelection(&d, w.app.Content.Pages, title, options, func(index int) {
			done(index, index >= 0)
		})
	})
}

// ask gates one action through the injected confirmer, so a test can decline without a terminal.
func (w *writeSeam) ask(title, body string) bool {
	if w.deps.Confirm != nil {
		return w.deps.Confirm(title, body)
	}

	return w.confirm(title, body)
}

// askName asks for one line of text; without a terminal nothing is asked.
func (w *writeSeam) askName(title, label string) (string, bool) {
	if w.prompt != nil {
		return w.prompt(title, label)
	}
	if !w.app.IsRunning() {
		return "", false
	}
	answer := make(chan string, 1)
	w.onLoop(func() {
		d := w.app.Styles.Dialog()
		inputs := []config.PluginInput{{Name: label, Type: config.InputTypeString, Required: true}}
		dialog.ShowPluginInputs(&d, w.app.Content.Pages, title, inputs, nil,
			func(values dialog.PluginInputValues) { replyName(answer, values[label]) },
			func() { replyName(answer, "") },
		)
	})
	typed := <-answer

	return typed, typed != ""
}

func replyName(answer chan<- string, name string) {
	select {
	case answer <- name:
	default:
	}
}

// askOptional asks for one line of text that may stay empty, and reports whether the user answered at all: an empty
// answer and a canceled one are different answers, which a required field cannot tell apart.
func (w *writeSeam) askOptional(title, label string) (string, bool) {
	if w.prompt != nil {
		return w.prompt(title, label)
	}
	if !w.app.IsRunning() {
		return "", false
	}
	answer := make(chan inputAnswer, 1)
	w.onLoop(func() {
		d := w.app.Styles.Dialog()
		inputs := []config.PluginInput{{Name: label, Type: config.InputTypeString}}
		accept := func(values dialog.PluginInputValues) {
			replyAnswer(answer, inputAnswer{value: values[label], answered: true})
		}
		dialog.ShowPluginInputs(&d, w.app.Content.Pages, title, inputs, nil, accept,
			func() { replyAnswer(answer, inputAnswer{}) })
	})
	answered := <-answer

	return answered.value, answered.answered
}

// inputAnswer is one answer to a single-line question.
type inputAnswer struct {
	value    string
	answered bool
}

// replyAnswer records the first answer only: the dialog calls its accept and cancel callbacks together.
func replyAnswer(answer chan<- inputAnswer, value inputAnswer) {
	select {
	case answer <- value:
	default:
	}
}

// reply records the first answer only: the dialogs call their accept and cancel callbacks together.
func reply(answer chan<- bool, value bool) func() {
	return func() {
		select {
		case answer <- value:
		default:
		}
	}
}

// handOver stands aside while a git child owns the terminal, which is how the sequence editor runs; before the app
// runs, as in a test, the program runs inline.
func (w *writeSeam) handOver(run func() error) error {
	if !w.app.IsRunning() {
		return run()
	}
	var runErr error
	w.app.Halt()
	defer w.app.Resume()
	w.app.Suspend(func() { runErr = run() })

	return runErr
}

// edit hands the terminal to the editor git resolved and comes back once the user closed it.
func (w *writeSeam) edit(path string) error {
	ops, err := w.writeOps()
	if err != nil {
		return err
	}
	editor, err := ops.DefaultEditor(context.Background())
	if err != nil {
		return err
	}
	var editErr error
	w.app.Halt()
	defer w.app.Resume()
	w.app.Suspend(func() { editErr = editor(path) })

	return editErr
}
