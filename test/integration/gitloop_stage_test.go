// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package integration_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/dao"
	"github.com/bmcszk/g1t/internal/git"
	"github.com/bmcszk/g1t/internal/gitops"
	"github.com/bmcszk/g1t/internal/resource"
)

const (
	fixtureDate   = "2026-01-02T03:04:05Z"
	baseSubject   = "base"
	secondSubject = "second"
	otherSubject  = "other clone"
	topicBranch   = "topic-e2e"
	stashMessage  = "wip"
	readmePath    = "README.md"
	remoteName    = "origin"
	settleWindow  = 6 * time.Second
	quietWindow   = 3 * time.Second
	filePerms     = 0o600
	dirPerms      = 0o750
)

type stage struct {
	*testing.T
	require *require.Assertions

	root  string
	work  string
	bare  string
	other string

	ops     *gitops.Ops
	watcher *dao.Watcher
	ticks   *tickCounter

	baseHead string
	baseTree string

	listedBranches []dao.BranchRow
	listedCommits  []dao.CommitRow
	listedChanges  []dao.StatusRow
	listedStashes  []dao.StashRow
	stagedChanges  []dao.StatusRow
	committedRows  []dao.CommitRow
	branchRows     []dao.BranchRow
	pushedStashes  []dao.StashRow
	poppedStashes  []dao.StashRow
	poppedChanges  []dao.StatusRow
	pushedTip      string
	pulledTip      string
	otherHead      string
	ticksSeen      int

	steps []checkpoint
	err   error
}

type checkpoint struct {
	name    string
	head    string
	tree    string
	written string
	status  string
	branch  string
	ticks   int
}

type tickCounter struct {
	mx    sync.Mutex
	count int
	fired chan struct{}
}

func newStage(t *testing.T) (given, when, then *stage) {
	t.Helper()

	root := t.TempDir()
	s := &stage{
		T:       t,
		require: require.New(t),
		root:    root,
		work:    filepath.Join(root, "work"),
		bare:    filepath.Join(root, "origin.git"),
		other:   filepath.Join(root, "other"),
		ticks:   newTickCounter(),
	}

	return s, s, s
}

func (s *stage) and() *stage {
	return s
}

func newTickCounter() *tickCounter {
	return &tickCounter{fired: make(chan struct{}, 16)}
}

func (c *tickCounter) Refresh(context.Context) error {
	c.mx.Lock()
	c.count++
	c.mx.Unlock()

	select {
	case c.fired <- struct{}{}:
	default:
	}

	return nil
}

func (c *tickCounter) countSeen() int {
	c.mx.Lock()
	defer c.mx.Unlock()

	return c.count
}

func (c *tickCounter) reset() {
	c.mx.Lock()
	c.count = 0
	c.mx.Unlock()

	for {
		select {
		case <-c.fired:
		default:
			return
		}
	}
}

func (c *tickCounter) awaitSilence(window time.Duration) {
	for {
		select {
		case <-c.fired:
		case <-time.After(window):
			return
		}
	}
}

func (c *tickCounter) awaitOne(within time.Duration) error {
	select {
	case <-c.fired:
		return nil
	case <-time.After(within):
		return fmt.Errorf("no coalesced tick within %s", within)
	}
}

func (c *tickCounter) awaitNone(window time.Duration) error {
	select {
	case <-c.fired:
		return fmt.Errorf("a second coalesced tick fired within %s", window)
	case <-time.After(window):
		return nil
	}
}

