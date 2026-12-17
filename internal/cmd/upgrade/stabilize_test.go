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
