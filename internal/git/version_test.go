// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package git_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/git"
)

func TestParseVersion_ReadsReleaseFromProbeOutput(t *testing.T) {
	tests := []struct {
		name string
		out  string
		want git.Version
	}{
		{
			name: "plain release",
			out:  "git version 2.56.1\n",
			want: git.Version{Major: 2, Minor: 56, Patch: 1},
		},
		{
			name: "apple build suffix",
			out:  "git version 2.39.3 (Apple Git-145)",
			want: git.Version{Major: 2, Minor: 39, Patch: 3},
		},
		{
			name: "windows build suffix",
			out:  "git version 2.40.1.windows.1",
			want: git.Version{Major: 2, Minor: 40, Patch: 1},
		},
		{
			name: "release candidate suffix",
			out:  "git version 2.18.0.rc1",
			want: git.Version{Major: 2, Minor: 18},
		},
		{
			name: "three digit release",
			out:  "git version 2.100.13",
			want: git.Version{Major: 2, Minor: 100, Patch: 13},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// when
			got, err := git.ParseVersion(tt.out)

			// then
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestParseVersion_RejectsOutputWithoutRelease(t *testing.T) {
	tests := []struct {
		name string
		out  string
	}{
		{name: "empty", out: ""},
		{name: "blank lines", out: "\n\n"},
		{name: "no version keyword", out: "git 2.56.1"},
		{name: "missing release", out: "git version"},
		{name: "non numeric release", out: "git version x.y.z"},
		{name: "two components", out: "git version 2.56"},
		{name: "patch not numeric", out: "git version 2.56.x"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// when
			_, err := git.ParseVersion(tt.out)

			// then
			require.Error(t, err)
			assert.Contains(t, err.Error(), "git version")
		})
	}
}

func TestVersionString_FormatsRelease(t *testing.T) {
	// given
	version := git.Version{Major: 2, Minor: 56, Patch: 1}

	// when
	got := version.String()

	// then
	assert.Equal(t, "2.56.1", got)
}

func TestVersionAtLeast_ComparesEveryComponent(t *testing.T) {
	tests := []struct {
		name  string
		have  git.Version
		floor git.Version
		want  bool
	}{
		{name: "same release", have: git.Version{Major: 2, Minor: 18, Patch: 0}, floor: git.Version{Major: 2, Minor: 18, Patch: 0}, want: true},
		{name: "newer patch", have: git.Version{Major: 2, Minor: 18, Patch: 1}, floor: git.Version{Major: 2, Minor: 18, Patch: 0}, want: true},
		{name: "older patch", have: git.Version{Major: 2, Minor: 18, Patch: 0}, floor: git.Version{Major: 2, Minor: 18, Patch: 1}, want: false},
		{name: "newer minor", have: git.Version{Major: 2, Minor: 19, Patch: 0}, floor: git.Version{Major: 2, Minor: 18, Patch: 9}, want: true},
		{name: "older minor", have: git.Version{Major: 2, Minor: 17, Patch: 99}, floor: git.Version{Major: 2, Minor: 18, Patch: 0}, want: false},
		{name: "newer major", have: git.Version{Major: 3, Minor: 0, Patch: 0}, floor: git.Version{Major: 2, Minor: 38, Patch: 0}, want: true},
		{name: "older major", have: git.Version{Major: 1, Minor: 99, Patch: 99}, floor: git.Version{Major: 2, Minor: 18, Patch: 0}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// when
			got := tt.have.AtLeast(tt.floor)

			// then
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestMinVersion_IsStashPushFloor(t *testing.T) {
	// when
	got := git.MinVersion

	// then
	assert.Equal(t, git.Version{Major: 2, Minor: 18}, got)
}

// gatedFeatures pins every feature floor to the upstream release notes that introduced it.
var gatedFeatures = []struct {
	feature git.Feature
	floor   git.Version
}{
	{feature: git.FeatureBranchShowCurrent, floor: git.Version{Major: 2, Minor: 22, Patch: 0}},
	{feature: git.FeatureSwitchRestore, floor: git.Version{Major: 2, Minor: 23, Patch: 0}},
	{feature: git.FeatureBlameIgnoreRev, floor: git.Version{Major: 2, Minor: 23, Patch: 0}},
	{feature: git.FeaturePathspecFromFile, floor: git.Version{Major: 2, Minor: 25, Patch: 0}},
	{feature: git.FeatureMaintenance, floor: git.Version{Major: 2, Minor: 29, Patch: 0}},
	{feature: git.FeatureLogDiffMerges, floor: git.Version{Major: 2, Minor: 31, Patch: 0}},
	{feature: git.FeatureCommitFixupAmend, floor: git.Version{Major: 2, Minor: 32, Patch: 0}},
	{feature: git.FeatureStatusShowStash, floor: git.Version{Major: 2, Minor: 35, Patch: 0}},
	{feature: git.FeatureLogRemergeDiff, floor: git.Version{Major: 2, Minor: 36, Patch: 0}},
	{feature: git.FeatureRebaseUpdateRefs, floor: git.Version{Major: 2, Minor: 38, Patch: 0}},
}

func TestVersionHas_AllowsFeatureAtItsFloor(t *testing.T) {
	for _, tt := range gatedFeatures {
		t.Run(string(tt.feature), func(t *testing.T) {
			// when
			got := tt.floor.Has(tt.feature)

			// then
			assert.True(t, got, "%s must be supported by %s", tt.feature, tt.floor)
		})
	}
}

func TestVersionHas_DeniesFeatureBeforeItsFloor(t *testing.T) {
	for _, tt := range gatedFeatures {
		t.Run(string(tt.feature), func(t *testing.T) {
			// given
			older := git.Version{Major: tt.floor.Major, Minor: tt.floor.Minor - 1, Patch: 99}

			// when
			got := older.Has(tt.feature)

			// then
			assert.False(t, got, "%s must not be supported by %s", tt.feature, older)
		})
	}
}

func TestVersionHas_DeniesUnknownFeature(t *testing.T) {
	// given
	newest := git.Version{Major: 99, Minor: 0, Patch: 0}

	// when
	got := newest.Has(git.Feature("no-such-feature"))

	// then
	assert.False(t, got)
}

func TestVersionHas_DeniesGatedFeaturesOnFloorRelease(t *testing.T) {
	// given
	floor := git.MinVersion

	// when
	got := floor.Has(git.FeatureRebaseUpdateRefs)

	// then
	assert.False(t, got)
}