func (s *stage) aFixtureRepository() *stage {
	s.fixEnvironment()

	s.require.NoError(os.MkdirAll(s.work, dirPerms))
	s.mustGitIn(s.root, "init", "-q", "--bare", s.bare)
	s.mustGitIn(s.bare, "symbolic-ref", "HEAD", "refs/heads/main")
	s.mustGit("init", "-q")
	s.mustGit("symbolic-ref", "HEAD", "refs/heads/main")
	s.mustGit("config", "user.name", "G1t Test")
	s.mustGit("config", "user.email", "test@example.com")
	s.mustGit("config", "commit.gpgsign", "false")
	s.require.NoError(s.write(readmePath, "base\n"))
	s.mustGit("add", "-A")
	s.mustGit("commit", "-q", "-m", baseSubject)
	s.mustGit("remote", "add", remoteName, s.bare)
	s.mustGit("push", "-q", "-u", remoteName, "main")

	s.mustGitIn(s.root, "clone", "-q", s.bare, s.other)
	s.mustGitIn(s.other, "config", "user.name", "G1t Other")
	s.mustGitIn(s.other, "config", "user.email", "other@example.com")
	s.mustGitIn(s.other, "config", "commit.gpgsign", "false")

	s.baseHead = s.mustTrimGit("rev-parse", "HEAD")
	s.baseTree = s.mustTrimGit("rev-parse", "HEAD^{tree}")
	s.ops = gitops.New(git.Repo{Path: s.work}, gitops.Deps{
		Confirm: func(string, string) bool { return true },
		Ack:     func(string, string, string) bool { return true },
	})

	return s
}

func (s *stage) aWatcherOnTheRepository() *stage {
	s.watcher = dao.NewWatcher(s.work, s.ticks)
	s.require.NoError(s.watcher.Start())
	s.Cleanup(s.watcher.Terminate)

	return s
}

func (s *stage) fixEnvironment() {
	for k, v := range map[string]string{
		"GIT_CONFIG_GLOBAL":   os.DevNull,
		"GIT_CONFIG_NOSYSTEM": "1",
		"GIT_AUTHOR_DATE":     fixtureDate,
		"GIT_COMMITTER_DATE":  fixtureDate,
	} {
		s.Setenv(k, v)
	}
}

