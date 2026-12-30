// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package providers

// StabilizationProvider is an interface for waiting until a node is stable after it was changed
type StabilizationProvider interface {
	// Stabilize blocks until the given node is stable, or returns an error
	Stabilize(clusterName, nodeName string) error
}
