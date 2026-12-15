// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package providers

// HealthcheckProvider is an interface for checking health after a node was changed
type HealthcheckProvider interface {
	// Check returns nil if it is safe to continue after the given node was changed
	Check(clusterName, nodeName string) error
}
