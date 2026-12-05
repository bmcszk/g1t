// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of K9s

package config_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bmcszk/g1t/internal/config"
)

func TestNewConfigReadsThePortForwardAddressFromTheG1tEnv(t *testing.T) {
	// given
	t.Setenv("G1T_DEFAULT_PF_ADDRESS", "0.0.0.0")

	// when
	cfg := config.NewConfig()

	// then
	assert.Equal(t, "0.0.0.0", cfg.K9s.PortForwardAddress)
}

func TestNewConfigIgnoresTheK9sPortForwardAddressEnv(t *testing.T) {
	// given
	t.Setenv("K9S_DEFAULT_PF_ADDRESS", "0.0.0.0")

	// when
	cfg := config.NewConfig()

	// then
	assert.Equal(t, "localhost", cfg.K9s.PortForwardAddress)
}
