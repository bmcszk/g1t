// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package gitops_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/gitops"
)

const (
	// combinedMessage is the subject git's squash editor leaves on the folded commit.
	combinedMessage = "two and three"

	// cleanBase is where the clean scenarios replay onto: upstream added a file, so nothing they touch conflicts.
	cleanBase = "upstream"

	// conflictBase rewrote the very line the oldest replayed commit owns.
	conflictBase = "conflicting"
)

func TestRebaseGoldens(t *testing.T) {
	for _, tt := range rebaseScenarios() {
		t.Run(tt.name, func(t *testing.T) {
			// given the one fixture every scenario replays
			h := rebaseFixture(t)
			if tt.fixup {
				h.write("d.txt", "fixed up\n")
				h.git("add", "d.txt")
				h.git("commit", "-q", "-m", "fixup! one")
			}
			before, patches := h.head(), commitPatches(t, h)
			if tt.message != "" {
				t.Setenv("GIT_EDITOR", messageEditor(t, tt.message))
			}

			// when git replays the todo list the sequence editor left behind
			state, err := h.ops().RebaseStart(t.Context(), cleanBase, gitops.RebaseOptions{
				Autosquash:     tt.autosquash,
				SequenceEditor: scriptEditor(t, tt.edit),
			})

			// then the subjects, the parents, and the tree are the ones the scenario promises
			require.NoError(t, err)
			assert.Equal(t, gitops.StateIdle, state.Kind)
			assert.Equal(t, tt.subjects, h.subjects())
			assert.Equal(t, contentTree(t, h, tt.files), h.tree())
			assert.NotEqual(t, before, h.head(), "the history was rewritten")
			assertLinear(t, h)
			if tt.check != nil {
				tt.check(t, h, patches)
			}
		})
	}
}

// rebaseScenario is one rewrite the todo editor can perform, with the history and the worktree it has to end on.
type rebaseScenario struct {
	name       string
	edit       string
	message    string
	autosquash bool
	fixup      bool
	subjects   string
	files      map[string]string
	check      func(t *testing.T, h *harness, patches map[string]string)
}

// rebaseScenarios is the golden table: the todo rewrite, the message editor's answer, and the promised end state.
func rebaseScenarios() []rebaseScenario {
	return []rebaseScenario{
		{
			name:     "reorder three commits",
			edit:     swapInstruction(2, 3),
			subjects: "two\nthree\none\nupstream\nalpha\nbase",
			files:    cleanFiles,
		},
		{
			name:     "squash two commits",
			edit:     `sed -i '2s/^pick/squash/' "$1"`,
			message:  combinedMessage,
			subjects: "three\n" + combinedMessage + "\nupstream\nalpha\nbase",
			files:    cleanFiles,
		},
		{
			name:       "fixup with autosquash",
			edit:       `exit 0`,
			autosquash: true,
			fixup:      true,
			subjects:   "three\ntwo\none\nupstream\nalpha\nbase",
			files:      fixedUpFiles,
			check: func(t *testing.T, h *harness, _ map[string]string) {
				assert.Equal(t, "fixed up\n", h.git("show", "HEAD~2:d.txt"), "the fixup folded into its target")
			},
		},
		{
			name:     "reword",
			edit:     `sed -i '1s/^pick/reword/' "$1"`,
			message:  "reworded one",
			subjects: "three\ntwo\nreworded one\nupstream\nalpha\nbase",
			files:    cleanFiles,
			check: func(t *testing.T, h *harness, patches map[string]string) {
				assert.Equal(t, patches["one"], h.git("show", "--format=", "--no-color", "HEAD~2"),
					"reword rewrites the message only, never the change the commit introduces")
			},
		},
	}
}

