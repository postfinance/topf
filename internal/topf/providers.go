// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package topf

import (
	"fmt"
	"os/exec"

	"github.com/postfinance/topf/pkg/config"
)

// ValidateProviders returns an error if the stabilization or healthcheck provider
// is configured but can't be run.
func ValidateProviders(cfg *config.TopfConfig, skipStabilization, skipHealthcheck bool) error {
	if cfg.StabilizationProvider != "" && !skipStabilization {
		if _, err := exec.LookPath(cfg.StabilizationProvider); err != nil {
			return fmt.Errorf("stabilization provider: %w", err)
		}
	}

	if cfg.HealthcheckProvider != "" && !skipHealthcheck {
		if _, err := exec.LookPath(cfg.HealthcheckProvider); err != nil {
			return fmt.Errorf("healthcheck provider: %w", err)
		}
	}

	return nil
}
