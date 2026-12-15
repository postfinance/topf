// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package topf

import (
	"fmt"

	"github.com/postfinance/topf/internal/progress"
	"github.com/postfinance/topf/pkg/providers"
)

// Healthcheck runs the configured healthcheck provider for the node. It does
// nothing if no provider is configured.
func (n *Node) Healthcheck(p progress.Progress) error {
	cfg := n.t.Config()
	if cfg.HealthcheckProvider == "" {
		return nil
	}

	p.Running("waiting for healthcheck provider")

	if err := providers.NewBinaryHealthcheckProvider(cfg.HealthcheckProvider).Check(cfg.ClusterName, n.Node.Host); err != nil {
		p.Fail("healthcheck failed")

		return fmt.Errorf("healthcheck after changing node %s: %w", n.Node.Host, err)
	}

	p.Done("healthcheck passed")

	return nil
}