func (s *stage) runningTheDataLayerLoop() *stage {
	s.mark("fixture")

	return s.
		run(s.listingRealRows).
		run(s.stagingTheEdit).
		run(s.committingTheEdit).
		run(s.creatingAndCheckingOutTheBranch).
		run(s.stashingTheWork).
		run(s.poppingTheStash).
		run(s.pushingTheBranch).
		run(s.pullingTheRemoteCommit)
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

func (s *stage) listingRealRows() error {
	branches, err := s.branches()
	if err != nil {
		return err
	}
	s.listedBranches = branches
	commits, err := s.commits()
	if err != nil {
		return err
	}
	s.listedCommits = commits
	changes, err := s.changes()
	if err != nil {
		return err
	}
	s.listedChanges = changes
	stashes, err := s.stashes()
	if err != nil {
		return err
	}
	s.listedStashes = stashes
	s.mark("listed")

	return nil
}

func (s *stage) stagingTheEdit() error {
	if err := s.write(readmePath, "staged\n"); err != nil {
		return err
	}
	if _, err := s.ops.Stage(s.Context(), readmePath); err != nil {
		return err
	}
	staged, err := s.changes()
	if err != nil {
		return err
	}
	s.stagedChanges = staged
	s.mark("staged")

	return nil
}

func (s *stage) committingTheEdit() error {
	if _, err := s.ops.Commit(s.Context(), secondSubject); err != nil {
		return err
	}
	commits, err := s.commits()
	if err != nil {
		return err
	}
	s.committedRows = commits
	s.mark("committed")

	return nil
}

func (s *stage) creatingAndCheckingOutTheBranch() error {
	s.ticks.awaitSilence(quietWindow)
	s.ticks.reset()
	if _, err := s.ops.CreateBranch(s.Context(), topicBranch, ""); err != nil {
		return err
	}
	if err := s.ticks.awaitOne(settleWindow); err != nil {
		return err
	}
	if err := s.ticks.awaitNone(quietWindow); err != nil {
		return err
	}
	s.ticksSeen = s.ticks.countSeen()
	if _, err := s.ops.Checkout(s.Context(), topicBranch); err != nil {
		return err
	}
	branches, err := s.branches()
	if err != nil {
		return err
	}
	s.branchRows = branches
	s.mark("branched")

	return nil
}

func (s *stage) stashingTheWork() error {
	if err := s.write(readmePath, "wip\n"); err != nil {
		return err
	}
	if _, err := s.ops.StashPush(s.Context(), stashMessage); err != nil {
		return err
	}
	stashes, err := s.stashes()
	if err != nil {
		return err
	}
	s.pushedStashes = stashes
	s.mark("stashed")

	return nil
}

func (s *stage) poppingTheStash() error {
	if _, err := s.ops.StashPop(s.Context(), ""); err != nil {
		return err
	}
	stashes, err := s.stashes()
	if err != nil {
		return err
	}
	s.poppedStashes = stashes
	changes, err := s.changes()
	if err != nil {
		return err
	}
	s.poppedChanges = changes
	s.mark("popped")

	return nil
}

func (s *stage) pushingTheBranch() error {
	if _, err := s.ops.Push(s.Context(), remoteName, topicBranch); err != nil {
		return err
	}
	tip, err := s.remoteTip(topicBranch)
	if err != nil {
		return err
	}
	s.pushedTip = tip
	s.mark("pushed")

	return nil
}

func (s *stage) pullingTheRemoteCommit() error {
	otherHead, err := s.pushFromTheOtherClone()
	if err != nil {
		return err
	}
	s.otherHead = otherHead
	if _, pullErr := s.ops.Pull(s.Context(), remoteName, topicBranch); pullErr != nil {
		return pullErr
	}
	tip, err := s.remoteTip(topicBranch)
	if err != nil {
		return err
	}
	s.pulledTip = tip
	s.mark("pulled")

	return nil
}

func (s *stage) pushFromTheOtherClone() (string, error) {
	if err := s.prepareOtherClone(); err != nil {
		return "", err
	}
	if err := writeFile(s.other, "other.txt", "from the other clone\n"); err != nil {
		return "", err
	}
	for _, args := range [][]string{
		{"add", "-A"},
		{"commit", "-q", "-m", otherSubject},
		{"push", "-q", remoteName, topicBranch},
	} {
		if _, err := s.gitIn(s.other, args...); err != nil {
			return "", err
		}
	}

	return s.trimGitIn(s.other, "rev-parse", "HEAD")
}

func (s *stage) prepareOtherClone() error {
	for _, args := range [][]string{
		{"fetch", "-q", remoteName},
		{"checkout", "-q", "-B", topicBranch, "origin/" + topicBranch},
	} {
		if _, err := s.gitIn(s.other, args...); err != nil {
			return err
		}
	}

	return nil
}

func (s *stage) mark(name string) {
	if s.err != nil {
		return
	}
	step, err := s.checkpoint(name)
	if err != nil {
		s.err = err

		return
	}
	s.steps = append(s.steps, step)
}

func (s *stage) checkpoint(name string) (checkpoint, error) {
	head, err := s.trimGit("rev-parse", "HEAD")
	if err != nil {
		return checkpoint{}, err
	}
	tree, err := s.trimGit("rev-parse", "HEAD^{tree}")
	if err != nil {
		return checkpoint{}, err
	}
	written, err := s.trimGit("write-tree")
	if err != nil {
		return checkpoint{}, err
	}
	status, err := s.git("status", "--porcelain")
	if err != nil {
		return checkpoint{}, err
	}
	branch, err := s.trimGit("symbolic-ref", "--short", "HEAD")
	if err != nil {
		return checkpoint{}, err
	}

	return checkpoint{
		name:    name,
		head:    head,
		tree:    tree,
		written: written,
		status:  status,
		branch:  branch,
		ticks:   s.ticks.countSeen(),
	}, nil
}

func (s *stage) branches() ([]dao.BranchRow, error) {
	rows, err := s.list("git/branches")

	return rowsOf[dao.BranchRow](rows, err)
}

func (s *stage) commits() ([]dao.CommitRow, error) {
	rows, err := s.list("git/commits")

	return rowsOf[dao.CommitRow](rows, err)
}

func (s *stage) changes() ([]dao.StatusRow, error) {
	rows, err := s.list("git/status")

	return rowsOf[dao.StatusRow](rows, err)
}

func (s *stage) stashes() ([]dao.StashRow, error) {
	rows, err := s.list("git/stashes")

	return rowsOf[dao.StashRow](rows, err)
}

func (s *stage) list(address string) ([]any, error) {
	accessor, err := dao.AccessorFor(nil, resource.GVR(address))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", address, err)
	}

	rows, err := accessor.List(s.Context(), s.work)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", address, err)
	}

	return rows, nil
}

