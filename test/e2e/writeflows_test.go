// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package e2e_test

import "testing"

// TestWriteFlows_FourStepsOnOneFixtureEndOnTheCommittedGolden drives the four write flows a session runs on one
// repository: a hunk split across two commits, an interactive rebase that reorders and squashes, a planted conflict
// resolved through the marker blocks, and a hard reset taken back through the journal. The final history and worktree
// state are pinned against the golden committed beside this test.
func TestWriteFlows_FourStepsOnOneFixtureEndOnTheCommittedGolden(t *testing.T) {
	given, when, then := newStage(t)

	given.
		aFixtureRepository().and().
		anEditedFileWithTwoHunks()

	when.
		runningTheFourWriteSteps()

	then.
		noError().and().
		theHunksSplitAcrossTwoCommits().and().
		theRebaseReorderedAndSquashed().and().
		theConflictResolvedThroughTheMarkers().and().
		theResetCameBackThroughTheJournal().and().
		theFinalStateMatchesTheCommittedGolden()
}
