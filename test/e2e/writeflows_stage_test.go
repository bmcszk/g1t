// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package e2e_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/git"
	"github.com/bmcszk/g1t/internal/gitops"
	"github.com/bmcszk/g1t/internal/gitpipe"
)

const (
	// fixtureDate gives every commit of the fixture the same timestamp, so the whole flow, the golden included, is
	// reproducible. The history stays linear, so equal dates cannot shuffle the log order.
	fixtureDate   = "2026-01-02T03:04:05Z"
	fixtureAuthor = "G1t Write Flow"
	fixtureEmail  = "writeflow@example.com"

	flowFile   = "lines.txt"
	lineCount  = 12
	earlyLine  = 2
	earlyText  = "E02"
	middleLine = 11
	middleText = "M11"

	seedSubject     = "seed"
	earlySubject    = "early change"
	middleSubject   = "middle change"
	squashedSubject = "early and middle"
	sideBranch      = "side"
	sideSubject     = "side edit"
	sideText        = "side E02"

	patchContext = 3

	goldenLogHeader    = "## git log --format=%H,%s\n"
	goldenStatusHeader = "## git status --porcelain (blank means the worktree is clean)\n"
	goldenFile         = "writeflows.golden"

	filePerms = 0o600
	dirPerms  = 0o750
)

func TestMain(m *testing.M) {
	for k, v := range map[string]string{
		"GIT_CONFIG_GLOBAL":   os.DevNull,
		"GIT_CONFIG_NOSYSTEM": "1",
		"GIT_AUTHOR_DATE":     fixtureDate,
		"GIT_COMMITTER_DATE":  fixtureDate,
	} {
		if err := os.Setenv(k, v); err != nil {
			fmt.Fprintf(os.Stderr, "set %s: %v\n", k, err)
			os.Exit(1)
		}
	}

	os.Exit(m.Run())
}

// stage is the one fixture repository plus the state each of the four write steps left behind, so the assertions read
// the flow's outcome instead of re-running it.
type stage struct {
	*testing.T
	require *require.Assertions

	work string
	ops  *gitops.Ops
	seed string

	splitSubjects      []string
	splitParentContent string
	splitContent       string

	rebaseSubjects []string
	rebaseContent  string
	rebaseTree     string
	rebaseIndex    string

	pickState    gitops.OpState
	pickBlocks   []gitops.ConflictBlock
	pickConflict string
	pickResolved string
	pickSubjects []string
	pickHead     string
	pickTree     string
	pickStatus   string

	resetHead  string
	undoStep   gitops.Step
	undoHead   string
	undoTree   string
	undoStatus string

	finalLog    string
	finalStatus string

	err error
}

func newStage(t *testing.T) (given, when, then *stage) {
	t.Helper()
	s := &stage{T: t, require: require.New(t), work: filepath.Join(t.TempDir(), "work")}

	return s, s, s
}

func (s *stage) and() *stage {
	return s
}

// aFixtureRepository builds the one repository every step of the flow rewrites, at one seed commit holding the
// numbered file.
func (s *stage) aFixtureRepository() *stage {
	s.require.NoError(os.MkdirAll(s.work, dirPerms))
	s.git("init", "-q")
	s.git("symbolic-ref", "HEAD", "refs/heads/main")
	s.git("config", "user.name", fixtureAuthor)
	s.git("config", "user.email", fixtureEmail)
	s.git("config", "commit.gpgsign", "false")
	s.write(flowFile, numberedLines())
	s.commitAll(seedSubject)
	s.seed = s.trim("rev-parse", "HEAD")
	s.ops = gitops.New(git.Repo{Path: s.work}, gitops.Deps{
		Confirm: func(string, string) bool { return true },
		Ack:     func(string, string, string) bool { return true },
	})

	return s
}

// anEditedFileWithTwoHunks changes one line near the top and one near the bottom, which git prints as two hunks.
func (s *stage) anEditedFileWithTwoHunks() *stage {
	s.write(flowFile, numberedLinesEdited(map[int]string{earlyLine: earlyText, middleLine: middleText}))

	return s
}

