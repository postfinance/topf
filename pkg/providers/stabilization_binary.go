// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package providers

import (
	"fmt"
	"os"
	"os/exec"
)

// NewBinaryStabilizationProvider returns a StabilizationProvider that delegates the stabilization check to a binary
func NewBinaryStabilizationProvider(binaryPath string) StabilizationProvider {
	return &binaryStabilization{
		binaryPath: binaryPath,
	}
}

type binaryStabilization struct {
	binaryPath string
}

// Stabilize blocks until the binary exits: retries and timeouts are up to the binary.
func (h *binaryStabilization) Stabilize(clusterName, nodeName string) error {
	//nolint:gosec // launching arbitrary binary is part of the design
	cmd := exec.Command(h.binaryPath, "stabilization", clusterName, nodeName)
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to execute stabilization provider command: %w", err)
	}

	return nil
}
