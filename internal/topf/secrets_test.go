// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package topf

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	talossecrets "github.com/siderolabs/talos/pkg/machinery/config/generate/secrets"
	"gopkg.in/yaml.v3"

	"github.com/postfinance/topf/internal/secrets"
	"github.com/postfinance/topf/pkg/config"
)

// TestSecretsSingleValsReference uses a secrets.yaml that only contains a vals
// reference to the bundle. It must never be replaced by a generated bundle.
func TestSecretsSingleValsReference(t *testing.T) {
	want, err := talossecrets.NewBundle(talossecrets.NewFixedClock(time.Now()), nil)
	if err != nil {
		t.Fatal(err)
	}

	bundle, err := yaml.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		stored  []byte
		wantErr bool
	}{
		{name: "bundle", stored: bundle},
		{name: "empty", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			stored := filepath.Join(dir, "stored")
			path := filepath.Join(dir, "secrets.yaml")
			ref := "ref+file://" + stored + "\n"

			for file, content := range map[string][]byte{stored: tt.stored, path: []byte(ref)} {
				if err := os.WriteFile(file, content, 0o600); err != nil {
					t.Fatal(err)
				}
			}

			rt := &topf{
				TopfConfig:      &config.TopfConfig{ClusterName: "test"},
				logger:          slog.New(slog.DiscardHandler),
				secretsProvider: &filesystemSecrets{path: path, resolver: secrets.NewResolver(func([]string) {})},
			}

			got, err := rt.Secrets()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Secrets() error = %v, wantErr %v", err, tt.wantErr)
			}

			if err == nil && got.Cluster.ID != want.Cluster.ID {
				t.Errorf("cluster ID = %s, want %s", got.Cluster.ID, want.Cluster.ID)
			}

			if content := readFile(t, path); content != ref {
				t.Error("secrets.yaml was overwritten")
			}
		})
	}
}