func TestRebase_ConflictLandsInProgressAndContinueCompletes(t *testing.T) {
	// given the base rewrote the line the oldest replayed commit owns
	h := rebaseFixture(t)
	ops := h.ops()

	// when
	state, err := ops.RebaseStart(t.Context(), conflictBase, gitops.RebaseOptions{SequenceEditor: noopEditor(t)})

	// then the stop is reported as state, not as an error
	require.NoError(t, err)
	assert.Equal(t, gitops.StateRebase, state.Kind)
	assert.Equal(t, "one", state.Step)
	assert.Equal(t, "UU a.txt", h.status())

	// when the conflict is resolved in that commit's favor and the rebase continued
	h.write("a.txt", "from-one\n")
	h.git("add", "a.txt")
	t.Setenv("GIT_EDITOR", noopEditor(t))
	require.NoError(t, ops.Continue(t.Context()))

	// then the rebase ran to completion
	state, ok, err := ops.InProgress(t.Context())
	require.NoError(t, err)
	assert.False(t, ok)
	assert.Equal(t, gitops.StateIdle, state.Kind)
	assert.Equal(t, "three\ntwo\none\nupstream edit\nalpha\nbase", h.subjects())
	assert.Equal(t, "from-one\n", h.read("a.txt"))
	assert.Empty(t, h.status())
}

func TestRebase_SkipDropsTheConflictingCommit(t *testing.T) {
	// given a conflicting rebase
	h := rebaseFixture(t)
	ops := h.ops()
	_, err := ops.RebaseStart(t.Context(), conflictBase, gitops.RebaseOptions{SequenceEditor: noopEditor(t)})
	require.NoError(t, err)

	// when
	t.Setenv("GIT_EDITOR", noopEditor(t))
	require.NoError(t, ops.Skip(t.Context()))

	// then the skipped commit is gone and the rest replayed
	assert.Equal(t, "three\ntwo\nupstream edit\nalpha\nbase", h.subjects())
	assert.Empty(t, h.status())
}

func TestRebaseAbort_RestoresHeadTreeAndStashList(t *testing.T) {
	// given a stashed change and a conflicting rebase on top of it
	h := rebaseFixture(t)
	h.write("b.txt", "stashed\n")
	h.git("stash", "push", "-q", "-m", "parked")
	before := snapshotOf(h)
	ops := h.ops()
	_, err := ops.RebaseStart(t.Context(), conflictBase, gitops.RebaseOptions{SequenceEditor: noopEditor(t)})
	require.NoError(t, err)

	// when
	require.NoError(t, ops.Abort(t.Context()))

	// then the worktree is exactly where it stood, stash list included
	assert.Equal(t, before, snapshotOf(h))
	state, ok, err := ops.InProgress(t.Context())
	require.NoError(t, err)
	assert.False(t, ok)
	assert.Equal(t, gitops.StateIdle, state.Kind)
}

func TestRebaseStart_RefusesADirtyTree(t *testing.T) {
	// given
	h := rebaseFixture(t)
	h.write("a.txt", "scribbled\n")
	head := h.head()

	// when
	_, err := h.ops().RebaseStart(t.Context(), cleanBase, gitops.RebaseOptions{SequenceEditor: noopEditor(t)})

	// then nothing ran
	require.ErrorIs(t, err, gitops.ErrDirtyWorktree)
	assert.Equal(t, head, h.head())
}

func TestRebaseStart_RefusesAnUntrackedFile(t *testing.T) {
	// given
	h := rebaseFixture(t)
	h.write("notes.txt", "scratch\n")

	// when
	_, err := h.ops().RebaseStart(t.Context(), cleanBase, gitops.RebaseOptions{SequenceEditor: noopEditor(t)})

	// then
	require.ErrorIs(t, err, gitops.ErrDirtyWorktree)
}

func TestRebaseStart_RefusesAnOperationInProgress(t *testing.T) {
	// given a merge stopped on a conflict
	h := rebaseFixture(t)
	h.conflict()
	head := h.head()

	// when
	_, err := h.ops().RebaseStart(t.Context(), cleanBase, gitops.RebaseOptions{SequenceEditor: noopEditor(t)})

	// then
	require.ErrorIs(t, err, gitops.ErrOpInProgress)
	assert.Equal(t, head, h.head())
}

