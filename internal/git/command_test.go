// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package git_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bmcszk/g1t/internal/git"
)

func TestRepoCommand_AssemblesArgsInOrder(t *testing.T) {
	// given
	repo := git.Repo{Path: "/does/not/matter"}

	// when
	cmd := repo.Command("log", "--format=%H", "-n", "10")

	// then
	assert.Equal(t, []string{"log", "--format=%H", "-n", "10"}, cmd.Args())
}

func TestCommandAppend_AppendsAfterExistingArgs(t *testing.T) {
	// given
	cmd := git.Repo{}.Command("rev-list")

	// when
	cmd.Append("--all").Append("--count")

	// then
	assert.Equal(t, []string{"rev-list", "--all", "--count"}, cmd.Args())
}

func TestCommandPorcelainV2_SelectsNulSeparatedStatusRecords(t *testing.T) {
	// given
	cmd := git.Repo{}.Command("status")

	// when
	cmd.PorcelainV2()

	// then
	assert.Equal(t, []string{"status", "--porcelain=v2", "--branch", "-z"}, cmd.Args())
}

func TestCommandNul_AppendsRecordSeparator(t *testing.T) {
	// given
	cmd := git.Repo{}.Command("log")

	// when
	cmd.Nul()

	// then
	assert.Equal(t, []string{"log", "-z"}, cmd.Args())
}

func TestCommandEnviron_CarriesLoadBearingGitEnv(t *testing.T) {
	// given
	cmd := git.Repo{}.Command("status")

	// when
	env := cmd.Environ()

	// then
	assert.Equal(t, "cat", envValue(env, "GIT_PAGER"))
	assert.Equal(t, "0", envValue(env, "GIT_TERMINAL_PROMPT"))
	assert.Equal(t, "0", envValue(env, "GIT_OPTIONAL_LOCKS"))
}

func TestCommandEnv_OverridesLoadBearingDefaultWithoutDuplicates(t *testing.T) {
	// given
	cmd := git.Repo{}.Command("status").Env("GIT_OPTIONAL_LOCKS=1")

	// when
	env := cmd.Environ()

	// then
	assert.Equal(t, "1", envValue(env, "GIT_OPTIONAL_LOCKS"))
	assert.Equal(t, 1, envCount(env, "GIT_OPTIONAL_LOCKS"))
}

func TestCommandEnviron_InheritsProcessEnv(t *testing.T) {
	// given
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	cmd := git.Repo{}.Command("status")

	// when
	env := cmd.Environ()

	// then
	assert.Equal(t, "/dev/null", envValue(env, "GIT_CONFIG_GLOBAL"))
}

func TestCommandEnv_KeepsPerCallPair(t *testing.T) {
	// given
	cmd := git.Repo{}.Command("log").Env("GIT_INDEX_FILE=/tmp/index")

	// when
	env := cmd.Environ()

	// then
	assert.Equal(t, "/tmp/index", envValue(env, "GIT_INDEX_FILE"))
}

func TestCommandOutput_RejectsEmptyRepoPath(t *testing.T) {
	// given
	cmd := git.Repo{}.Command("status")

	// when
	_, err := cmd.Output(context.Background())

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "repo path")
}

func TestCommandOutput_RejectsMissingSubcommand(t *testing.T) {
	// given
	cmd := git.Repo{Path: t.TempDir()}.Command()

	// when
	_, err := cmd.Output(context.Background())

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no subcommand")
}

func TestCommandOutput_RejectsEmptyArgBeforeStarting(t *testing.T) {
	// given
	cmd := git.Repo{Path: "/does/not/exist"}.Command("log", "", "--oneline")

	// when
	_, err := cmd.Output(context.Background())

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "empty argument")
}

func TestCommandOutput_RejectsNulInArg(t *testing.T) {
	// given
	cmd := git.Repo{Path: "/does/not/exist"}.Command("log", "a\x00b")

	// when
	_, err := cmd.Output(context.Background())

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "NUL byte")
}

func TestCommandOutput_RejectsMalformedEnvPair(t *testing.T) {
	// given
	cmd := git.Repo{Path: "/does/not/exist"}.Command("log").Env("GIT_INDEX_FILE")

	// when
	_, err := cmd.Output(context.Background())

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "KEY=VALUE")
}

func TestCommandOutput_RejectsNulInEnvValue(t *testing.T) {
	// given
	cmd := git.Repo{Path: "/does/not/exist"}.Command("log").Env("GIT_DIR=a\x00b")

	// when
	_, err := cmd.Output(context.Background())

	// then
	require.Error(t, err)
	assert.Contains(t, err.Error(), "NUL byte")
}

func TestCommandArgs_IsACopy(t *testing.T) {
	// given
	cmd := git.Repo{}.Command("log")

	// when
	args := cmd.Args()
	require.NotEmpty(t, args)
	args[0] = "tampered"

	// then
	assert.Equal(t, []string{"log"}, cmd.Args())
}

func envValue(env []string, key string) string {
	value := ""
	for _, entry := range env {
		if strings.HasPrefix(entry, key+"=") {
			value = strings.TrimPrefix(entry, key+"=")
		}
	}

	return value
}

func envCount(env []string, key string) int {
	count := 0
	for _, entry := range env {
		if strings.HasPrefix(entry, key+"=") {
			count++
		}
	}

	return count
}