// runningTheFourWriteSteps is the workflow under test: the four write flows run one after the other on the fixture.
func (s *stage) runningTheFourWriteSteps() *stage {
	return s.
		run(s.splittingTheHunksAcrossTwoCommits).
		run(s.reorderingAndSquashingThroughTheOps).
		run(s.resolvingThePlantedConflict).
		run(s.undoingTheResetThroughTheJournal).
		run(s.capturingTheFinalState)
}

func (s *stage) run(step func() error) *stage {
	if s.err != nil {
		return s
	}
	if err := step(); err != nil {
		s.err = err
	}

	return s
}

// splittingTheHunksAcrossTwoCommits stages the bottom hunk, commits it, then stages the top hunk and commits that, so
// one edited file lands in two commits through line staging.
func (s *stage) splittingTheHunksAcrossTwoCommits() error {
	if err := s.stageHunk(1); err != nil { // hunk 1 is the bottom change, the one git numbers second
		return err
	}
	if _, err := s.ops.Commit(s.Context(), middleSubject); err != nil {
		return err
	}
	if err := s.stageHunk(0); err != nil { // the top change is all the worktree diff still holds
		return err
	}
	if _, err := s.ops.Commit(s.Context(), earlySubject); err != nil {
		return err
	}

	s.splitSubjects = s.subjects()
	s.splitParentContent = s.git("show", "HEAD~1:"+flowFile)
	s.splitContent = s.read(flowFile)

	return nil
}

// stageHunk hands one whole hunk of the worktree diff to the transformer and stages the patch it builds.
func (s *stage) stageHunk(hunk int) error {
	lines, err := gitpipe.DiffWorktree(s.Context(), git.Repo{Path: s.work}, gitpipe.DiffOpts{Context: patchContext})
	if err != nil {
		return err
	}
	patch, err := gitpipe.PatchFor(lines, s.hunkRefs(lines, hunk))
	if err != nil {
		return err
	}
	_, err = s.ops.StageSelection(s.Context(), patch)

	return err
}

// reorderingAndSquashingThroughTheOps replays the seed..HEAD todo through a stub sequence editor that swaps the two
// picks and squashes the second, with a fixed message for the folded commit.
func (s *stage) reorderingAndSquashingThroughTheOps() error {
	s.Setenv("GIT_EDITOR", scriptEditor(s.T, "message-editor.sh", "printf '%s\\n' '"+squashedSubject+"' > \"$1\""))
	_, err := s.ops.RebaseStart(s.Context(), s.seed, gitops.RebaseOptions{
		SequenceEditor: scriptEditor(s.T, "sequence-editor.sh", swapAndSquashSecond),
	})
	if err != nil {
		return err
	}

	s.rebaseSubjects = s.subjects()
	s.rebaseContent = s.read(flowFile)
	s.rebaseTree = s.trim("rev-parse", "HEAD^{tree}")
	s.rebaseIndex = s.trim("write-tree")

	return nil
}

// resolvingThePlantedConflict puts a second writer on the line the squash rewrote, replays that commit, and resolves
// the stop block by block through the marker resolver before the menu finishes the pick.
func (s *stage) resolvingThePlantedConflict() error {
	side := s.sideEdit()

	state, err := s.ops.CherryPick(s.Context(), []string{side})
	if err != nil {
		return err
	}
	s.pickState = state
	blocks, err := s.ops.ConflictBlocks(s.Context(), flowFile)
	if err != nil {
		return err
	}
	s.pickBlocks = blocks
	s.pickConflict = s.status()
	if err := s.ops.ResolveConflict(s.Context(), flowFile, []gitops.ConflictSide{gitops.SideTheirs}); err != nil {
		return err
	}
	s.pickResolved = s.read(flowFile)
	s.Setenv("GIT_EDITOR", scriptEditor(s.T, "noop-editor.sh", "exit 0"))
	if err := s.ops.Continue(s.Context()); err != nil {
		return err
	}

	s.pickSubjects = s.subjects()
	s.pickHead = s.trim("rev-parse", "HEAD")
	s.pickTree = s.trim("rev-parse", "HEAD^{tree}")
	s.pickStatus = s.status()

	return nil
}

