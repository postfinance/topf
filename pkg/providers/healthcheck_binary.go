// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package providers

import (
	"fmt"
	"os"
	"os/exec"
)

// NewBinaryHealthcheckProvider returns a HealthcheckProvider that delegates the health check to a binary
func NewBinaryHealthcheckProvider(binaryPath string) HealthcheckProvider {
	return &binaryHealthcheck{
		binaryPath: binaryPath,
	}
}

type binaryHealthcheck struct {
	binaryPath string
}

// Check blocks until the binary exits: retries and timeouts are up to the binary.
func (h *binaryHealthcheck) Check(clusterName, nodeName string) error {
	//nolint:gosec // launching arbitrary binary is part of the design
	cmd := exec.Command(h.binaryPath, "healthcheck", clusterName, nodeName)
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to execute healthcheck provider command: %w", err)
	}

	return nil
}
