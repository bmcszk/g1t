package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// The fixture is a small git-shaped Go project. Every writer, timestamp and message is pinned, so `git log` prints the
// same hashes and dates on every build and two runs of the tool draw the same bytes.
const (
	fixtureBranchMain = "main"

	gitConfigCmd = "config"

	fixtureAuthor    = "Ada Lovelace"
	fixtureEmail     = "ada@g1t.dev"
	fixtureBranch    = "feat/graph-lanes"
	fixtureMergeText = "merge the graph lane work"
)

// fixtureCommit is one commit of the fixture: the branch it lands on, its clock, and the files it writes or drops.
type fixtureCommit struct {
	branch  string
	when    string
	subject string
	files   map[string]string
}

// fixtureHistory is the repository the views read: a mainline, a merged feature branch that puts a second lane in the
// graph, and a small final patch that the diff view renders.
func fixtureHistory() []fixtureCommit {
	return []fixtureCommit{
		{
			branch: fixtureBranchMain, when: "2026-11-30T09:12:00+00:00", subject: "bootstrap the command",
			files: map[string]string{"README.md": fixtureReadme, "cmd/g1t/main.go": fixtureMain},
		},
		{
			branch: fixtureBranchMain, when: "2026-11-30T15:40:00+00:00", subject: "read the worktree through one seam",
			files: map[string]string{"internal/git/repo.go": fixtureRepo},
		},
		{
			branch: fixtureBranch, when: "2026-12-01T10:05:00+00:00", subject: "lane the commit graph",
			files: map[string]string{"internal/render/graph.go": fixtureGraph},
		},
		{
			branch: fixtureBranch, when: "2026-12-01T11:20:00+00:00", subject: "paint each lane with the skin palette",
			files: map[string]string{"internal/render/graph.go": fixtureGraphPainted},
		},
		{
			branch: fixtureBranchMain, when: "2026-12-02T08:30:00+00:00", subject: "list the worktree changes",
			files: map[string]string{"internal/view/status.go": fixtureStatus},
		},
		{
			branch: fixtureBranchMain, when: "2026-12-03T09:00:00+00:00", subject: fixtureMergeText,
		},
		{
			branch: fixtureBranchMain, when: "2026-12-04T09:30:00+00:00", subject: "stage rows on space",
			files: map[string]string{"internal/view/status.go": fixtureStatusStaged},
		},
	}
}

// worktreeChanges is the state the status view sections: one staged path, one unstaged path, and one untracked path.
var worktreeChanges = []struct {
	path    string
	content string
	staged  bool
}{
	{"internal/git/repo.go", fixtureRepoDirty, true},
	{"cmd/g1t/main.go", fixtureMainDirty, false},
	{"internal/git/tag.go", fixtureUntracked, false},
}

// buildFixture lays the fixture repository down at root, replacing whatever sat there before.
func buildFixture(root string) error {
	if err := os.RemoveAll(root); err != nil {
		return fmt.Errorf("clear the fixture: %w", err)
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return fmt.Errorf("create the fixture: %w", err)
	}
	for _, args := range [][]string{
		{"init", "-q"},
		{"symbolic-ref", "HEAD", "refs/heads/" + fixtureBranchMain},
		{gitConfigCmd, "user.name", fixtureAuthor},
		{gitConfigCmd, "user.email", fixtureEmail},
		{gitConfigCmd, "commit.gpgsign", "false"},
		{gitConfigCmd, "tag.gpgSign", "false"},
	} {
		if err := gitIn(root, args...); err != nil {
			return err
		}
	}
	for _, commit := range fixtureHistory() {
		if err := applyCommit(root, commit); err != nil {
			return err
		}
	}

	return leaveWorktreeDirty(root)
}

// applyCommit lands one commit: switch to its branch, write its files, and commit them under its own clock.
func applyCommit(root string, commit fixtureCommit) error {
	if err := switchBranch(root, commit.branch); err != nil {
		return err
	}
	if commit.files == nil {
		return mergeFixtureBranch(root, commit)
	}
	for path, content := range commit.files {
		if err := writeFixtureFile(root, path, content); err != nil {
			return err
		}
	}
	if err := gitIn(root, "add", "-A"); err != nil {
		return err
	}

	return gitAt(root, commit.when, "commit", "-q", "-m", commit.subject)
}

// switchBranch checks out the commit's branch, creating it on first use.
func switchBranch(root, branch string) error {
	if !branchExists(root, branch) {
		return gitIn(root, "checkout", "-q", "-b", branch)
	}

	return gitIn(root, "checkout", "-q", branch)
}

// branchExists reports whether the fixture already carries the branch.
func branchExists(root, branch string) bool {
	cmd := exec.CommandContext(context.Background(), "git", "rev-parse", "--verify", "--quiet", "refs/heads/"+branch)
	cmd.Dir = root

	return cmd.Run() == nil
}

// mergeFixtureBranch folds the feature branch back into the mainline, which is what draws the second lane.
func mergeFixtureBranch(root string, commit fixtureCommit) error {
	if err := gitIn(root, "checkout", "-q", fixtureBranchMain); err != nil {
		return err
	}

	return gitAt(root, commit.when, "merge", "-q", "--no-ff", "-m", commit.subject, fixtureBranch)
}

// leaveWorktreeDirty writes the staged, unstaged, and untracked changes the status view lists.
func leaveWorktreeDirty(root string) error {
	for _, change := range worktreeChanges {
		if err := writeFixtureFile(root, change.path, change.content); err != nil {
			return err
		}
		if !change.staged {
			continue
		}
		if err := gitIn(root, "add", change.path); err != nil {
			return err
		}
	}

	return nil
}

// writeFixtureFile writes one file of the fixture, creating its directory.
func writeFixtureFile(root, path, content string) error {
	full := filepath.Join(root, path)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}

	return nil
}

// gitIn runs one git command in the fixture.
func gitIn(root string, args ...string) error {
	return gitEnv(root, nil, args...)
}

// gitAt runs one git command with the fixture's pinned author and committer clock.
func gitAt(root, when string, args ...string) error {
	return gitEnv(root, []string{
		"GIT_AUTHOR_NAME=" + fixtureAuthor,
		"GIT_AUTHOR_EMAIL=" + fixtureEmail,
		"GIT_AUTHOR_DATE=" + when,
		"GIT_COMMITTER_NAME=" + fixtureAuthor,
		"GIT_COMMITTER_EMAIL=" + fixtureEmail,
		"GIT_COMMITTER_DATE=" + when,
	}, args...)
}

// gitEnv runs one git command with the fixture's identity on top of the process environment.
func gitEnv(root string, extra []string, args ...string) error {
	cmd := exec.CommandContext(context.Background(), "git", args...)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), extra...)
	cmd.Env = append(cmd.Env, "GIT_CONFIG_GLOBAL=dev/null", "GIT_CONFIG_NOSYSTEM=1", "TZ=UTC")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git %v: %w (%s)", args, err, out)
	}

	return nil
}
