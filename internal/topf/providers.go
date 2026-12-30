// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package topf

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/postfinance/topf/internal/progress"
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

// RunHealthcheckProvider runs the healthcheck provider for the node. It does
// nothing if no provider is configured.
func (n *Node) RunHealthcheckProvider(p progress.Progress) error {
	return n.runProvider("healthcheck", n.t.Config().HealthcheckProvider, p)
}

// runProvider runs the healthcheck or stabilization provider at path and waits
// until it exits. It does nothing if path is empty.
func (n *Node) runProvider(name, path string, p progress.Progress) error {
	if path == "" {
		return nil
	}

	p.Info("waiting for " + name + " provider")

	//nolint:gosec // launching arbitrary binary is part of the design
	cmd := exec.Command(path, name, n.t.Config().ClusterName, n.Node.Host)
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		p.Fail(name + " provider failed")

		return fmt.Errorf("%s provider failed for node %s: %w", name, n.Node.Host, err)
	}

	p.Done(name + " provider succeeded")

	return nil
}
