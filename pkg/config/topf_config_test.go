// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package config

import (
	"slices"
	"strings"
	"testing"
)

const testConfig = "clusterName: test\nclusterEndpoint: https://1.2.3.4:6443\nkubernetesVersion: 1.37.1\n"

func hosts(nodes []Node) []string {
	out := make([]string, 0, len(nodes))
	for _, n := range nodes {
		out = append(out, n.Host)
	}

	return out
}

func TestParse(t *testing.T) {
	t.Run("paths", func(t *testing.T) {
		tests := []struct {
			name            string
			yaml            string
			wantPatchesDir  string
			wantSecretsPath string
		}{
			{"defaults", "", "/base", "/base/secrets.yaml"},
			{"relative", "patchesDir: _cfg\nsecretsPath: mine.yaml\n", "/base/_cfg", "/base/mine.yaml"},
			{"absolute", "patchesDir: /abs/patches\nsecretsPath: /etc/mine.yaml\n", "/abs/patches", "/etc/mine.yaml"},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				cfg, err := Parse([]byte(testConfig+tt.yaml), "/base")
				if err != nil {
					t.Fatal(err)
				}

				if cfg.PatchesDir != tt.wantPatchesDir {
					t.Errorf("PatchesDir = %s, want %s", cfg.PatchesDir, tt.wantPatchesDir)
				}

				if cfg.SecretsPath != tt.wantSecretsPath {
					t.Errorf("SecretsPath = %s, want %s", cfg.SecretsPath, tt.wantSecretsPath)
				}
			})
		}
	})

	t.Run("provider paths", func(t *testing.T) {
		for path, want := range map[string]string{
			"":              "",
			"provider":      "provider",
			"./provider":    "/base/provider",
			"bin/provider":  "/base/bin/provider",
			"../provider":   "/provider",
			"/abs/provider": "/abs/provider",
		} {
			yaml := "secretsProvider: " + path + "\nnodesProvider: " + path + "\nhealthcheckProvider: " + path + "\nstabilizationProvider: " + path + "\n"

			cfg, err := Parse([]byte(testConfig+yaml), "/base")
			if err != nil {
				t.Fatal(err)
			}

			for _, got := range []string{cfg.SecretsProvider, cfg.NodesProvider, cfg.HealthcheckProvider, cfg.StabilizationProvider} {
				if got != want {
					t.Errorf("provider %q = %q, want %q", path, got, want)
				}
			}
		}
	})

	t.Run("missing kubernetesVersion is an error", func(t *testing.T) {
		_, err := Parse([]byte("clusterName: test\nclusterEndpoint: https://1.2.3.4:6443\n"), "/base")
		if err == nil || !strings.Contains(err.Error(), "kubernetesVersion") {
			t.Fatalf("expected missing kubernetesVersion error, got %v", err)
		}
	})

	t.Run("relative base dir is an error", func(t *testing.T) {
		if _, err := Parse([]byte(testConfig), "base"); err == nil {
			t.Fatal("expected error for relative base dir")
		}
	})

	t.Run("invalid talosEndpoints is an error", func(t *testing.T) {
		if _, err := Parse([]byte(testConfig+"talosEndpoints: [talos.example.com, 'https://talos.example.com']\n"), "/base"); err == nil {
			t.Fatal("expected error for invalid talosEndpoints")
		}
	})

	t.Run("deprecated configDir is an error", func(t *testing.T) {
		_, err := Parse([]byte(testConfig+"configDir: _config\n"), "/base")
		if err == nil || !strings.Contains(err.Error(), "patchesDir") {
			t.Fatalf("expected configDir deprecation error, got %v", err)
		}
	})

	t.Run("invalid yaml is an error", func(t *testing.T) {
		if _, err := Parse([]byte("clusterName: ["), "/base"); err == nil {
			t.Fatal("expected decode error")
		}
	})

	t.Run("nodes are sorted", func(t *testing.T) {
		cfg, err := Parse([]byte(testConfig+`nodes:
  - {host: w2, role: worker}
  - {host: c1, role: control-plane}
  - {host: w1, role: worker}
`), "/base")
		if err != nil {
			t.Fatal(err)
		}

		if got, want := hosts(cfg.Nodes), []string{"c1", "w1", "w2"}; !slices.Equal(got, want) {
			t.Errorf("nodes = %v, want %v", got, want)
		}
	})
}

func TestDuplicateHosts(t *testing.T) {
	t.Run("in topf.yaml", func(t *testing.T) {
		_, err := Parse([]byte(testConfig+"nodes:\n  - {host: n1, role: control-plane}\n  - {host: n1, role: worker}\n"), "/base")
		if err == nil || !strings.Contains(err.Error(), "n1") {
			t.Fatalf("expected duplicate host error, got %v", err)
		}
	})

	t.Run("in topf.yaml and added nodes", func(t *testing.T) {
		cfg, err := Parse([]byte(testConfig+"nodes:\n  - {host: n1, role: control-plane}\n"), "/base")
		if err != nil {
			t.Fatal(err)
		}

		if err := cfg.AddNodes([]Node{{Host: "n2", Role: RoleWorker}, {Host: "n1", Role: RoleWorker}}); err == nil {
			t.Fatal("expected duplicate host error")
		}

		if got := hosts(cfg.Nodes); !slices.Equal(got, []string{"n1"}) {
			t.Errorf("nodes = %v, want them unchanged", got)
		}
	})
}

func TestAddNodes(t *testing.T) {
	cfg, err := Parse([]byte(testConfig+"nodes:\n  - {host: w2, role: worker}\n  - {host: c1, role: control-plane}\n"), "/base")
	if err != nil {
		t.Fatal(err)
	}

	nodes, err := ParseNodes([]byte("- {host: w1, role: worker}\n- {host: c0, role: control-plane}\n"))
	if err != nil {
		t.Fatal(err)
	}

	if err := cfg.AddNodes(nodes); err != nil {
		t.Fatal(err)
	}

	if got, want := hosts(cfg.Nodes), []string{"c0", "c1", "w1", "w2"}; !slices.Equal(got, want) {
		t.Errorf("nodes = %v, want %v", got, want)
	}
}

func TestParseNodes(t *testing.T) {
	if _, err := ParseNodes([]byte("- {host: n1}\n")); err == nil {
		t.Fatal("expected error for node without role")
	}
}
