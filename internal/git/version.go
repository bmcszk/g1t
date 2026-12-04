// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package git

import (
	"fmt"
	"strconv"
	"strings"
)

// Version is one git release.
type Version struct {
	Major int
	Minor int
	Patch int
}

// Feature is a git capability whose first release is recorded in featureFloors.
type Feature string

const (
	FeatureBranchShowCurrent Feature = "branch-show-current"
	FeatureSwitchRestore     Feature = "switch-restore"
	FeatureBlameIgnoreRev    Feature = "blame-ignore-rev"
	FeaturePathspecFromFile  Feature = "pathspec-from-file"
	FeatureMaintenance       Feature = "maintenance"
	FeatureLogDiffMerges     Feature = "log-diff-merges"
	FeatureCommitFixupAmend  Feature = "commit-fixup-amend"
	FeatureStatusShowStash   Feature = "status-show-stash"
	FeatureLogRemergeDiff    Feature = "log-remerge-diff"
	FeatureRebaseUpdateRefs  Feature = "rebase-update-refs"
)

// MinVersion is the oldest git g1t drives: 2.18 introduced the newest capability g1t always needs (stash push).
var MinVersion = Version{Major: 2, Minor: 18}

// featureFloors lists only the capabilities newer than MinVersion; everything older is assumed present.
var featureFloors = map[Feature]Version{
	FeatureBranchShowCurrent: {Major: 2, Minor: 22},
	FeatureSwitchRestore:     {Major: 2, Minor: 23},
	FeatureBlameIgnoreRev:    {Major: 2, Minor: 23},
	FeaturePathspecFromFile:  {Major: 2, Minor: 25},
	FeatureMaintenance:       {Major: 2, Minor: 29},
	FeatureLogDiffMerges:     {Major: 2, Minor: 31},
	FeatureCommitFixupAmend:  {Major: 2, Minor: 32},
	FeatureStatusShowStash:   {Major: 2, Minor: 35},
	FeatureLogRemergeDiff:    {Major: 2, Minor: 36},
	FeatureRebaseUpdateRefs:  {Major: 2, Minor: 38},
}

// ParseVersion reads the release out of `git --version` output.
func ParseVersion(out string) (Version, error) {
	fields := strings.Fields(out)
	if len(fields) < 3 || fields[0] != "git" || fields[1] != "version" {
		return Version{}, fmt.Errorf("parse git version: %q is not a git release line", strings.TrimSpace(out))
	}

	parts := strings.Split(fields[2], ".")
	if len(parts) < 3 {
		return Version{}, fmt.Errorf("parse git version: %q has no patch component", fields[2])
	}

	numbers := make([]int, 3)
	for i, part := range parts[:3] {
		number, err := strconv.Atoi(part)
		if err != nil {
			return Version{}, fmt.Errorf("parse git version: %q is not numeric", fields[2])
		}
		numbers[i] = number
	}

	return Version{Major: numbers[0], Minor: numbers[1], Patch: numbers[2]}, nil
}

func (v Version) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
}

func (v Version) AtLeast(floor Version) bool {
	if v.Major != floor.Major {
		return v.Major > floor.Major
	}
	if v.Minor != floor.Minor {
		return v.Minor > floor.Minor
	}

	return v.Patch >= floor.Patch
}

// Has reports whether the release offers a gated capability; an unrecorded feature is never assumed present.
func (v Version) Has(feature Feature) bool {
	floor, gated := featureFloors[feature]

	return gated && v.AtLeast(floor)
}
