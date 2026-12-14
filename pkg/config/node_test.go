// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package config

import (
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

func TestNodeEmptyClass(t *testing.T) {
	var n Node

	err := yaml.Unmarshal([]byte(`
host: n1
role: worker
classes: [gpu, ""]
`), &n)
	if err == nil || !strings.Contains(err.Error(), "empty class") {
		t.Fatalf("expected empty class error, got %v", err)
	}
}

func TestNodeAddressAndEndpoint(t *testing.T) {
	tests := map[string]struct {
		yaml         string
		wantAddress  string
		wantEndpoint string
	}{
		"host":           {"host: n1.example.com", "n1.example.com", "n1.example.com"},
		"ip":             {"host: n1\nip: 10.0.0.1", "10.0.0.1", "10.0.0.1"},
		"endpoint":       {"host: n1\nip: 10.0.0.1\nendpoint: 127.0.0.1:50001", "10.0.0.1", "127.0.0.1:50001"},
		"ipv6 endpoint":  {"host: n1\nendpoint: fd00::1", "n1", "fd00::1"},
		"ipv6 with port": {"host: n1\nendpoint: '[fd00::1]:50001'", "n1", "[fd00::1]:50001"},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var n Node
			if err := yaml.Unmarshal([]byte(tc.yaml+"\nrole: worker\n"), &n); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}

			if got := n.Address(); got != tc.wantAddress {
				t.Errorf("Address() = %q, want %q", got, tc.wantAddress)
			}

			if got := n.Endpoint(); got != tc.wantEndpoint {
				t.Errorf("Endpoint() = %q, want %q", got, tc.wantEndpoint)
			}
		})
	}
}

func TestNodeInvalidEndpoint(t *testing.T) {
	for _, endpoint := range []string{"https://n1:50000", "[fd00::1]", "n1:", "n1:port", "n1:70000", "n 1"} {
		t.Run(endpoint, func(t *testing.T) {
			var n Node
			if err := yaml.Unmarshal([]byte("host: n1\nrole: worker\nendpoint: '"+endpoint+"'\n"), &n); err == nil {
				t.Errorf("expected error for endpoint %q", endpoint)
			}
		})
	}
}