func rowsOf[T any](rows []any, err error) ([]T, error) {
	if err != nil {
		return nil, err
	}
	typed := make([]T, 0, len(rows))
	for _, row := range rows {
		value, ok := row.(T)
		if !ok {
			return nil, fmt.Errorf("row %T does not cast to the expected type", row)
		}
		typed = append(typed, value)
	}

	return typed, nil
}

func (s *stage) write(name, content string) error {
	return writeFile(s.work, name, content)
}

func writeFile(dir, name, content string) error {
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), dirPerms); err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	if err := os.WriteFile(path, []byte(content), filePerms); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}

	return nil
}

func (s *stage) git(args ...string) (string, error) {
	return s.gitIn(s.work, args...)
}

func (s *stage) gitIn(dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(s.Context(), "git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("git %v: %w: %s", args, err, strings.TrimSpace(string(out)))
	}

	return string(out), nil
}

func (s *stage) trimGit(args ...string) (string, error) {
	out, err := s.git(args...)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(out), nil
}

func (s *stage) trimGitIn(dir string, args ...string) (string, error) {
	out, err := s.gitIn(dir, args...)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(out), nil
}

func (s *stage) mustGit(args ...string) {
	s.Helper()

	_, err := s.git(args...)
	s.require.NoError(err)
}

func (s *stage) mustGitIn(dir string, args ...string) {
	s.Helper()

	_, err := s.gitIn(dir, args...)
	s.require.NoError(err)
}

func (s *stage) mustTrimGit(args ...string) string {
	s.Helper()

	out, err := s.trimGit(args...)
	s.require.NoError(err)

	return out
}

func (s *stage) remoteTip(ref string) (string, error) {
	out, err := s.git("ls-remote", remoteName, ref)
	if err != nil {
		return "", err
	}
	fields := strings.Fields(out)
	if len(fields) == 0 {
		return "", fmt.Errorf("remote %s has no %s branch", remoteName, ref)
	}

	return fields[0], nil
}

func (s *stage) step(name string) checkpoint {
	for _, step := range s.steps {
		if step.name == name {
			return step
		}
	}
	s.require.FailNowf("missing checkpoint", "step %q was never recorded", name)

	return checkpoint{}
}

func (s *stage) stepNames() []string {
	names := make([]string, 0, len(s.steps))
	for _, step := range s.steps {
		names = append(names, step.name)
	}

	return names
}

func (s *stage) noError() *stage {
	s.require.NoError(s.err)

	return s
}

func (s *stage) everyStepLandedInSequence() *stage {
	s.require.Equal(
		[]string{"fixture", "listed", "staged", "committed", "branched", "stashed", "popped", "pushed", "pulled"},
		s.stepNames(),
	)

	return s
}

func (s *stage) loadersListedTheFixtureRows() *stage {
	s.require.NotEmpty(s.listedBranches)
	s.require.Equal("main", s.listedBranches[0].Name)
	s.require.Equal(dao.BranchSectionLocal, s.listedBranches[0].Section)
	s.require.True(s.listedBranches[0].Head)
	s.require.Equal(s.baseHead, s.listedBranches[0].OID)
	s.require.Equal(baseSubject, s.listedBranches[0].Subject)
	s.require.Equal([]string{"main"}, branchNames(s.listedBranches, dao.BranchSectionLocal))
	s.require.Equal([]string{"origin/main"}, branchNames(s.listedBranches, dao.BranchSectionRemote))

	s.require.NotEmpty(s.listedCommits)
	s.require.Equal(s.baseHead, s.listedCommits[0].SHA)
	s.require.Equal(baseSubject, s.listedCommits[0].Subject)
	s.require.Equal("G1t Test", s.listedCommits[0].Author)
	s.require.Empty(s.listedChanges)
	s.require.Empty(s.listedStashes)

	return s
}

func branchNames(rows []dao.BranchRow, section dao.BranchSection) []string {
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		if row.Section == section {
			names = append(names, row.Name)
		}
	}

	return names
}

