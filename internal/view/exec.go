// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package view

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"syscall"

	"github.com/google/shlex"

	"github.com/bmcszk/g1t/internal/render"
	"github.com/bmcszk/g1t/internal/slogs"
)

const (
	shellCheck    = `command -v bash >/dev/null && exec bash || exec sh`
	winShellCheck = `where powershell >nul 2>&1 && powershell || cmd`
	bannerFmt     = "<<g1t-Shell>> Pod: %s | Container: %s \n"
	outputPrefix  = "[output]"
)

var editorEnvVars = []string{"G1T_EDITOR", "EDITOR"}

type shellOpts struct {
	clear, background bool
	pipes             []string
	binary            string
	banner            string
	args              []string
}

func (s shellOpts) String() string {
	return fmt.Sprintf("%s %s", s.binary, strings.Join(s.args, " "))
}

func run(a *App, opts *shellOpts) (ok bool, errC chan error, outC chan string) {
	errChan := make(chan error, 1)
	statusChan := make(chan string, 1)

	if opts.background {
		if err := execute(opts, statusChan); err != nil {
			errChan <- err
			a.Flash().Errf("Exec failed %q: %s", opts, err)
		}
		close(errChan)
		return true, errChan, statusChan
	}

	a.Halt()
	defer a.Resume()

	return a.Suspend(func() {
		if err := execute(opts, statusChan); err != nil {
			errChan <- err
			a.Flash().Errf("Exec failed %q: %s", opts, err)
		}
		close(errChan)
	}), errChan, statusChan
}

func edit(a *App, opts *shellOpts) bool {
	var (
		bin string
		err error
	)
	for _, e := range editorEnvVars {
		env := os.Getenv(e)
		if env == "" {
			continue
		}

		// There may be situations where the user sets the editor as the binary
		// followed by some arguments (e.g. "code -w" to make it work with vscode)
		//
		// In such cases, the actual binary is only the first token
		envTokens, shlexErr := shlex.Split(env)
		if shlexErr != nil || len(envTokens) == 0 {
			continue
		}

		if bin, err = exec.LookPath(envTokens[0]); err == nil {
			// Make sure the path is at the end (this allows running editors
			// with custom options)
			if len(envTokens) > 1 {
				originalArgs := opts.args
				opts.args = envTokens[1:]
				opts.args = append(opts.args, originalArgs...)
			}

			break
		}
	}
	if bin == "" {
		a.Flash().Errf("You must set at least one of those env vars: %s", strings.Join(editorEnvVars, "|"))
		return false
	}
	opts.binary, opts.background = bin, false

	suspended, errChan, _ := run(a, opts)
	if !suspended {
		a.Flash().Errf("edit command failed")
	}
	status := true
	for e := range errChan {
		a.Flash().Err(e)
		status = false
	}

	return status
}

func shellQuote(s string) string {
	if !strings.ContainsAny(s, " \t\n\"'\\") {
		return s
	}
	return `"` + strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), `"`, `\"`) + `"`
}

