// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package topf

import (
	"fmt"

	"github.com/postfinance/topf/internal/progress"
	"github.com/postfinance/topf/pkg/providers"
)

// StabilizationCheck runs the configured stabilization provider for the node. It does
// nothing if no provider is configured.
func (n *Node) StabilizationCheck(p progress.Progress) error {
	cfg := n.t.Config()
	if cfg.StabilizationProvider == "" {
		return nil
	}

	p.Running("waiting for stabilization provider")

	if err := providers.NewBinaryStabilizationProvider(cfg.StabilizationProvider).Stabilize(cfg.ClusterName, n.Node.Host); err != nil {
		p.Fail("stabilization check failed")

		return fmt.Errorf("stabilization check after changing node %s: %w", n.Node.Host, err)
	}

	p.Done("stabilization check passed")

	return nil
}
