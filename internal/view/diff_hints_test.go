// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"

	"github.com/bmcszk/g1t/internal/ui"
)

// stagingKeys are the diff bindings that only mean something when the patch has a worktree side to stage.
var stagingKeys = []tcell.Key{ui.KeySpace, ui.KeyV, ui.KeyA, ui.KeyT}

func TestDiff_HintsOnACommitDiffLeaveOutTheKeysThatNeedAWorktree(t *testing.T) {
	// given the patch of a commit, whose rows are history and cannot be staged
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	v := launchDiffCommit(t, f.second)

	// when
	got := diffHintKeys(v)

	// then the staging keys are not offered, while the keys that shape the patch still are
	for _, k := range stagingKeys {
		assert.NotContains(t, got, tcell.KeyNames[k], "a commit diff cannot use %q", tcell.KeyNames[k])
	}
	for _, k := range []tcell.Key{tcell.KeyLeft, tcell.KeyRight, ui.KeyLeftBracket, ui.KeyRightBracket, ui.KeyW, ui.KeyShiftW} {
		assert.Contains(t, got, tcell.KeyNames[k], "a commit diff still offers %q", tcell.KeyNames[k])
	}
}

func TestDiff_HintsOnAWorktreeDiffOfferTheStagingKeys(t *testing.T) {
	// given the patch of one worktree path, which is the side staging writes to
	f := buildDiffRepo(t)
	t.Chdir(f.dir)
	v := launchDiffFile(t, "a.txt", false)

	// when
	got := diffHintKeys(v)

	// then every staging key is offered
	for _, k := range stagingKeys {
		assert.Contains(t, got, tcell.KeyNames[k], "a worktree diff offers %q", tcell.KeyNames[k])
	}
}

func diffHintKeys(v ResourceViewer) []string {
	hh := v.Hints()
	kk := make([]string, 0, len(hh))
	for _, h := range hh {
		kk = append(kk, h.Mnemonic)
	}

	return kk
}
