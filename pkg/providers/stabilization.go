// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package providers

// StabilizationProvider is an interface for checking that a node is stable after it was changed
//
//nolint:iface // independent changes from HealthCheckProvider possible.
type StabilizationProvider interface {
	// Check returns nil if it is safe to uncordon the node
	Check(clusterName, nodeName string) error
}
