// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package upgrade

import (
	"context"
	"log/slog"
	"testing"

	"github.com/postfinance/topf/internal/progress"
)

func TestStabilizeSkipped(t *testing.T) {
	p := progress.New(slog.New(slog.DiscardHandler), nil, "node1")

	// a nil node would panic if stabilize tried to reach it
	if err := stabilize(context.Background(), nil, Options{SkipStabilization: true}, p); err != nil {
		t.Fatalf("stabilize() = %v, want nil", err)
	}
}

func TestUncordonAfterReboot(t *testing.T) {
	tests := []struct {
		name string
		opts Options
		want bool
	}{
		{name: "drained", opts: Options{Drain: true}, want: true},
		{name: "not drained", opts: Options{}},
		{name: "drained, stabilization skipped", opts: Options{Drain: true, SkipStabilization: true}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := uncordonAfterReboot(tt.opts); got != tt.want {
				t.Errorf("uncordonAfterReboot() = %v, want %v", got, tt.want)
			}
		})
	}
}
