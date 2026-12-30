// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package topf

import (
	"testing"

	"github.com/postfinance/topf/pkg/config"
	"github.com/stretchr/testify/require"
)

func TestValidateProviders(t *testing.T) {
	const missing = "/missing/provider"

	require.NoError(t, ValidateProviders(&config.TopfConfig{}, false, false), "no providers configured")

	stabilization := &config.TopfConfig{StabilizationProvider: missing}
	require.ErrorContains(t, ValidateProviders(stabilization, false, true), "stabilization provider")
	require.NoError(t, ValidateProviders(stabilization, true, false), "skipped")

	healthcheck := &config.TopfConfig{HealthcheckProvider: missing}
	require.ErrorContains(t, ValidateProviders(healthcheck, true, false), "healthcheck provider")
	require.NoError(t, ValidateProviders(healthcheck, false, true), "skipped")
}
