// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package topf

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/postfinance/topf/internal/progress"
	"github.com/postfinance/topf/pkg/config"
)

func TestStabilizationCheck(t *testing.T) {
	dir := t.TempDir()
	argsFile := filepath.Join(dir, "args")

	script := func(name, exitCode string) string {
		path := filepath.Join(dir, name)
		content := "#!/bin/sh\necho \"$@\" > '" + argsFile + "'\nexit " + exitCode + "\n"

		if err := os.WriteFile(path, []byte(content), 0o700); err != nil { //nolint:gosec // must be executable
			t.Fatal(err)
		}

		return path
	}

	tests := []struct {
		name     string
		provider string
		wantArgs string
		wantErr  bool
	}{
		{name: "not configured"},
		{name: "healthy", provider: script("healthy", "0"), wantArgs: "stabilization my-cluster node1\n"},
		{name: "unhealthy", provider: script("unhealthy", "1"), wantArgs: "stabilization my-cluster node1\n", wantErr: true},
		{name: "missing binary", provider: filepath.Join(dir, "missing"), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_ = os.Remove(argsFile)

			n := &Node{
				t:    &topf{TopfConfig: &config.TopfConfig{ClusterName: "my-cluster", StabilizationProvider: tt.provider}},
				Node: &config.Node{Host: "node1"},
			}

			err := n.StabilizationCheck(progress.New(slog.New(slog.DiscardHandler), nil, "node1"))
			if (err != nil) != tt.wantErr {
				t.Errorf("StabilizationCheck() error = %v, wantErr %v", err, tt.wantErr)
			}

			args, _ := os.ReadFile(argsFile) //nolint:gosec // path from t.TempDir
			if string(args) != tt.wantArgs {
				t.Errorf("args = %q, want %q", args, tt.wantArgs)
			}
		})
	}
}
