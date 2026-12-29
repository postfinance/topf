// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package topf

import (
	"encoding/base64"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/siderolabs/talos/pkg/machinery/config/container"
	"github.com/siderolabs/talos/pkg/machinery/config/generate/secrets"
	"go.yaml.in/yaml/v4"
)

// ageKey creates an age key for sops and returns its public key.
func ageKey(t *testing.T) string {
	t.Helper()

	out, err := exec.Command("age-keygen").Output()
	if err != nil {
		t.Fatal(err)
	}

	t.Setenv("SOPS_AGE_KEY", string(out))

	_, after, _ := strings.Cut(string(out), "# public key: ")
	publicKey, _, _ := strings.Cut(after, "\n")

	return publicKey
}

// sopsEncrypt encrypts a file in place, with the .sops.yaml next to it.
func sopsEncrypt(t *testing.T, path string) {
	t.Helper()

	cmd := exec.Command("sops", "encrypt", "-i", filepath.Base(path))
	cmd.Dir = filepath.Dir(path)

	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("sops encrypt: %v: %s", err, out)
	}
}

// TestEncryptedBundleRedaction checks that the public certificates of a
// SOPS-encrypted secrets bundle are not redacted.
func TestEncryptedBundleRedaction(t *testing.T) {
	dir := t.TempDir()

	bundle, err := secrets.NewBundle(secrets.NewFixedClock(time.Now()), nil)
	if err != nil {
		t.Fatal(err)
	}

	bundleBytes, err := yaml.Marshal(bundle)
	if err != nil {
		t.Fatal(err)
	}

	files := map[string]string{
		".sops.yaml":   "creation_rules:\n  - path_regex: secrets\\.yaml$\n    age: " + ageKey(t) + "\n",
		"secrets.yaml": string(bundleBytes),
		"topf.yaml":    "clusterName: test\nclusterEndpoint: https://1.2.3.4:6443\nkubernetesVersion: 1.36.0\nnodes:\n  - host: node1\n    role: worker\n",
	}

	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	sopsEncrypt(t, filepath.Join(dir, "secrets.yaml"))

	rt, err := NewTopfRuntime(RuntimeConfig{ConfigPath: filepath.Join(dir, "topf.yaml"), Redact: true})
	if err != nil {
		t.Fatal(err)
	}

	loaded, err := rt.Secrets()
	if err != nil {
		t.Fatal(err)
	}

	crt := base64.StdEncoding.EncodeToString(loaded.Certs.K8s.Crt)
	if got, err := rt.Redactor().MaskYAML(crt); err != nil || got != crt+"\n" {
		t.Errorf("the CA certificate was redacted: %s, %v", got, err)
	}
}

// TestSOPSSecretInDiff checks that a multi-line SOPS secret is redacted as is,
// base64-encoded and in a marked field.
func TestSOPSSecretInDiff(t *testing.T) {
	dir := t.TempDir()

	for name, content := range map[string]string{
		".sops.yaml": "creation_rules:\n  - encrypted_regex: ^key$\n    age: " + ageKey(t) + "\n",
		"topf.yaml": "clusterName: test\nclusterEndpoint: https://1.2.3.4:6443\nkubernetesVersion: 1.36.0\n" +
			"data:\n  key: |\n    {\n      \"private_key\": \"dummy\"\n    }\nnodes:\n  - host: node1\n    role: worker\n",
		"all/ext.yaml.tpl": `apiVersion: v1alpha1
kind: ExtensionServiceConfig
name: ext
configFiles:
  - content: {{ .Data.key | quote }}
    mountPath: /plain
  - content: {{ .Data.key | base64Encode }}
    mountPath: /encoded
environment:
  - KEY={{ .Data.key | fromJSON | toJSON }} # topf:redact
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

	sopsEncrypt(t, filepath.Join(dir, "topf.yaml"))

	rt, err := NewTopfRuntime(RuntimeConfig{ConfigPath: filepath.Join(dir, "topf.yaml"), Redact: true, Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}

	nodes, err := rt.Render(t.Context(), false)
	if err != nil || nodes[0].Error != nil {
		t.Fatal(err, nodes[0].Error)
	}

	empty, err := container.New()
	if err != nil {
		t.Fatal(err)
	}

	diff, err := rt.Redactor().Diff(empty, nodes[0].ConfigProvider())
	if err != nil {
		t.Fatal(err)
	}

	if strings.Count(diff, "content: <redacted>\n") != 2 {
		t.Errorf("want both contents redacted, got:\n%s", diff)
	}

	if strings.Contains(diff, "dummy") {
		t.Errorf("the marked field was not redacted:\n%s", diff)
	}
}
