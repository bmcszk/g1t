// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package integration_test

import "testing"

func TestGitDataLayer_OneRepoRunsLoadersWriteLoopAndWatcher(t *testing.T) {
	given, when, then := newStage(t)

	given.
		aFixtureRepository().and().
		aWatcherOnTheRepository()

	when.
		runningTheDataLayerLoop()

	then.
		noError().and().
		everyStepLandedInSequence().and().
		loadersListedTheFixtureRows().and().
		stagingLeftTheCommitAlone().and().
		commitMovedHeadAndClearedStatus().and().
		branchCheckoutLandedOnTheNewBranch().and().
		stashRoundTripClearedThenRestoredTheWorktree().and().
		pushPublishedHeadToTheRemote().and().
		pullFastForwardedOntoTheRemoteCommit().and().
		exactlyOneCoalescedTickFiredForTheRefWrite()
}
