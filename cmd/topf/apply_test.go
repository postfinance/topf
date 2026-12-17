// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"testing"

	"github.com/urfave/cli/v3"
)

func TestSkipStabilizationFlag(t *testing.T) {
	for _, newCmd := range []func() *cli.Command{newApplyCmd, newUpgradeCmd} {
		var got bool

		cmd := &cli.Command{
			Name:  "cmd",
			Flags: newCmd().Flags,
			Action: func(_ context.Context, c *cli.Command) error {
				got = c.Bool("skip-stabilization")

				return nil
			},
		}

		if err := cmd.Run(context.Background(), []string{"cmd", "--skip-stabilization"}); err != nil {
			t.Fatalf("%s: %v", newCmd().Name, err)
		}

		if !got {
			t.Errorf("%s: --skip-stabilization not set", newCmd().Name)
		}
	}
}
