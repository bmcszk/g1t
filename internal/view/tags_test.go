// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/ui"
)

func TestTags_ListsTheTagsWithTheirKind(t *testing.T) {
	// given
	dir, _ := buildTagRepo(t)
	t.Chdir(dir)

	// when
	v := launchTags(t)

	// then
	assert.Equal(t, []string{"spot", "lightweight"}, tagCells(t, v, "spot")[:2])
	assert.Equal(t, []string{"v1.0.0", "annotated"}, tagCells(t, v, "v1.0.0")[:2])
}

func TestTags_NCreatesALightweightTag(t *testing.T) {
	// given
	dir, _ := buildTagRepo(t)
	t.Chdir(dir)
	v := launchTags(t)
	v.prompt = func(title, label string) (string, bool) {
		assert.Equal(t, "New tag", title)
		assert.Equal(t, "name", label)

		return "v2.0.0", true
	}
	v.pick = func(title string, options []string) (int, bool) {
		assert.Equal(t, "Create tag", title)
		assert.Equal(t, []string{tagLightweight, tagAnnotated}, options)

		return 0, true
	}

	// when
	pressKey(t, v.Actions(), ui.KeyN)

	// then
	assert.Equal(t, "commit", tagType(t, dir, "v2.0.0"))
	assert.Equal(t, "v2.0.0", tagCells(t, v, "v2.0.0")[0])
}

func TestTags_NCreatesAnAnnotatedTag(t *testing.T) {
	// given
	dir, _ := buildTagRepo(t)
	t.Chdir(dir)
	v := launchTags(t)
	v.prompt = func(string, string) (string, bool) { return "v3.0.0", true }
	v.pick = func(string, []string) (int, bool) { return 1, true }

	// when
	pressKey(t, v.Actions(), ui.KeyN)

	// then
	assert.Equal(t, "tag", tagType(t, dir, "v3.0.0"))
	assert.Equal(t, "v3.0.0", tagSubject(t, dir, "v3.0.0"))
	assert.Equal(t, "annotated", tagCells(t, v, "v3.0.0")[1])
}

func TestTags_NWithoutANameKeepsTheTags(t *testing.T) {
	// given
	dir, _ := buildTagRepo(t)
	t.Chdir(dir)
	v := launchTags(t)
	v.prompt = func(string, string) (string, bool) { return "", false }
	v.pick = func(string, []string) (int, bool) {
		require.FailNow(t, "no choice is offered without a name")

		return 0, false
	}

	// when
	pressKey(t, v.Actions(), ui.KeyN)

	// then
	assert.Equal(t, []string{"spot", "v1.0.0"}, tagNames(t, dir))
}

func TestTags_NChoiceDeclinedKeepsTheTags(t *testing.T) {
	// given
	dir, _ := buildTagRepo(t)
	t.Chdir(dir)
	v := launchTags(t)
	v.prompt = func(string, string) (string, bool) { return "v3.0.0", true }
	v.pick = func(string, []string) (int, bool) { return 0, false }

	// when
	pressKey(t, v.Actions(), ui.KeyN)

	// then
	assert.Equal(t, []string{"spot", "v1.0.0"}, tagNames(t, dir))
}

func TestTags_DeleteAsksAndRemovesTheTag(t *testing.T) {
	// given
	dir, _ := buildTagRepo(t)
	t.Chdir(dir)
	v := launchTags(t)
	answers := &fakeAnswers{confirm: true}
	v.deps = answers.deps()
	selectTag(t, v, "v1.0.0")

	// when
	pressKey(t, v.Actions(), ui.KeyShiftD)

	// then
	assert.Equal(t, []string{"spot"}, tagNames(t, dir))
	assert.Equal(t, []string{"Delete tag"}, answers.titles)
}

func TestTags_DeleteDeclinedKeepsTheTag(t *testing.T) {
	// given
	dir, _ := buildTagRepo(t)
	t.Chdir(dir)
	v := launchTags(t)
	v.deps = (&fakeAnswers{confirm: false}).deps()
	selectTag(t, v, "v1.0.0")

	// when
	pressKey(t, v.Actions(), ui.KeyShiftD)

	// then
	assert.Contains(t, tagNames(t, dir), "v1.0.0")
}

