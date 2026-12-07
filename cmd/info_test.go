// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bmcszk/g1t/internal/config"
)

func Test_getScreenDumpDirForInfo(t *testing.T) {
	tests := map[string]struct {
		configFile            string
		expectedScreenDumpDir string
	}{
		"withG1tConfigFile": {
			configFile:            "testdata/g1t.yaml",
			expectedScreenDumpDir: "/tmp",
		},
		"withEmptyG1tConfigFile": {
			configFile:            "",
			expectedScreenDumpDir: config.AppDumpsDir,
		},
		"withInvalidG1tConfigFilePath": {
			configFile:            "invalid",
			expectedScreenDumpDir: config.AppDumpsDir,
		},
		"withScreenDumpDirEmptyInG1tConfigFile": {
			configFile:            "testdata/g1t1.yaml",
			expectedScreenDumpDir: config.AppDumpsDir,
		},
	}
	for k := range tests {
		u := tests[k]
		t.Run(k, func(t *testing.T) {
			initConfigFile := config.AppConfigFile
			config.AppConfigFile = u.configFile

			assert.Equal(t, u.expectedScreenDumpDir, getScreenDumpDirForInfo())

			config.AppConfigFile = initConfigFile
		})
	}
}
