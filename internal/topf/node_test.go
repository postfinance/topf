// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package topf

import (
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/postfinance/topf/internal/tmpl"
	"github.com/postfinance/topf/pkg/config"
	"github.com/siderolabs/talos/pkg/machinery/resources/runtime"
	"github.com/siderolabs/talos/pkg/machinery/version"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v4"
)

func TestNodeResolvedConfigVersion(t *testing.T) {
	tests := []struct {
		name          string
		cluster       string
		node          string
		running       string
		clusterConfig string
		nodeConfig    string
		want          string
	}{
		{name: "bundled default", want: strings.TrimPrefix(version.Tag, "v")},
		{name: "cluster", cluster: "v1.12.0", want: "1.12.0"},
		{name: "node overrides cluster", cluster: "1.12.0", node: "1.13.0", want: "1.13.0"},
		{name: "running overrides node", cluster: "1.12.0", node: "1.13.0", running: "1.11.0", want: "1.11.0"},
		{name: "cluster config version overrides all versions", cluster: "1.15.0", node: "1.15.1", running: "1.15.1", clusterConfig: "v1.14", want: "1.14"},
		{name: "node config version overrides cluster config version", running: "1.15.0", clusterConfig: "1.15", nodeConfig: "1.14", want: "1.14"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n := &Node{
				t:           &topf{TopfConfig: &config.TopfConfig{TalosVersion: tt.cluster, ConfigVersion: tt.clusterConfig}},
				Node:        &config.Node{TalosVersion: tt.node, ConfigVersion: tt.nodeConfig},
				runtimeData: tmpl.RuntimeData{TalosVersion: tt.running},
			}

			if got := n.resolvedConfigVersion(); got != tt.want {
				t.Errorf("resolvedConfigVersion() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNodeInstallerImageSecureBoot(t *testing.T) {
	tests := []struct {
		name    string
		cluster string
		node    string
		want    bool
	}{
		{name: "default"},
		{name: "cluster", cluster: "secureboot: true", want: true},
		{name: "node enables", node: "secureboot: true", want: true},
		{name: "node disables", cluster: "secureboot: true", node: "secureboot: false"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := config.Parse([]byte("clusterEndpoint: https://1.2.3.4:6443\nkubernetesVersion: 1.36.0\n"+tt.cluster+"\nnodes:\n  - host: node1\n    role: worker\n    "+tt.node+"\n"), "/base")
			if err != nil {
				t.Fatal(err)
			}

			n := &Node{t: &topf{TopfConfig: cfg}, Node: &cfg.Nodes[0]}

			if got := strings.Contains(n.InstallerImage(), "/metal-installer-secureboot/"); got != tt.want {
				t.Errorf("InstallerImage() = %s, want secure boot %v", n.InstallerImage(), tt.want)
			}
		})
	}
}

func TestNodeMarshalYAML(t *testing.T) {
	n := &Node{
		Node:          &config.Node{Host: "worker-1", Role: config.RoleWorker, TalosVersion: "1.14.7"},
		MachineStatus: runtime.MachineStatusSpec{Stage: runtime.MachineStageRunning},
		runtimeData:   tmpl.RuntimeData{TalosVersion: "1.13.13", SchematicID: "abc"},
		Error:         errors.New("boom"),
	}

	got, err := yaml.Marshal(n)
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{
		"talosVersion: 1.14.7",
		"machineStatus:\n",
		"stage: running",
		"runningSchematicId: abc",
		"runningTalosVersion: 1.13.13",
		"error: boom",
	} {
		if !strings.Contains(string(got), want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}

func TestHealthyNodes(t *testing.T) {
	node := func(host string, stage runtime.MachineStage, ready bool, err error) *Node {
		return &Node{
			Node:          &config.Node{Host: host},
			MachineStatus: runtime.MachineStatusSpec{Stage: stage, Status: runtime.MachineStatusStatus{Ready: ready}},
			Error:         err,
		}
	}

	nodes := []*Node{
		node("healthy", runtime.MachineStageRunning, true, nil),
		node("not-ready", runtime.MachineStageRunning, false, nil),
		node("maintenance", runtime.MachineStageMaintenance, true, nil),
		node("unreachable", runtime.MachineStageRunning, true, errors.New("timeout")),
	}

	hosts := func(nodes []*Node) (hosts []string) {
		for _, n := range nodes {
			hosts = append(hosts, n.Node.Host)
		}

		return hosts
	}

	logger := slog.New(slog.DiscardHandler)

	require.Equal(t, []string{"healthy"}, hosts(HealthyNodes(logger, nodes, false, runtime.MachineStageRunning)))
	require.Equal(t, []string{"healthy", "not-ready"}, hosts(HealthyNodes(logger, nodes, true, runtime.MachineStageRunning)))
	require.Equal(t, []string{"healthy", "maintenance"}, hosts(HealthyNodes(logger, nodes, false, runtime.MachineStageRunning, runtime.MachineStageMaintenance)))
}