func (s *stage) stagingLeftTheCommitAlone() *stage {
	step := s.step("staged")
	s.require.Equal(s.baseHead, step.head)
	s.require.Equal(s.baseTree, step.tree)
	s.require.Equal("M  "+readmePath+"\n", step.status)
	s.require.NotEqual(s.baseTree, step.written)
	s.require.Len(s.stagedChanges, 1)
	s.require.Equal(dao.StatusSectionStaged, s.stagedChanges[0].Section)
	s.require.Equal(readmePath, s.stagedChanges[0].Path)
	s.require.Equal("M", s.stagedChanges[0].Code)

	return s
}

func (s *stage) commitMovedHeadAndClearedStatus() *stage {
	step := s.step("committed")
	s.require.NotEqual(s.baseHead, step.head)
	s.require.Empty(step.status)
	s.require.Equal(step.tree, step.written)
	s.require.NotEmpty(s.committedRows)
	s.require.Equal(step.head, s.committedRows[0].SHA)
	s.require.Equal(secondSubject, s.committedRows[0].Subject)
	s.require.Equal([]string{s.baseHead}, s.committedRows[0].Parents)

	return s
}

func (s *stage) branchCheckoutLandedOnTheNewBranch() *stage {
	step := s.step("branched")
	s.require.Equal(topicBranch, step.branch)
	s.require.Equal(s.step("committed").head, step.head)
	s.require.Equal(step.tree, step.written)
	s.require.NotEmpty(s.branchRows)
	current, ok := branchRow(s.branchRows, topicBranch)
	s.require.True(ok, "branch %q missing from the loader rows", topicBranch)
	s.require.True(current.Head)
	s.require.Equal(step.head, current.OID)
	s.require.Equal(secondSubject, current.Subject)

	return s
}

func branchRow(rows []dao.BranchRow, name string) (dao.BranchRow, bool) {
	for _, row := range rows {
		if row.Name == name {
			return row, true
		}
	}

	return dao.BranchRow{}, false
}

func (s *stage) stashRoundTripClearedThenRestoredTheWorktree() *stage {
	s.require.Len(s.pushedStashes, 1)
	s.require.Equal("stash@{0}", s.pushedStashes[0].Ref)
	s.require.Equal("On "+topicBranch+": "+stashMessage, s.pushedStashes[0].Message)
	s.require.Equal(fixtureDate, s.pushedStashes[0].Date.Format("2006-01-02T15:04:05Z07:00"))
	s.require.Empty(s.poppedStashes)
	s.require.Len(s.poppedChanges, 1)
	s.require.Equal(dao.StatusSectionUnstaged, s.poppedChanges[0].Section)
	s.require.Equal(readmePath, s.poppedChanges[0].Path)
	s.require.Equal("M", s.poppedChanges[0].Code)

	s.require.Empty(s.step("stashed").status)
	s.require.Equal(" M "+readmePath+"\n", s.step("popped").status)
	s.require.Equal(s.step("committed").head, s.step("popped").head)

	return s
}

func (s *stage) pushPublishedHeadToTheRemote() *stage {
	step := s.step("pushed")
	s.require.Equal(s.step("committed").head, step.head)
	s.require.Equal(step.head, s.pushedTip)

	return s
}

func (s *stage) pullFastForwardedOntoTheRemoteCommit() *stage {
	step := s.step("pulled")
	s.require.NotEqual(s.pushedTip, s.otherHead)
	s.require.Equal(s.otherHead, step.head)
	s.require.Equal(s.otherHead, s.pulledTip)
	s.require.Equal(" M "+readmePath+"\n", step.status)
	s.require.Equal(step.tree, step.written)
	s.require.Equal(otherSubject, s.newestCommitSubject())

	return s
}

func (s *stage) newestCommitSubject() string {
	out, err := s.trimGit("log", "-1", "--format=%s")
	s.require.NoError(err)

	return out
}

func (s *stage) exactlyOneCoalescedTickFiredForTheRefWrite() *stage {
	s.require.Equal(1, s.ticksSeen)
	s.require.Equal(1, s.step("branched").ticks)

	return s
}
