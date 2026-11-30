// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

//go:build integration

package integration

import (
	"github.com/postfinance/topf/internal/cmd/reset"
	"github.com/siderolabs/talos/pkg/machinery/api/machine"
	"github.com/siderolabs/talos/pkg/machinery/resources/runtime"
)

// ResetSuite resets the upgraded cluster back to maintenance mode, wiping
// only STATE and EPHEMERAL so the installed system stays bootable.
type ResetSuite struct {
	TopfSuite
}

func (s *ResetSuite) TestResetToMaintenance() {
	ctx := s.T().Context()

	err := reset.Execute(ctx, s.Runtime(), reset.Options{
		WipeMode:           machine.ResetRequest_ALL,
		SystemLabelsToWipe: []string{"STATE", "EPHEMERAL"},
		// all control planes are reset at once, so leaving etcd one by one
		// would lose quorum
		Graceful:           false,
		Reboot:             true,
		WaitForMaintenance: true,
	})
	s.Require().NoError(err, "reset failed")

	// The boot partition was kept, so the nodes must boot the installed
	// (upgraded) Talos version from disk, not the older ISO version.
	for _, node := range s.Nodes(ctx) {
		s.NoError(node.Error, "node %s has an error", node.Node.Host)
		s.Equal(runtime.MachineStageMaintenance, node.MachineStatus.Stage, "node %s not in maintenance mode", node.Node.Host)
		s.Equal(*expectedVersion, node.RunningVersion(), "node %s did not boot the upgraded version from disk", node.Node.Host)
	}
}
