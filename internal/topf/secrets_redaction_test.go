// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package topf

import (
	"bytes"
	"encoding/base64"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/postfinance/topf/internal/maskedwriter"
	"github.com/siderolabs/talos/pkg/machinery/config/generate/secrets"
	"go.yaml.in/yaml/v4"
)

// TestEncryptedBundleRedaction checks that a SOPS-encrypted secrets bundle
// only registers its secret parts for redaction, not the public certificates.
func TestEncryptedBundleRedaction(t *testing.T) {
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
		".sops.yaml":   "creation_rules:\n  - path_regex: secrets\\.yaml$\n    age: " + publicKey + "\n",
		"secrets.yaml": string(bundleBytes),
		"topf.yaml":    "clusterName: test\nclusterEndpoint: https://1.2.3.4:6443\nkubernetesVersion: 1.36.0\nnodes:\n  - host: node1\n    role: worker\n",
	}

	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	cmd := exec.Command("sops", "encrypt", "-i", "secrets.yaml")
	cmd.Dir = dir

	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("sops encrypt: %v: %s", err, out)
	}

	rt, err := NewTopfRuntime(RuntimeConfig{ConfigPath: filepath.Join(dir, "topf.yaml"), Redact: true})
	if err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer

	tp := rt.(*topf)
	tp.maskedWriter = maskedwriter.New(&buf, nil)

	loaded, err := tp.Secrets()
	if err != nil {
		t.Fatal(err)
	}

	// as in the YAML of the bundle and in clusterinfo: base64 of the PEM
	crt := base64.StdEncoding.EncodeToString(loaded.Certs.K8s.Crt)
	key := base64.StdEncoding.EncodeToString(loaded.Certs.K8s.Key)

	if _, err := tp.Writer().Write([]byte(crt + "\n" + key)); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(buf.String(), crt) {
		t.Error("the CA certificate was redacted")
	}

	if strings.Contains(buf.String(), key) {
		t.Error("the CA private key was not redacted")
	}
}
