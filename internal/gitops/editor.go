// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/google/shlex"
)

// editorVariables is git's own editor precedence, highest first; core.editor sits between the two.
var editorVariables = []string{"GIT_EDITOR", "VISUAL", "EDITOR"}

// ResolveEditorCommand returns the editor command git would run for this worktree.
func ResolveEditorCommand(getenv func(string) string, coreEditor string) (string, error) {
	if command := strings.TrimSpace(getenv("GIT_EDITOR")); command != "" {
		return command, nil
	}
	if command := strings.TrimSpace(coreEditor); command != "" {
		return command, nil
	}
	for _, name := range editorVariables[1:] {
		if command := strings.TrimSpace(getenv(name)); command != "" {
			return command, nil
		}
	}

	return "", ErrNoEditor
}

// NewEditor builds the editor that runs command (arguments allowed) with the file path appended.
func NewEditor(command string) (Editor, error) {
	args, err := shlex.Split(command)
	if err != nil {
		return nil, fmt.Errorf("editor %q: %w", command, err)
	}
	if len(args) == 0 {
		return nil, ErrNoEditor
	}
	binary, err := exec.LookPath(args[0])
	if err != nil {
		return nil, fmt.Errorf("editor %q: %w", command, err)
	}

	return func(path string) error {
		cmd := exec.CommandContext(context.Background(), binary, append(args[1:], path)...)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr

		return cmd.Run()
	}, nil
}

// DefaultEditor resolves this worktree's editor and returns the Editor that runs it; a view wraps it in Suspend.
func (o *Ops) DefaultEditor(ctx context.Context) (Editor, error) {
	coreEditor, err := o.coreEditor(ctx)
	if err != nil {
		return nil, err
	}
	command, err := ResolveEditorCommand(os.Getenv, coreEditor)
	if err != nil {
		return nil, err
	}

	return NewEditor(command)
}

func (o *Ops) coreEditor(ctx context.Context) (string, error) {
	out, err := o.repo.Command("config", "--get", "core.editor").Output(ctx)
	if err != nil {
		if isExit(err, 1) {
			return "", nil
		}

		return "", err
	}

	return strings.TrimSpace(string(out)), nil
}
