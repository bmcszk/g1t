// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	commitTemplate = "\n# Enter the commit message for your changes.\n"
	amendTemplate  = "# Amend the commit message above.\n"
)

// Commit records the staged changes; an empty message opens the injected editor.
func (o *Ops) Commit(ctx context.Context, message string) (OpRecord, error) {
	if err := o.admit(ctx, OpCommit, false); err != nil {
		return OpRecord{}, err
	}
	text, err := o.commitMessage(ctx, message, commitTemplate)
	if err != nil {
		return OpRecord{}, fmt.Errorf("%s: %w", OpCommit, err)
	}

	return o.apply(ctx, &opPlan{kind: OpCommit, args: []string{"commit", messageFlag, text}, undo: true, inverse: o.rewrite})
}

// Amend replaces the newest commit, keeping its tree unless something is staged; an empty message opens the editor
// prefilled with the current message.
func (o *Ops) Amend(ctx context.Context, message string) (OpRecord, error) {
	if err := o.admit(ctx, OpAmend, false); err != nil {
		return OpRecord{}, err
	}
	current, err := o.lastMessage(ctx)
	if err != nil {
		return OpRecord{}, fmt.Errorf("%s: %w", OpAmend, err)
	}
	text, err := o.commitMessage(ctx, message, current+"\n\n"+amendTemplate)
	if err != nil {
		return OpRecord{}, fmt.Errorf("%s: %w", OpAmend, err)
	}

	return o.apply(ctx, &opPlan{kind: OpAmend, args: []string{"commit", "--amend", messageFlag, text}, undo: true, inverse: o.rewrite})
}

func (o *Ops) lastMessage(ctx context.Context) (string, error) {
	out, err := o.repo.Command("log", "-1", "--format=%B").Output(ctx)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(out)), nil
}

// commitMessage takes the caller's message, or fills a template for the editor and reads back what the user kept.
func (o *Ops) commitMessage(ctx context.Context, message, template string) (string, error) {
	if strings.TrimSpace(message) != "" {
		return message, nil
	}
	if o.deps.Editor == nil {
		return "", ErrNoEditor
	}

	path, err := o.messagePath(ctx)
	if err != nil {
		return "", err
	}
	if writeErr := os.WriteFile(path, []byte(template), 0o600); writeErr != nil {
		return "", writeErr
	}
	if editErr := o.deps.Editor(path); editErr != nil {
		return "", fmt.Errorf("editor: %w", editErr)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	text := cleanMessage(string(raw))
	if text == "" {
		return "", ErrEmptyMessage
	}

	return text, nil
}

// messagePath is git's own COMMIT_EDITMSG location, which follows worktrees and GIT_DIR.
func (o *Ops) messagePath(ctx context.Context) (string, error) {
	out, err := o.repo.Command("rev-parse", "--git-path", "COMMIT_EDITMSG").Output(ctx)
	if err != nil {
		return "", err
	}
	path := strings.TrimSpace(string(out))
	if filepath.IsAbs(path) {
		return path, nil
	}

	return filepath.Join(o.repo.Path, path), nil
}

// cleanMessage applies git's strip cleanup: comment lines and trailing whitespace go, the rest is the message.
func cleanMessage(raw string) string {
	lines := strings.Split(raw, "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.HasPrefix(line, "#") {
			continue
		}
		kept = append(kept, strings.TrimRight(line, " \t"))
	}

	return strings.TrimSpace(strings.Join(kept, "\n"))
}
