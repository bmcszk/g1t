// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package sequence

import (
	"errors"
	"fmt"
	"strings"
)

// Action is one todo instruction the sequence editor can set on a line.
type Action string

const (
	ActionPick   Action = "pick"
	ActionReword Action = "reword"
	ActionEdit   Action = "edit"
	ActionSquash Action = "squash"
	ActionFixup  Action = "fixup"
	ActionDrop   Action = "drop"
)

// autosquashPrefixes mark the lines git pre-marked from a fixup! or squash! commit; --autosquash owns their order.
var autosquashPrefixes = []string{"fixup! ", "squash! "}

var (
	ErrNoStep        = errors.New("no such todo step")
	ErrReadOnlyStep  = errors.New("an autosquash line is read-only")
	ErrNoNeighbor    = errors.New("no line to swap with")
	ErrUnknownAction = errors.New("unknown todo action")
)

// Step is one instruction line of a rebase todo list.
type Step struct {
	Action   Action
	Commit   string
	Subject  string
	ReadOnly bool
}

// actions lists every action the editor offers, in the order the help line shows them.
var actions = []Action{ActionPick, ActionReword, ActionEdit, ActionSquash, ActionFixup, ActionDrop}

// Todo is git's rebase todo list: the instruction lines the editor rewrites, and the lines it keeps verbatim.
type Todo struct {
	steps  []Step
	others []string
}

// Parse splits a todo list into its instruction lines and the lines the editor leaves alone.
func Parse(text string) Todo {
	var todo Todo
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	for _, line := range lines {
		if step, ok := parseStep(line); ok {
			todo.steps = append(todo.steps, step)

			continue
		}
		todo.others = append(todo.others, line)
	}

	return todo
}

func parseStep(line string) (Step, bool) {
	fields := strings.SplitN(strings.TrimRight(line, "\r"), " ", 3)
	if len(fields) < 2 {
		return Step{}, false
	}
	action := Action(fields[0])
	if !knownAction(action) || strings.HasPrefix(fields[1], "#") {
		return Step{}, false
	}

	subject := ""
	if len(fields) == 3 {
		subject = strings.TrimSpace(fields[2])
	}

	return Step{Action: action, Commit: fields[1], Subject: subject, ReadOnly: isAutosquash(subject)}, true
}

func knownAction(action Action) bool {
	for _, known := range actions {
		if action == known {
			return true
		}
	}

	return false
}

func isAutosquash(subject string) bool {
	for _, prefix := range autosquashPrefixes {
		if strings.HasPrefix(subject, prefix) {
			return true
		}
	}

	return false
}

// Steps reports the instruction lines in the order git will run them.
func (t Todo) Steps() []Step {
	return append([]Step(nil), t.steps...)
}

// SetAction rewrites the instruction of one line; an autosquash line keeps the action git gave it.
func (t *Todo) SetAction(index int, action Action) error {
	if !knownAction(action) {
		return fmt.Errorf("%q: %w", action, ErrUnknownAction)
	}
	step, err := t.step(index)
	if err != nil {
		return err
	}
	if step.ReadOnly {
		return fmt.Errorf("%s: %w", step.Subject, ErrReadOnlyStep)
	}
	t.steps[index].Action = action

	return nil
}

// MoveUp runs one line earlier, which is where the editor's reorder key takes it.
func (t *Todo) MoveUp(index int) error {
	return t.swap(index, index-1)
}

// MoveDown runs one line later.
func (t *Todo) MoveDown(index int) error {
	return t.swap(index, index+1)
}

func (t *Todo) swap(from, to int) error {
	step, err := t.step(from)
	if err != nil {
		return err
	}
	if to < 0 || to >= len(t.steps) {
		return fmt.Errorf("%s: %w", step.Subject, ErrNoNeighbor)
	}
	if step.ReadOnly {
		return fmt.Errorf("%s: %w", step.Subject, ErrReadOnlyStep)
	}
	t.steps[from], t.steps[to] = t.steps[to], t.steps[from]

	return nil
}

func (t *Todo) step(index int) (Step, error) {
	if index < 0 || index >= len(t.steps) {
		return Step{}, fmt.Errorf("%d of %d: %w", index, len(t.steps), ErrNoStep)
	}

	return t.steps[index], nil
}

// String renders the list back into the text git reads: the instruction lines, then the comment block.
func (t Todo) String() string {
	lines := make([]string, 0, len(t.steps)+len(t.others))
	for _, step := range t.steps {
		lines = append(lines, strings.TrimSpace(string(step.Action)+" "+step.Commit+" "+step.Subject))
	}

	return strings.Join(append(lines, t.others...), "\n") + "\n"
}