func TestRebaseStart_RefusesReadOnly(t *testing.T) {
	// given
	h := rebaseFixture(t)
	ops := h.ops()
	ops.SetReadOnly(true)
	head := h.head()

	// when
	_, err := ops.RebaseStart(t.Context(), cleanBase, gitops.RebaseOptions{SequenceEditor: noopEditor(t)})

	// then
	require.ErrorIs(t, err, gitops.ErrReadOnly)
	assert.Equal(t, head, h.head())
}

func TestRebaseStart_RefusesAMissingBase(t *testing.T) {
	// given
	h := rebaseFixture(t)

	// when
	_, err := h.ops().RebaseStart(t.Context(), "", gitops.RebaseOptions{SequenceEditor: noopEditor(t)})

	// then
	require.ErrorIs(t, err, gitops.ErrNoRevision)
}

func TestRebaseStart_RefusesAMissingSequenceEditor(t *testing.T) {
	// given
	h := rebaseFixture(t)
	head := h.head()

	// when
	_, err := h.ops().RebaseStart(t.Context(), cleanBase, gitops.RebaseOptions{})

	// then nothing ran
	require.ErrorIs(t, err, gitops.ErrNoSequenceEditor)
	assert.Equal(t, head, h.head())
}

func TestInProgress_ReportsACleanRepositoryAsIdle(t *testing.T) {
	// given
	h := rebaseFixture(t)

	// when
	state, ok, err := h.ops().InProgress(t.Context())

	// then
	require.NoError(t, err)
	assert.False(t, ok)
	assert.Equal(t, gitops.StateIdle, state.Kind)
	assert.Empty(t, state.Step)
}

func TestInProgress_ReportsTheStoppedRebaseCommit(t *testing.T) {
	// given a rebase stopped to edit a commit
	h := rebaseFixture(t)
	editor := scriptEditor(t, `sed -i '1s/^pick/edit/' "$1"`)
	_, err := h.ops().RebaseStart(t.Context(), cleanBase, gitops.RebaseOptions{SequenceEditor: editor})
	require.NoError(t, err)

	// when
	state, ok, err := h.ops().InProgress(t.Context())

	// then
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, gitops.StateRebase, state.Kind)
	assert.Equal(t, "one", state.Step)
}

func TestInProgress_ReportsAMergeConflict(t *testing.T) {
	// given
	h := newHarness(t)
	h.conflict()

	// when
	state, ok, err := h.ops().InProgress(t.Context())

	// then
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, gitops.StateMerge, state.Kind)
	assert.Equal(t, "side", state.Step)
}

func TestInProgress_ReportsACherryPickConflict(t *testing.T) {
	// given
	h := newHarness(t)
	h.diverged()
	h.git("checkout", "-q", "side")
	require.Error(t, h.cherryPick("main"))

	// when
	state, ok, err := h.ops().InProgress(t.Context())

	// then
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, gitops.StateCherryPick, state.Kind)
	assert.Equal(t, "main", state.Step)
}

func TestInProgress_ReportsAStoppedRevert(t *testing.T) {
	// given
	h := newHarness(t)
	h.diverged()
	require.Error(t, h.failing("revert", "side"))

	// when
	state, ok, err := h.ops().InProgress(t.Context())

	// then
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, gitops.StateRevert, state.Kind)
}

func TestOpSteps_NamesTheMenuCommandsPerKind(t *testing.T) {
	// given
	kinds := []gitops.StateKind{gitops.StateRebase, gitops.StateMerge, gitops.StateCherryPick, gitops.StateRevert}

	// when
	steps := make(map[gitops.StateKind][]gitops.OpStep, len(kinds))
	for _, kind := range kinds {
		steps[kind] = gitops.Steps(kind)
	}

	// then
	assert.Equal(t, []gitops.OpStep{gitops.StepContinue, gitops.StepSkip, gitops.StepAbort}, steps[gitops.StateRebase])
	assert.Equal(t, []gitops.OpStep{gitops.StepContinue, gitops.StepAbort}, steps[gitops.StateMerge])
	assert.Equal(t, []gitops.OpStep{gitops.StepContinue, gitops.StepSkip, gitops.StepAbort}, steps[gitops.StateCherryPick])
	assert.Equal(t, []gitops.OpStep{gitops.StepContinue, gitops.StepSkip, gitops.StepAbort}, steps[gitops.StateRevert])
	assert.Empty(t, gitops.Steps(gitops.StateIdle))
}

