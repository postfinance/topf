// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package topf

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRenderConfigVersion checks that configVersion selects the config format
// per node and is available in templates, but doesn't change the installer image.
func TestRenderConfigVersion(t *testing.T) {
	dir := t.TempDir()

	for name, content := range map[string]string{
		"topf.yaml": `clusterName: test
clusterEndpoint: https://1.2.3.4:6443
kubernetesVersion: 1.36.0
talosVersion: 1.15.0
configVersion: 1.14
nodes:
  - host: node1
    role: control-plane
  - host: node2
    role: control-plane
    configVersion: 1.15
`,
		"all/format.yaml.tpl": `machine:
  nodeLabels:
    format: "{{ .Node.ResolvedConfigVersion }}"
`,
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	rt, err := NewTopfRuntime(RuntimeConfig{ConfigPath: filepath.Join(dir, "topf.yaml"), Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}

	nodes, err := rt.Render(t.Context(), false)
	if err != nil {
		t.Fatal(err)
	}

	for i, want := range [][]string{
		{`format: "1.14"`, "\n    etcd:\n"},
		{`format: "1.15"`, "\nkind: EtcdMemberConfig\n"},
	} {
		node := nodes[i]
		if node.Error != nil {
			t.Fatal(node.Error)
		}

		if image := node.InstallerImageRef(); !strings.HasSuffix(image, ":v1.15.0") {
			t.Errorf("%s: installer image = %s, want v1.15.0", node.Node.Host, image)
		}

		rendered, err := node.ConfigProvider().Bytes()
		if err != nil {
			t.Fatal(err)
		}

		for _, part := range want {
			if !strings.Contains(string(rendered), part) {
				t.Errorf("%s: missing %q in:\n%s", node.Node.Host, part, rendered)
			}
		}
	}
}
