// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package upgrade

import (
	"context"
	"log/slog"
	"testing"

	"github.com/postfinance/topf/internal/progress"
)

func TestWaitUntilStableSkipped(t *testing.T) {
	p := progress.New(slog.New(slog.DiscardHandler), nil, "node1")

	// a nil node would panic if waitUntilStable tried to reach it
	if err := waitUntilStable(context.Background(), nil, Options{SkipStabilization: true}, p); err != nil {
		t.Fatalf("waitUntilStable() = %v, want nil", err)
	}
}