// sideEdit commits the conflicting change on its own branch and returns the commit the flow picks.
func (s *stage) sideEdit() string {
	s.git("checkout", "-q", "-b", sideBranch, s.seed)
	s.write(flowFile, numberedLinesEdited(map[int]string{earlyLine: sideText}))
	s.commitAll(sideSubject)
	sha := s.trim("rev-parse", "HEAD")
	s.git("checkout", "-q", "main")

	return sha
}

// undoingTheResetThroughTheJournal throws the two rewritten commits away with a hard reset and takes the reset back.
func (s *stage) undoingTheResetThroughTheJournal() error {
	if _, err := s.ops.Reset(s.Context(), s.seed, gitops.ResetHard); err != nil {
		return err
	}
	s.resetHead = s.trim("rev-parse", "HEAD")
	step, err := s.ops.History().Undo(s.Context())
	if err != nil {
		return err
	}

	s.undoStep = step
	s.undoHead = s.trim("rev-parse", "HEAD")
	s.undoTree = s.trim("rev-parse", "HEAD^{tree}")
	s.undoStatus = s.status()

	return nil
}

// capturingTheFinalState reads the two commands the golden pins.
func (s *stage) capturingTheFinalState() error {
	s.finalLog = strings.TrimRight(s.git("log", "--format=%H,%s"), "\n")
	s.finalStatus = strings.TrimRight(s.git("status", "--porcelain"), "\n")

	return nil
}

// hunkRefs resolves every body line of one hunk to the reference the diff view hands the transformer.
func (s *stage) hunkRefs(lines []gitpipe.DiffLine, want int) []gitpipe.DiffLineRef {
	s.Helper()
	refs := make([]gitpipe.DiffLineRef, 0, len(lines))
	file, hunk, index := "", -1, 0
	for _, line := range lines {
		if line.Kind == gitpipe.DiffFileHdr {
			if rest, ok := strings.CutPrefix(line.Text, "--- a/"); ok {
				file, _, _ = strings.Cut(rest, "\t")
			}
			continue
		}
		if line.Kind == gitpipe.DiffHunkHdr {
			hunk++
			index = 0
			continue
		}
		if hunk == want && file != "" {
			refs = append(refs, gitpipe.DiffLineRef{File: file, HunkIdx: hunk, LineIdx: index})
		}
		index++
	}
	s.require.NotEmpty(refs, "hunk %d holds no lines in the worktree diff", want)

	return refs
}

func (s *stage) noError() *stage {
	s.require.NoError(s.err)

	return s
}

// theHunksSplitAcrossTwoCommits pins the split: two commits, the first carrying the bottom hunk alone.
func (s *stage) theHunksSplitAcrossTwoCommits() *stage {
	s.require.Equal([]string{earlySubject, middleSubject, seedSubject}, s.splitSubjects)
	s.require.Equal(numberedLinesEdited(map[int]string{middleLine: middleText}), s.splitParentContent)
	s.require.Equal(numberedLinesEdited(map[int]string{earlyLine: earlyText, middleLine: middleText}), s.splitContent)

	return s
}

// theRebaseReorderedAndSquashed pins the rewrite: one folded commit on the seed, message included, with a clean index.
func (s *stage) theRebaseReorderedAndSquashed() *stage {
	s.require.Equal([]string{squashedSubject, seedSubject}, s.rebaseSubjects)
	s.require.Equal(numberedLinesEdited(map[int]string{earlyLine: earlyText, middleLine: middleText}), s.rebaseContent)
	s.require.Equal(s.rebaseTree, s.rebaseIndex)

	return s
}

// theConflictResolvedThroughTheMarkers pins the stop, both marker sides, the picked resolution, and the finished pick.
func (s *stage) theConflictResolvedThroughTheMarkers() *stage {
	s.require.Equal(gitops.StateCherryPick, s.pickState.Kind)
	s.require.Equal(sideSubject, s.pickState.Step)
	s.require.Equal("UU "+flowFile, s.pickConflict)
	s.require.Len(s.pickBlocks, 1)
	s.require.Equal([]string{earlyText + "\n"}, s.pickBlocks[0].Ours)
	s.require.Equal([]string{sideText + "\n"}, s.pickBlocks[0].Theirs)
	s.require.Equal(numberedLinesEdited(map[int]string{earlyLine: sideText, middleLine: middleText}), s.pickResolved)
	s.require.Equal([]string{sideSubject, squashedSubject, seedSubject}, s.pickSubjects)
	s.require.Empty(s.pickStatus)

	return s
}

