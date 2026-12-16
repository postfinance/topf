// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package topf

import (
	"strings"
	"testing"

	"github.com/postfinance/topf/internal/tmpl"
	"github.com/postfinance/topf/pkg/config"
	"github.com/siderolabs/talos/pkg/machinery/version"
)

func TestNodeTalosVersion(t *testing.T) {
	tests := []struct {
		name    string
		cluster string
		node    string
		running string
		want    string
	}{
		{name: "bundled default", want: strings.TrimPrefix(version.Tag, "v")},
		{name: "cluster", cluster: "v1.12.0", want: "1.12.0"},
		{name: "node overrides cluster", cluster: "1.12.0", node: "1.13.0", want: "1.13.0"},
		{name: "running overrides node", cluster: "1.12.0", node: "1.13.0", running: "1.11.0", want: "1.11.0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n := &Node{
				t:           &topf{TopfConfig: &config.TopfConfig{TalosVersion: tt.cluster}},
				Node:        &config.Node{TalosVersion: tt.node},
				runtimeData: tmpl.RuntimeData{TalosVersion: tt.running},
			}

			if got := n.TalosVersion(); got != tt.want {
				t.Errorf("TalosVersion() = %q, want %q", got, tt.want)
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
			cfg, err := config.Parse([]byte("clusterEndpoint: https://1.2.3.4:6443\n"+tt.cluster+"\nnodes:\n  - host: node1\n    role: worker\n    "+tt.node+"\n"), "/base")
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
