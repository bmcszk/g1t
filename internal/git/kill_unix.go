// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

//go:build unix

package git

import (
	"os/exec"
	"syscall"
)

// prepareProcess puts git in its own process group, so canceling the run reaches the children git spawns.
func prepareProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func terminate(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}

	return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
}
