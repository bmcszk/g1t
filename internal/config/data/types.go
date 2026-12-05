// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package data

import (
	"os"

	"github.com/bmcszk/g1t/internal/config/json"
)

// JSONValidator validate yaml configurations.
var JSONValidator = json.NewValidator()

const (
	// DefaultDirMod default unix perms for the g1t directory.
	DefaultDirMod os.FileMode = 0o744

	// DefaultFileMod default unix perms for g1t files.
	DefaultFileMod os.FileMode = 0o600

	// MainConfigFile track main configuration file.
	MainConfigFile = "config.yaml"

	// RepoConfigFile tracks the per-repository config a worktree may carry at its root.
	RepoConfigFile = "g1t.yml"
)