func execute(opts *shellOpts, statusChan chan<- string) error {
	if opts.clear {
		clearScreen()
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer finishExec(opts, cancel)

	var interrupted bool
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go watchInterrupt(ctx, cancel, sigChan, &interrupted)

	cmds := commandChain(ctx, opts)
	var o, e bytes.Buffer
	err := pipe(ctx, opts, statusChan, &o, &e, cmds...)
	if err != nil && !interrupted {
		slog.Error("Pipe Exec failed",
			slogs.Error, err,
			slogs.Command, cmds,
		)

		return errors.Join(err, fmt.Errorf("%s", e.String()))
	}

	return nil
}

// finishExec releases the command's context and clears the screen, unless the command runs in the background.
func finishExec(opts *shellOpts, cancel context.CancelFunc) {
	if opts.background {
		return
	}
	cancel()
	clearScreen()
}

// watchInterrupt cancels the command's context on the first signal and flags the run as interrupted.
func watchInterrupt(ctx context.Context, cancel context.CancelFunc, sigChan <-chan os.Signal, interrupted *bool) {
	defer slog.Debug("Got signal canceled")

	select {
	case sig := <-sigChan:
		slog.Debug("Command canceled with signal", slogs.Sig, sig)
		cancel()
	case <-ctx.Done():
		slog.Debug("Signal context canceled!")
	}
	*interrupted = true
}

// commandChain builds the command and the pipes it feeds.
func commandChain(ctx context.Context, opts *shellOpts) []*exec.Cmd {
	cmds := make([]*exec.Cmd, 0, 1)
	cmd := exec.CommandContext(ctx, opts.binary, opts.args...)
	slog.Debug("Exec command", slogs.Command, opts)
	applyEditorEnv(cmd)
	cmds = append(cmds, cmd)
	for _, p := range opts.pipes {
		if pipeCmd, ok := pipeCommand(ctx, p); ok {
			cmds = append(cmds, pipeCmd)
		}
	}

	return cmds
}

// applyEditorEnv points the command's G1T_EDITOR at the resolved binary, keeping the editor's own arguments.
func applyEditorEnv(cmd *exec.Cmd) {
	env := os.Getenv("G1T_EDITOR")
	if env == "" {
		return
	}
	// There may be situations where the user sets the editor as the binary
	// followed by some arguments (e.g. "code -w" to make it work with vscode)
	//
	// In such cases, the actual binary is only the first token
	binTokens, err := shlex.Split(env)
	if err != nil || len(binTokens) == 0 {
		return
	}
	bin, err := exec.LookPath(binTokens[0])
	if err != nil {
		return
	}
	binTokens[0] = bin
	for i := range binTokens {
		binTokens[i] = shellQuote(binTokens[i])
	}
	cmd.Env = append(os.Environ(), fmt.Sprintf("G1T_EDITOR=%s", strings.Join(binTokens, " ")))
}

// pipeCommand parses one pipe stage into a command; a stage without a binary and an argument is skipped.
func pipeCommand(ctx context.Context, stage string) (*exec.Cmd, bool) {
	tokens, err := shlex.Split(stage)
	if err != nil || len(tokens) < 2 {
		return nil, false
	}
	cmd := exec.CommandContext(ctx, tokens[0], tokens[1:]...)
	slog.Debug("Exec command", slogs.Command, cmd)

	return cmd, true
}

func clearScreen() {
	fmt.Print("\033[H\033[2J")
}

func pipe(_ context.Context, opts *shellOpts, statusChan chan<- string, w, e *bytes.Buffer, cmds ...*exec.Cmd) error {
	if len(cmds) == 0 {
		return nil
	}
	if len(cmds) == 1 {
		return pipeOne(opts, statusChan, w, e, cmds[0])
	}

	return pipeChain(cmds)
}

// pipeOne runs the single command: in the background while the view lives, or over the suspended screen.
func pipeOne(opts *shellOpts, statusChan chan<- string, w, e *bytes.Buffer, cmd *exec.Cmd) error {
	if opts.background {
		go runInBackground(cmd, statusChan, w, e)

		return nil
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	_, _ = cmd.Stdout.Write([]byte(opts.banner))

	slog.Debug("Exec started")
	err := cmd.Run()
	var ex *exec.ExitError
	// Check if exec failed from a signal
	if errors.As(err, &ex) && !ex.Exited() {
		return nil
	}
	slog.Debug("Command exec done", slogs.Error, err)
	if err == nil {
		statusChan <- fmt.Sprintf("Command completed successfully: %q", cmd.String())
	}
	close(statusChan)

	if err != nil {
		err = fmt.Errorf("command failed. Check g1t logs: %w", err)
	}

	return err
}

// runInBackground runs the command while the view keeps the terminal, reporting its output lines as status.
func runInBackground(cmd *exec.Cmd, statusChan chan<- string, w, e *bytes.Buffer) {
	defer close(statusChan)

	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, w, e
	if err := cmd.Run(); err != nil {
		slog.Error("Command exec failed", slogs.Error, err)

		return
	}
	for l := range strings.SplitSeq(w.String(), "\n") {
		if l != "" {
			statusChan <- fmt.Sprintf("%s %s", outputPrefix, l)
		}
	}
	statusChan <- fmt.Sprintf("Command completed successfully: %q", render.Truncate(cmd.String(), 20))
	slog.Info("Command ran successfully", slogs.Command, cmd.String())
}

// pipeChain wires each command's output into the next command's input and runs them in order.
func pipeChain(cmds []*exec.Cmd) error {
	last := len(cmds) - 1
	for i := range cmds {
		cmds[i].Stderr = os.Stderr
		if i+1 < len(cmds) {
			r, w := io.Pipe()
			cmds[i].Stdout, cmds[i+1].Stdin = w, r
		}
	}
	cmds[last].Stdout = os.Stdout

	for _, cmd := range cmds {
		slog.Debug("Starting command", slogs.Command, cmd)
		if err := cmd.Start(); err != nil {
			return err
		}
	}

	return cmds[last].Wait()
}