func TestOpSteps_LabelsTheEntriesAsTheBannerSpellsThem(t *testing.T) {
	// given
	kind := gitops.StateRebase

	// when
	labels := gitops.Labels(kind)

	// then
	assert.Equal(t, []string{"rebase continue", "rebase skip", "rebase abort"}, labels)
}

func TestContinue_RefusesWithoutAnOperation(t *testing.T) {
	// given
	h := rebaseFixture(t)

	// when
	err := h.ops().Continue(t.Context())

	// then
	require.ErrorIs(t, err, gitops.ErrNoOperation)
}

func TestSkip_IsUnavailableForAMerge(t *testing.T) {
	// given
	h := newHarness(t)
	h.conflict()

	// when
	err := h.ops().Skip(t.Context())

	// then
	require.ErrorIs(t, err, gitops.ErrStepUnavailable)
}

func TestAbort_EndsAMergeConflict(t *testing.T) {
	// given a merge stopped on a conflict of side into main
	h := newHarness(t)
	h.diverged()
	before := snapshotOf(h)
	require.Error(t, h.failing("merge", "side"))

	// when
	require.NoError(t, h.ops().Abort(t.Context()))

	// then the merge is gone and main is exactly where it stood
	assert.Equal(t, before, snapshotOf(h))
	assert.Equal(t, "main", h.currentBranch())
}

// cleanFiles is the worktree the clean scenarios must end on: one file per replayed commit plus upstream's.
var cleanFiles = map[string]string{
	"README.md": "base\n",
	"a.txt":     "from-one\n",
	"b.txt":     "two\n",
	"c.txt":     "three\n",
	"u.txt":     "upstream\n",
}

// fixedUpFiles is cleanFiles plus the file the fixup commit folded in.
var fixedUpFiles = map[string]string{
	"README.md": "base\n",
	"a.txt":     "from-one\n",
	"b.txt":     "two\n",
	"c.txt":     "three\n",
	"d.txt":     "fixed up\n",
	"u.txt":     "upstream\n",
}

// contentTree builds the tree object the expected files add up to, straight from their content: the oracle for a
// scenario's tree hash is the worktree the scenario promises, never a rebase of its own.
func contentTree(t *testing.T, h *harness, files map[string]string) string {
	t.Helper()
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	list := make([]string, 0, len(names))
	for _, name := range names {
		sha := strings.TrimSpace(pipeGit(t, h, files[name], "hash-object", "-w", "--stdin"))
		list = append(list, "100644 blob "+sha+"\t"+name)
	}

	return strings.TrimSpace(pipeGit(t, h, strings.Join(list, "\n")+"\n", "mktree"))
}

// pipeGit runs one git command with stdin in the fixture worktree.
func pipeGit(t *testing.T, h *harness, stdin string, args ...string) string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = h.dir
	cmd.Stdin = strings.NewReader(stdin)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "git %v: %s", args, out)

	return string(out)
}

// commitPatches records the change every commit introduces, keyed by subject: what a rewrite must leave alone.
func commitPatches(t *testing.T, h *harness) map[string]string {
	t.Helper()
	patches := make(map[string]string)
	for line := range strings.SplitSeq(strings.TrimSpace(h.git("log", "--format=%H %s")), "\n") {
		sha, subject, ok := strings.Cut(line, " ")
		if ok {
			patches[subject] = h.git("show", "--format=", "--no-color", sha)
		}
	}

	return patches
}

