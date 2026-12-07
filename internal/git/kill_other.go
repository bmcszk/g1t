// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

//go:build !unix

package git

import "os/exec"

func prepareProcess(*exec.Cmd) {}

func terminate(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}

	return cmd.Process.Kill()
}
