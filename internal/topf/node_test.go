// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package topf

import (
	"errors"
	"strings"
	"testing"

	"github.com/postfinance/topf/internal/tmpl"
	"github.com/postfinance/topf/pkg/config"
	"github.com/siderolabs/talos/pkg/machinery/resources/runtime"
	"github.com/siderolabs/talos/pkg/machinery/version"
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
