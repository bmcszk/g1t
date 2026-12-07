// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package git_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/git"
)

func TestCommandOutput_ReturnsStdout(t *testing.T) {
	// given
	f := newFixture(t)
	f.commitAll("empty root")

	// when
	out, err := f.repo.Command("log", "--format=%s").Output(context.Background())

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"empty root", "root"}, strings.Split(strings.TrimSpace(string(out)), "\n"))
}

func TestCommandOutput_ReportsExitErrorWithStderr(t *testing.T) {
	// given
	f := newFixture(t)
	cmd := f.repo.Command("rev-parse", "--verify", "refs/heads/no-such-branch")

	// when
	_, err := cmd.Output(context.Background())

	// then
	require.Error(t, err)
	var exitErr *git.ExitError
	require.ErrorAs(t, err, &exitErr)
	assert.NotZero(t, exitErr.Code)
	assert.Contains(t, exitErr.Stderr, "fatal")
	assert.Contains(t, err.Error(), "rev-parse")
}

func TestCommandOutput_ReportsStartError(t *testing.T) {
	// given
	cmd := git.Repo{Path: filepath.Join(t.TempDir(), "gone")}.Command("status")

	// when
	_, err := cmd.Output(context.Background())

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no such file or directory")
}

func TestCommandRun_ReturnsNilOnSuccess(t *testing.T) {
	// given
	f := newFixture(t)
	f.write("a.txt", "content\n")

	// when
	err := f.repo.Command("add", "a.txt").Run(context.Background())

	// then
	require.NoError(t, err)
	assert.Equal(t, []string{"a.txt"}, strings.Split(strings.TrimSpace(f.run("diff", "--cached", "--name-only")), "\n"))
}

func TestCommandOutput_HonoursContextDeadline(t *testing.T) {
	// given
	f := newFixture(t)
	pidFile := filepath.Join(t.TempDir(), "hook.pid")
	f.blockStatusOnHook(pidFile)
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	// when
	_, err := f.repo.Command("status", "--porcelain=v2").Output(ctx)

	// then
	require.ErrorIs(t, err, context.DeadlineExceeded)
	requireNoProcess(t, f.hookPID(pidFile))
}

func TestCommandStream_StreamsLinesInOrder(t *testing.T) {
	// given
	f := newFixture(t)
	f.commitAll("second commit")
	stream, err := f.repo.Command("log", "--format=%s").Stream(context.Background())
	require.NoError(t, err)

	// when
	var lines []string
	for line := range stream.Lines() {
		lines = append(lines, line)
	}

	// then
	require.NoError(t, stream.Wait())
	assert.Equal(t, []string{"second commit", "root"}, lines)
}

func TestCommandStream_ReportsStderrLines(t *testing.T) {
	// given
	f := newFixture(t)
	stream, err := f.repo.Command("rev-parse", "--verify", "refs/heads/no-such-branch").Stream(context.Background())
	require.NoError(t, err)

	// when
	var stderr []string
	drained := make(chan struct{})
	go func() {
		defer close(drained)
		for line := range stream.Errors() {
			stderr = append(stderr, line)
		}
	}()
	waitErr := stream.Wait()
	<-drained

	// then
	require.Error(t, waitErr)
	assert.Len(t, stderr, 1)
	assert.True(t, strings.HasPrefix(stderr[0], "fatal: "), "stderr line was %q", stderr[0])
}

func TestCommandStream_WaitReportsExitError(t *testing.T) {
	// given
	f := newFixture(t)
	stream, err := f.repo.Command("rev-parse", "--verify", "refs/heads/no-such-branch").Stream(context.Background())
	require.NoError(t, err)

	// when
	stderrDrained := make(chan struct{})
	go func() {
		defer close(stderrDrained)
		for range stream.Errors() {
		}
	}()
	for range stream.Lines() {
	}
	err = stream.Wait()
	<-stderrDrained

	// then
	require.Error(t, err)
	var exitErr *git.ExitError
	require.ErrorAs(t, err, &exitErr)
	assert.Equal(t, 128, exitErr.Code)
}

func TestStreamCancel_ReapsProcessGroup(t *testing.T) {
	// given
	f := newFixture(t)
	pidFile := filepath.Join(t.TempDir(), "hook.pid")
	f.blockStatusOnHook(pidFile)
	ctx, cancel := context.WithCancel(context.Background())
	stream, err := f.repo.Command("status", "--porcelain=v2").Stream(ctx)
	require.NoError(t, err)
	hookPID := waitForChild(f, pidFile)

	// when
	cancel()

	// then
	requireProcessDone(t, stream.Process)
	requireNoProcess(t, hookPID)
	require.ErrorIs(t, stream.Wait(), context.Canceled)
}

func TestStreamClose_ReapsProcessGroup(t *testing.T) {
	// given
	f := newFixture(t)
	pidFile := filepath.Join(t.TempDir(), "hook.pid")
	f.blockStatusOnHook(pidFile)
	stream, err := f.repo.Command("status", "--porcelain=v2").Stream(context.Background())
	require.NoError(t, err)
	hookPID := waitForChild(f, pidFile)

	// when
	closeErr := make(chan error, 1)
	go func() { closeErr <- stream.Close() }()

	// then
	requireProcessDone(t, stream.Process)
	requireNoProcess(t, hookPID)
	require.ErrorIs(t, <-closeErr, context.Canceled)
}

func TestStreamClose_IsIdempotent(t *testing.T) {
	// given
	f := newFixture(t)
	stream, err := f.repo.Command("log", "--format=%s", "-n", "1").Stream(context.Background())
	require.NoError(t, err)
	stderrDrained := make(chan struct{})
	go func() {
		defer close(stderrDrained)
		for range stream.Errors() {
		}
	}()
	for range stream.Lines() {
	}
	<-stderrDrained

	// when
	firstErr := stream.Close()
	secondErr := stream.Close()

	// then
	require.NoError(t, firstErr)
	require.NoError(t, secondErr)
}

func TestExitError_MessageNamesExitStatusAndStderr(t *testing.T) {
	// given
	err := &git.ExitError{Code: 128, Stderr: "fatal: not a git repository"}

	// when
	got := err.Error()

	// then
	assert.Equal(t, "exit status 128: fatal: not a git repository", got)
}

func waitForChild(f *fixture, pidFile string) int {
	f.t.Helper()

	require.Eventually(f.t, func() bool {
		_, err := os.Stat(pidFile)

		return err == nil
	}, 5*time.Second, 5*time.Millisecond, "git never started the fsmonitor hook")

	return f.hookPID(pidFile)
}

func requireProcessDone(t *testing.T, proc *os.Process) {
	t.Helper()

	require.Eventually(t, func() bool {
		return errors.Is(proc.Signal(syscall.Signal(0)), os.ErrProcessDone)
	}, 5*time.Second, 5*time.Millisecond, "process %d survived the process group kill", proc.Pid)
}

func requireNoProcess(t *testing.T, pid int) {
	t.Helper()

	proc, err := os.FindProcess(pid)
	require.NoError(t, err)
	requireProcessDone(t, proc)
}