// rebaseFixture lays out the repository every scenario replays: three commits on main that one file each, a clean
// upstream commit, and a conflicting upstream commit that rewrote the line the oldest replayed commit owns.
func rebaseFixture(t *testing.T) *harness {
	t.Helper()
	h := newHarness(t)
	h.write("a.txt", "start\n")
	h.commitAll("alpha")
	h.git("checkout", "-q", "-b", cleanBase)
	h.write("u.txt", "upstream\n")
	h.commitAll("upstream")
	h.git("checkout", "-q", "-b", conflictBase, "main")
	h.write("a.txt", "upstream\n")
	h.commitAll("upstream edit")
	h.git("checkout", "-q", "main")
	h.write("a.txt", "from-one\n")
	h.commitAll("one")
	h.write("b.txt", "two\n")
	h.commitAll("two")
	h.write("c.txt", "three\n")
	h.commitAll("three")

	return h
}

// repoSnapshot is what an aborted operation has to leave untouched.
type repoSnapshot struct {
	head   string
	tree   string
	stash  []string
	status string
}

func snapshotOf(h *harness) repoSnapshot {
	return repoSnapshot{
		head:   h.head(),
		tree:   strings.TrimSpace(h.git("write-tree")),
		stash:  stashOf(h),
		status: h.status(),
	}
}

// scriptEditor writes the program git runs as GIT_SEQUENCE_EDITOR and returns the command for it; git hands the todo
// file over as the first argument.
func scriptEditor(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "sequence-editor.sh")
	require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\nset -e\n"+body+"\n"), 0o600))
	require.NoError(t, os.Chmod(path, 0o700))

	return path
}

func noopEditor(t *testing.T) string {
	t.Helper()

	return scriptEditor(t, "exit 0")
}

// swapInstruction exchanges the text of two instruction lines, which is what the editor's reorder keys write.
func swapInstruction(first, second int) string {
	return `awk -v a=` + strconv.Itoa(first) + ` -v b=` + strconv.Itoa(second) +
		` 'NR==a{x=$0;next} NR==b{print;print x;next} {print}' "$1" > "$1.tmp" && mv "$1.tmp" "$1"`
}

// messageEditor writes the editor git runs for a commit message, so a reword lands on a fixed subject.
func messageEditor(t *testing.T, message string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "message-editor.sh")
	body := "#!/bin/sh\nprintf '%s\\n' '" + message + "' > \"$1\"\n"
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
	require.NoError(t, os.Chmod(path, 0o700))

	return path
}

// assertLinear checks one straight line of history: every commit has exactly one parent, the next one in the log.
func assertLinear(t *testing.T, h *harness) {
	t.Helper()
	lines := strings.Split(strings.TrimSpace(h.git("log", "--format=%H %P")), "\n")
	for i := range len(lines) - 1 {
		fields := strings.Fields(lines[i])
		require.Len(t, fields, 2, "commit %d has one parent", i)
		require.Equal(t, strings.Fields(lines[i+1])[0], fields[1], "commit %d hangs off the next", i)
	}
	require.Len(t, strings.Fields(lines[len(lines)-1]), 1, "the root commit has no parent")
}

func stashOf(h *harness) []string {
	out := strings.TrimSpace(h.git("stash", "list"))
	if out == "" {
		return nil
	}

	return strings.Split(out, "\n")
}

// subjects lists the commit subjects newest first.
func (h *harness) subjects() string {
	return strings.TrimSpace(h.git("log", "--format=%s"))
}

func TestContinue_HandsTheTerminalToGitsMessageEditor(t *testing.T) {
	// given a conflicting rebase and a session that can stand aside while a child owns the screen
	h := rebaseFixture(t)
	ops := h.ops()
	_, err := ops.RebaseStart(t.Context(), conflictBase, gitops.RebaseOptions{SequenceEditor: noopEditor(t)})
	require.NoError(t, err)
	h.write("a.txt", "from-one\n")
	h.git("add", "a.txt")
	t.Setenv("GIT_EDITOR", noopEditor(t))
	h.suspend = func(run func() error) error {
		h.suspended++

		return run()
	}
	ops = h.ops()

	// when the rebase continues and git starts the commit-message editor
	require.NoError(t, ops.Continue(t.Context()))

	// then the editor ran with the terminal handed over
	assert.Equal(t, 1, h.suspended)
}
