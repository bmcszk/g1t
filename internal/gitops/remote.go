// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops

import (
	"context"
	"fmt"
	"strings"
)

const remoteCmd = "remote"

// Push publishes branch to the remote.
func (o *Ops) Push(ctx context.Context, remote, branch string) (OpRecord, error) {
	if err := o.admit(ctx, OpPush, false); err != nil {
		return OpRecord{}, err
	}
	if err := targetArgs(OpPush, remote, branch); err != nil {
		return OpRecord{}, err
	}

	return o.apply(ctx, &opPlan{kind: OpPush, args: []string{pushCmd, remote, branch}})
}

// PushForce overwrites the remote branch under a lease; the caller has to type remote/branch back to approve it.
func (o *Ops) PushForce(ctx context.Context, remote, branch string) (OpRecord, error) {
	if err := o.admit(ctx, OpPushForce, false); err != nil {
		return OpRecord{}, err
	}
	if err := targetArgs(OpPushForce, remote, branch); err != nil {
		return OpRecord{}, err
	}
	phrases := remote + "/" + branch
	if !o.acknowledge("Force push", "Overwrite "+phrases+" on the remote? Type "+phrases+" to confirm.", phrases) {
		return OpRecord{}, fmt.Errorf("%s: %w", OpPushForce, ErrDeclined)
	}

	return o.apply(ctx, &opPlan{kind: OpPushForce, args: []string{pushCmd, "--force-with-lease", remote, branch}})
}

// PushUpstream publishes HEAD to the named branch on remote, which is the branch a local branch tracks when the two names differ.
func (o *Ops) PushUpstream(ctx context.Context, remote, branch string) (OpRecord, error) {
	if err := o.admit(ctx, OpPush, false); err != nil {
		return OpRecord{}, err
	}
	if err := targetArgs(OpPush, remote, branch); err != nil {
		return OpRecord{}, err
	}

	return o.apply(ctx, &opPlan{kind: OpPush, args: []string{pushCmd, remote, "HEAD:" + branch}})
}

// Pull merges the remote branch into the current one without opening an editor.
func (o *Ops) Pull(ctx context.Context, remote, branch string) (OpRecord, error) {
	if err := o.admit(ctx, OpPull, false); err != nil {
		return OpRecord{}, err
	}
	if err := targetArgs(OpPull, remote, branch); err != nil {
		return OpRecord{}, err
	}

	return o.apply(ctx, &opPlan{kind: OpPull, args: []string{"pull", "--no-edit", remote, branch}})
}

// Fetch updates the remote-tracking refs; the worktree stays as it is.
func (o *Ops) Fetch(ctx context.Context, remote string) (OpRecord, error) {
	if err := o.admit(ctx, OpFetch, false); err != nil {
		return OpRecord{}, err
	}
	if strings.TrimSpace(remote) == "" {
		return OpRecord{}, fmt.Errorf("%s: %w", OpFetch, ErrNoRemote)
	}

	return o.apply(ctx, &opPlan{kind: OpFetch, args: []string{"fetch", remote}})
}

// Prune drops the remote-tracking branches that no longer exist on the remote; it touches the local repo only, and it
// cannot be undone because the dropped refs' object names are never captured.
func (o *Ops) Prune(ctx context.Context, remote string) (OpRecord, error) {
	if err := o.admit(ctx, OpRemotePrune, false); err != nil {
		return OpRecord{}, err
	}
	if strings.TrimSpace(remote) == "" {
		return OpRecord{}, fmt.Errorf("%s: %w", OpRemotePrune, ErrNoRemote)
	}
	if !o.acknowledge("Prune remote", "Drop the remote-tracking branches of "+remote+
		" that no longer exist on it? Not undoable. Type prune to confirm.", "prune") {
		return OpRecord{}, fmt.Errorf("%s: %w", OpRemotePrune, ErrDeclined)
	}

	return o.apply(ctx, &opPlan{kind: OpRemotePrune, args: []string{"remote", "prune", remote}})
}

// AddRemote registers a named remote URL next to the one origin the repo already has.
func (o *Ops) AddRemote(ctx context.Context, name, url string) (OpRecord, error) {
	if err := o.admit(ctx, OpRemoteAdd, false); err != nil {
		return OpRecord{}, err
	}
	if err := remoteURLArgs(OpRemoteAdd, name, url); err != nil {
		return OpRecord{}, err
	}

	return o.apply(ctx, &opPlan{kind: OpRemoteAdd, args: []string{remoteCmd, addCommand, name, url}})
}

// SetRemoteURL points an existing remote at url.
func (o *Ops) SetRemoteURL(ctx context.Context, name, url string) (OpRecord, error) {
	if err := o.admit(ctx, OpRemoteSetURL, false); err != nil {
		return OpRecord{}, err
	}
	if err := remoteURLArgs(OpRemoteSetURL, name, url); err != nil {
		return OpRecord{}, err
	}

	return o.apply(ctx, &opPlan{kind: OpRemoteSetURL, args: []string{remoteCmd, "set-url", name, url}})
}

// RemoveRemote deletes a remote after a confirm; its remote-tracking branches go with it.
func (o *Ops) RemoveRemote(ctx context.Context, name string) (OpRecord, error) {
	if err := o.admit(ctx, OpRemoteRemove, false); err != nil {
		return OpRecord{}, err
	}
	if strings.TrimSpace(name) == "" {
		return OpRecord{}, fmt.Errorf("%s: %w", OpRemoteRemove, ErrNoRemote)
	}
	if !o.ask("Remove remote", "Remove remote "+name+"? Its remote-tracking branches go with it.") {
		return OpRecord{}, fmt.Errorf("%s: %w", OpRemoteRemove, ErrDeclined)
	}

	return o.apply(ctx, &opPlan{kind: OpRemoteRemove, args: []string{remoteCmd, "remove", name}})
}

func remoteURLArgs(kind OpKind, name, url string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("%s: %w", kind, ErrNoRemote)
	}
	if strings.TrimSpace(url) == "" {
		return fmt.Errorf("%s: %w", kind, ErrNoURL)
	}

	return nil
}

func targetArgs(kind OpKind, remote, branch string) error {
	if strings.TrimSpace(remote) == "" {
		return fmt.Errorf("%s: %w", kind, ErrNoRemote)
	}
	if strings.TrimSpace(branch) == "" {
		return fmt.Errorf("%s: %w", kind, ErrNoBranch)
	}

	return nil
}