// theResetCameBackThroughTheJournal pins the reset really moved HEAD and that the undo put the commit and its tree back.
func (s *stage) theResetCameBackThroughTheJournal() *stage {
	s.require.Equal(s.seed, s.resetHead)
	s.require.Equal(gitops.OpResetHard, s.undoStep.Kind)
	s.require.Equal(sideSubject, s.undoStep.Subject)
	s.require.Equal(s.pickHead, s.undoHead)
	s.require.Equal(s.pickTree, s.undoTree)
	s.require.Empty(s.undoStatus)

	return s
}

// theFinalStateMatchesTheCommittedGolden compares the two commands the contract names against the golden file.
func (s *stage) theFinalStateMatchesTheCommittedGolden() *stage {
	raw, err := os.ReadFile(filepath.Join("testdata", goldenFile))
	s.require.NoError(err, "the committed golden is the oracle of this test")
	s.require.Equal(string(raw), s.composedGolden())

	return s
}

// composedGolden lays the two commands out under their headers; a clean worktree leaves the status section blank.
func (s *stage) composedGolden() string {
	state := goldenLogHeader + s.finalLog + "\n" + goldenStatusHeader
	if s.finalStatus == "" {
		return state
	}

	return state + s.finalStatus + "\n"
}

func (s *stage) git(args ...string) string {
	s.Helper()
	cmd := exec.CommandContext(s.Context(), "git", args...)
	cmd.Dir = s.work
	out, err := cmd.CombinedOutput()
	s.require.NoError(err, "git %v: %s", args, out)

	return string(out)
}

func (s *stage) trim(args ...string) string {
	s.Helper()

	return strings.TrimSpace(s.git(args...))
}

func (s *stage) subjects() []string {
	s.Helper()

	return strings.Split(strings.TrimSpace(s.git("log", "--format=%s")), "\n")
}

func (s *stage) status() string {
	s.Helper()

	return strings.TrimRight(s.git("status", "--porcelain"), "\n")
}

func (s *stage) write(name, content string) {
	s.Helper()
	path := filepath.Join(s.work, name)
	s.require.NoError(os.MkdirAll(filepath.Dir(path), dirPerms))
	s.require.NoError(os.WriteFile(path, []byte(content), filePerms))
}

func (s *stage) read(name string) string {
	s.Helper()
	raw, err := os.ReadFile(filepath.Join(s.work, name))
	s.require.NoError(err)

	return string(raw)
}

func (s *stage) commitAll(message string) {
	s.Helper()
	s.git("add", "-A")
	s.git("commit", "-q", "-m", message)
}

// swapAndSquashSecond is the todo rewrite the reorder and squash keys write: the two picks swap places and the second
// one folds into the first.
const swapAndSquashSecond = `awk 'NR==1{a=$0;next} NR==2{print; print "squash" substr(a,5); next} {print}' "$1" > "$1.tmp"` +
	"\n" + `mv "$1.tmp" "$1"`

// scriptEditor writes a program git runs as a sequence or message editor and returns its path; it lives outside the
// fixture worktree, so a clean-tree check never sees it.
func scriptEditor(t *testing.T, name, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\nset -e\n"+body+"\n"), filePerms))
	require.NoError(t, os.Chmod(path, 0o700))

	return path
}

func numberedLines() string {
	var out strings.Builder
	for i := 1; i <= lineCount; i++ {
		fmt.Fprintf(&out, "line%02d\n", i)
	}

	return out.String()
}

// numberedLinesEdited rewrites the listed 1-based lines, keeping every other one.
func numberedLinesEdited(changes map[int]string) string {
	lines := strings.Split(strings.TrimRight(numberedLines(), "\n"), "\n")
	for number, text := range changes {
		lines[number-1] = text
	}

	return strings.Join(lines, "\n") + "\n"
}
