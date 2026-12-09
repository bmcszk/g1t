// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package git

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
)

const maxStreamLine = 1 << 20

// scanCarriageLines splits on the line feed only; ScanLines would also eat the carriage return, which is content here.
func scanCarriageLines(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if i := bytes.IndexByte(data, '\n'); i >= 0 {
		return i + 1, data[:i], nil
	}
	if atEOF && len(data) > 0 {
		return len(data), data, nil
	}

	return 0, nil, nil
}

// ExitError is a git invocation that exited with a non-zero status. Stderr is filled when the runner owns standard
// error (Output, Run); a Stream delivers it line by line instead.
type ExitError struct {
	Code   int
	Stderr string
}

func (e *ExitError) Error() string {
	if e.Stderr == "" {
		return fmt.Sprintf("exit status %d", e.Code)
	}

	return fmt.Sprintf("exit status %d: %s", e.Code, e.Stderr)
}

// Output runs the command and returns its standard output.
func (c *Command) Output(ctx context.Context) ([]byte, error) {
	cmd, err := c.prepare(ctx)
	if err != nil {
		return nil, err
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	run, err := startProcess(ctx, cmd)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", c.line(), err)
	}

	if waitErr := run.wait(); waitErr != nil {
		return nil, c.failure(waitErr, stderr.String(), ctx)
	}

	return stdout.Bytes(), nil
}

// Run runs the command and discards its standard output.
func (c *Command) Run(ctx context.Context) error {
	_, err := c.Output(ctx)

	return err
}

// RunAttached runs the command on the caller's own standard streams, which a child that takes over the terminal needs:
// git hands the screen to its sequence editor, and that editor cannot draw into a captured buffer.
func (c *Command) RunAttached(ctx context.Context) error {
	cmd, err := c.prepare(ctx)
	if err != nil {
		return err
	}
	var stderr bytes.Buffer
	cmd.Stdin, cmd.Stdout = os.Stdin, os.Stdout
	cmd.Stderr = io.MultiWriter(os.Stderr, &stderr)

	run, err := startProcess(ctx, cmd)
	if err != nil {
		return fmt.Errorf("%s: %w", c.line(), err)
	}

	return c.failure(run.wait(), stderr.String(), ctx)
}

// Stream is a running command whose output arrives line by line. Both Lines and Errors must be drained while the
// command runs; a caller that stops reading before it exits must Close.
type Stream struct {
	Process *os.Process

	command *Command
	ctx     context.Context
	split   bufio.SplitFunc
	lines   chan string
	errors  chan string
	stop    chan struct{}
	done    chan struct{}
	cancel  context.CancelFunc
	once    sync.Once
	err     error
	reading sync.WaitGroup
}

// Stream runs the command and starts delivering its output.
func (c *Command) Stream(ctx context.Context) (*Stream, error) {
	return c.stream(ctx, bufio.ScanLines)
}

// StreamRaw runs the command and starts delivering its output with the carriage return kept before the line feed, which
// a patch reader needs: git treats a CR as content, so dropping it would corrupt a CRLF patch.
func (c *Command) StreamRaw(ctx context.Context) (*Stream, error) {
	return c.stream(ctx, scanCarriageLines)
}

func (c *Command) stream(ctx context.Context, split bufio.SplitFunc) (*Stream, error) {
	runCtx, cancel := context.WithCancel(ctx)
	cmd, err := c.prepare(runCtx)
	if err != nil {
		cancel()

		return nil, err
	}

	stream := &Stream{
		command: c,
		ctx:     runCtx,
		split:   split,
		lines:   make(chan string),
		errors:  make(chan string),
		stop:    make(chan struct{}),
		done:    make(chan struct{}),
		cancel:  cancel,
	}
	if err := stream.start(cmd); err != nil {
		cancel()

		return nil, fmt.Errorf("%s: %w", c.line(), err)
	}

	return stream, nil
}

// Lines delivers standard output lines; the channel closes when the command exits.
func (s *Stream) Lines() <-chan string {
	return s.lines
}

// Errors delivers standard error lines; the channel closes when the command exits.
func (s *Stream) Errors() <-chan string {
	return s.errors
}

// Wait blocks until the command exited and its remaining output was delivered.
func (s *Stream) Wait() error {
	<-s.done

	return s.err
}

// Close kills the process group and waits for the command to be reaped.
func (s *Stream) Close() error {
	s.once.Do(func() {
		close(s.stop)
		s.cancel()
	})
	<-s.done

	return s.err
}

func (s *Stream) start(cmd *exec.Cmd) error {
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}

	run, err := startProcess(s.ctx, cmd)
	if err != nil {
		return err
	}
	s.Process = cmd.Process

	s.reading.Add(2)
	go s.pump(stdout, s.lines)
	go s.pump(stderr, s.errors)

	go s.supervise(run)

	return nil
}

func (s *Stream) supervise(run *process) {
	s.reading.Wait()
	waitErr := run.wait()
	s.err = s.command.failure(waitErr, "", s.ctx)
	close(s.lines)
	close(s.errors)
	close(s.done)
}

func (s *Stream) pump(reader io.Reader, out chan<- string) {
	defer s.reading.Done()

	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, bufio.MaxScanTokenSize), maxStreamLine)
	scanner.Split(s.split)
	for scanner.Scan() {
		select {
		case out <- scanner.Text():
		case <-s.stop:
			return
		}
	}
}

// process is a started command whose context cancellation kills the whole process group.
type process struct {
	cmd     *exec.Cmd
	settled chan struct{}
	once    sync.Once
}

func startProcess(ctx context.Context, cmd *exec.Cmd) (*process, error) {
	if err := cmd.Start(); err != nil {
		return nil, err
	}

	started := &process{cmd: cmd, settled: make(chan struct{})}
	go started.killOnCancel(ctx)

	return started, nil
}

func (p *process) killOnCancel(ctx context.Context) {
	select {
	case <-ctx.Done():
		_ = terminate(p.cmd)
	case <-p.settled:
	}
}

func (p *process) wait() error {
	waitErr := p.cmd.Wait()
	p.once.Do(func() { close(p.settled) })

	return waitErr
}

func (c *Command) prepare(ctx context.Context) (*exec.Cmd, error) {
	if c.err != nil {
		return nil, c.err
	}
	if c.path == "" {
		return nil, fmt.Errorf("git %s: empty repo path", c.line())
	}
	if len(c.args) == 0 {
		return nil, fmt.Errorf("git: no subcommand")
	}
	binary, err := BinaryPath()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", c.line(), err)
	}

	cmd := exec.CommandContext(ctx, binary, c.args...)
	cmd.Dir = c.path
	cmd.Env = c.Environ()
	if c.stdin != nil {
		cmd.Stdin = bytes.NewReader(c.stdin)
	}
	prepareProcess(cmd)

	return cmd, nil
}

func (c *Command) failure(waitErr error, stderr string, ctx context.Context) error {
	if waitErr == nil {
		return nil
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return fmt.Errorf("%s: %w", c.line(), ctxErr)
	}

	if exitErr, ok := errors.AsType[*exec.ExitError](waitErr); ok {
		return fmt.Errorf("%s: %w", c.line(), &ExitError{Code: exitErr.ExitCode(), Stderr: strings.TrimSpace(stderr)})
	}

	return fmt.Errorf("%s: %w", c.line(), waitErr)
}