func TestTags_PushPublishesTheTag(t *testing.T) {
	// given
	dir, _ := buildTagRepo(t)
	t.Chdir(dir)
	v := launchTags(t)
	v.deps = (&fakeAnswers{confirm: true}).deps()
	selectTag(t, v, "spot")

	// when
	pressKey(t, v.Actions(), ui.KeyP)

	// then
	assert.Contains(t, remoteTags(t, dir), "refs/tags/spot")
}

func TestTags_PushDeclinedKeepsTheTagOffTheRemote(t *testing.T) {
	// given
	dir, _ := buildTagRepo(t)
	t.Chdir(dir)
	v := launchTags(t)
	v.deps = (&fakeAnswers{confirm: false}).deps()
	selectTag(t, v, "spot")

	// when
	pressKey(t, v.Actions(), ui.KeyP)

	// then
	assert.NotContains(t, remoteTags(t, dir), "refs/tags/spot")
}

func TestTags_SpaceChecksTheTagOut(t *testing.T) {
	// given
	dir, _ := buildTagRepo(t)
	t.Chdir(dir)
	v := launchTags(t)
	selectTag(t, v, "v1.0.0")

	// when
	pressKey(t, v.Actions(), ui.KeySpace)

	// then
	assert.Equal(t, "HEAD", headBranchOf(t, dir), "a tag checks out detached")
	assert.Equal(t, tagCommit(t, dir, "v1.0.0"), headOf(t, dir))
}

// ----------------------------------------------------------------------------
// Helpers...

func launchTags(t *testing.T) *Tags {
	t.Helper()
	v, ok := NewTags(tagsCmd).(*Tags)
	require.True(t, ok)
	require.NoError(t, newViewApp(t).inject(v, true))

	return v
}

// buildTagRepo lays out a repo with one lightweight and one annotated tag on the base commit.
func buildTagRepo(t *testing.T) (dir, bare string) {
	t.Helper()
	dir, bare = buildRefsRepo(t)
	runGit(t, dir, "tag", "spot")
	runGit(t, dir, "tag", "-a", "v1.0.0", "-m", "release one")

	return dir, bare
}

func selectTag(t *testing.T, v *Tags, name string) {
	t.Helper()
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		if strings.TrimSpace(v.GetTable().GetCell(row, 0).Text) != name {
			continue
		}
		v.GetTable().Select(row, 0)

		return
	}
	require.FailNowf(t, "tag row not found", "name %q", name)
}

func tagCells(t *testing.T, v *Tags, name string) []string {
	t.Helper()
	for row := 1; row < v.GetTable().GetRowCount(); row++ {
		fields := make([]string, 0, 3)
		for col := range 3 {
			fields = append(fields, strings.TrimSpace(v.GetTable().GetCell(row, col).Text))
		}
		if fields[0] == name {
			return fields
		}
	}
	require.FailNowf(t, "tag row not found", "name %q", name)

	return nil
}

func tagNames(t *testing.T, dir string) []string {
	t.Helper()

	return strings.Fields(runGit(t, dir, "tag", "-l"))
}

func tagType(t *testing.T, dir, name string) string {
	t.Helper()

	return strings.TrimSpace(runGit(t, dir, "cat-file", "-t", name))
}

func tagSubject(t *testing.T, dir, name string) string {
	t.Helper()

	return strings.TrimSpace(runGit(t, dir, "for-each-ref", "--format=%(contents:subject)", "refs/tags/"+name))
}

func remoteTags(t *testing.T, dir string) string {
	t.Helper()

	return runGit(t, dir, "ls-remote", "--tags", "origin")
}

// headBranchOf names the branch HEAD points at, or "HEAD" once the tag checkout detached it.
func headBranchOf(t *testing.T, dir string) string {
	t.Helper()

	return strings.TrimSpace(runGit(t, dir, "rev-parse", "--abbrev-ref", "HEAD"))
}

func tagCommit(t *testing.T, dir, name string) string {
	t.Helper()

	return strings.TrimSpace(runGit(t, dir, "rev-parse", name+"^{commit}"))
}
