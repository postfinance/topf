// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package topf

import (
	"bytes"
	"encoding/base64"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"
)

// TestDerivedSecretRedaction checks that a SOPS secret is redacted from the
// rendered machine config, also when a template base64-encodes it.
func TestDerivedSecretRedaction(t *testing.T) {
	out, err := exec.Command("age-keygen").CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}

	var publicKey string

	for line := range strings.SplitSeq(string(out), "\n") {
		if after, ok := strings.CutPrefix(line, "# public key: "); ok {
			publicKey = after
		}

		if strings.HasPrefix(line, "AGE-SECRET-KEY-") {
			t.Setenv("SOPS_AGE_KEY", strings.TrimSpace(line))
		}
	}

	const template = `apiVersion: v1alpha1
kind: RegistryAuthConfig
name: plain.example.com
username: talos
password: {{ .Data.registryKey | quote }}
---
apiVersion: v1alpha1
kind: RegistryAuthConfig
name: derived.example.com
username: _json_key_base64
password: {{ .Data.registryKey | base64Encode | quote }}
`

	tests := []struct {
		name   string
		secret string
	}{
		{"single line", "dummy-registry-key"},
		{"multi-line JSON", "{\n  \"type\": \"service_account\",\n  \"private_key\": \"dummy\"\n}"},
		{"trailing newline", "dummy-registry-key\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()

			topfYAML, err := yaml.Marshal(map[string]any{
				"clusterName":       "test",
				"clusterEndpoint":   "https://1.2.3.4:6443",
				"kubernetesVersion": "1.36.0",
				"data":              map[string]any{"registryKey": tt.secret},
				"nodes":             []any{map[string]any{"host": "node1", "role": "worker"}},
			})
			if err != nil {
				t.Fatal(err)
			}

			if err := os.Mkdir(filepath.Join(dir, "all"), 0o700); err != nil {
				t.Fatal(err)
			}

			files := map[string]string{
				".sops.yaml":               "creation_rules:\n  - path_regex: topf\\.yaml$\n    encrypted_regex: ^registryKey$\n    age: " + publicKey + "\n",
				"topf.yaml":                string(topfYAML),
				"all/10-registry.yaml.tpl": template,
			}

			for name, content := range files {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			cmd := exec.Command("sops", "encrypt", "-i", "topf.yaml")
			cmd.Dir = dir

			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("sops encrypt: %v: %s", err, out)
			}

			// the secrets are registered while the runtime is created, so
			// capture stdout from the start
			stdout := captureStdout(t, func() {
				rt, err := NewTopfRuntime(RuntimeConfig{
					ConfigPath: filepath.Join(dir, "topf.yaml"),
					Logger:     slog.New(slog.DiscardHandler),
					Redact:     true,
				})
				if err != nil {
					t.Fatal(err)
				}

				nodes, err := rt.Render(t.Context(), false)
				if err != nil {
					t.Fatal(err)
				}

				if nodes[0].Error != nil {
					t.Fatal(nodes[0].Error)
				}

				rendered, err := nodes[0].ConfigProvider().Bytes()
				if err != nil {
					t.Fatal(err)
				}

				if !bytes.Contains(rendered, []byte(base64.StdEncoding.EncodeToString([]byte(tt.secret)))) {
					t.Fatal("the rendered config doesn't contain the base64 form")
				}

				nodes[0].printDiff(string(rendered), false)

				if err := rt.(*topf).maskedWriter.Close(); err != nil {
					t.Fatal(err)
				}
			})

			if strings.Contains(stdout, base64.StdEncoding.EncodeToString([]byte(tt.secret))) {
				t.Error("the base64 form of the secret was not redacted")
			}

			// a multi-line secret is not a single string in the YAML output
			if !strings.Contains(tt.secret, "\n") && strings.Contains(stdout, tt.secret) {
				t.Error("the secret was not redacted")
			}

			if !strings.Contains(stdout, "name: derived.example.com") {
				t.Errorf("unrelated config was redacted:\n%s", stdout)
			}
		})
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	f, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	old := os.Stdout
	os.Stdout = f

	defer func() { os.Stdout = old }()

	fn()

	out, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}

	return string(out)
}
