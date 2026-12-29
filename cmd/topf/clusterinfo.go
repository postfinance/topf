// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"fmt"

	"github.com/postfinance/topf/internal/cmd/clusterinfo"
	"github.com/urfave/cli/v3"
)

func newClusterInfoCmd() *cli.Command {
	return &cli.Command{
		Name:   "clusterinfo",
		Usage:  "output non-sensitive cluster information",
		Before: noPositionalArgs,
		Action: func(ctx context.Context, _ *cli.Command) error {
			t := MustGetRuntime(ctx)

			clusterInfo, err := clusterinfo.Get(t)
			if err != nil {
				return err
			}

			out, err := t.Redactor().MaskYAML(clusterInfo)
			if err != nil {
				return err
			}

			fmt.Println(out)

			return nil
		},
	}
}
