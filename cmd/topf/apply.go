// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/mattn/go-isatty"

	"github.com/postfinance/topf/internal/cmd/apply"
	"github.com/postfinance/topf/internal/nodepool"
	"github.com/postfinance/topf/internal/topf"
	"github.com/siderolabs/talos/pkg/machinery/api/machine"
	"github.com/urfave/cli/v3"
)

const coloredAuto = "auto"

func newApplyCmd() *cli.Command {
	return &cli.Command{
		Name:        "apply",
		Usage:       "apply configuration changes to a running cluster",
		Description: `This command applies configuration changes to nodes in a running Talos cluster.`,
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:        "dry-run",
				Usage:       "only show what changes would be applied without actually applying them",
				Sources:     cli.EnvVars("TOPF_DRY_RUN"),
				DefaultText: defaultTextFalse,
			},
			&cli.BoolFlag{
				Name:        "auto-bootstrap",
				Usage:       "automatically run the bootstrap command after an apply",
				Sources:     cli.EnvVars("TOPF_AUTO_BOOTSTRAP"),
				DefaultText: defaultTextFalse,
			},
			&cli.BoolFlag{
				Name:        "skip-problematic-nodes",
				Usage:       "skip nodes with pre-flight errors and continue with healthy nodes",
				Sources:     cli.EnvVars("TOPF_SKIP_PROBLEMATIC_NODES"),
				DefaultText: defaultTextFalse,
			},
			&cli.BoolFlag{
				Name:        "skip-stabilization",
				Usage:       "don't wait for nodes to stabilize and don't run the stabilization provider after applying",
				Sources:     cli.EnvVars("TOPF_SKIP_STABILIZATION"),
				DefaultText: defaultTextFalse,
			},
			&cli.BoolFlag{
				Name:        "allow-not-ready",
				Usage:       "allow applying to nodes that are not ready (have unmet conditions)",
				Sources:     cli.EnvVars("TOPF_ALLOW_NOT_READY"),
				DefaultText: defaultTextFalse,
			},
			&cli.DurationFlag{
				Name:    "stabilization-duration",
				Usage:   "how long a node must stay ready after applying before it is considered stable",
				Value:   time.Second * 30,
				Sources: cli.EnvVars("TOPF_STABILIZATION_DURATION"),
			},
			&cli.BoolFlag{
				Name:        "skip-healthcheck-provider",
				Usage:       "don't run the configured healthcheckProvider after each changed node",
				Sources:     cli.EnvVars("TOPF_SKIP_HEALTHCHECK_PROVIDER"),
				DefaultText: defaultTextFalse,
			},
			&cli.StringFlag{
				Name:    "mode",
				Value:   "auto",
				Usage:   "apply mode: " + strings.Join(validApplyModes(), ", "),
				Sources: cli.EnvVars("TOPF_MODE"),
			},
			&cli.StringFlag{
				Name:    "max-parallel",
				Value:   "1",
				Usage:   "number of worker nodes to apply to concurrently, as an integer (e.g. \"5\") or a percentage of the worker nodes (e.g. \"25%\"); control-plane nodes are always applied to one at a time",
				Sources: cli.EnvVars("TOPF_MAX_PARALLEL"),
			},
			&cli.StringFlag{
				Name:    "colored",
				Value:   coloredAuto,
				Usage:   "colorize the reported diff: auto (color when stdout is a terminal, honoring NO_COLOR), always, never",
				Sources: cli.EnvVars("TOPF_COLORED"),
			},
		},
		Before: noPositionalArgs,
		Action: func(ctx context.Context, c *cli.Command) error {
			t := MustGetRuntime(ctx)

			mode, err := parseApplyMode(c.String("mode"))
			if err != nil {
				return err
			}

			maxParallel, err := nodepool.ParseMaxParallel(c.String("max-parallel"))
			if err != nil {
				return err
			}

			colored, err := parseColored(c.String("colored"))
			if err != nil {
				return err
			}

			err = apply.Execute(ctx, t, apply.Options{
				DryRun:                  c.Bool("dry-run"),
				AutoBootstrap:           c.Bool("auto-bootstrap"),
				SkipProblematicNodes:    c.Bool("skip-problematic-nodes"),
				SkipStabilization:       c.Bool("skip-stabilization"),
				StabilizationDuration:   c.Duration("stabilization-duration"),
				SkipHealthcheckProvider: c.Bool("skip-healthcheck-provider"),
				AllowNotReady:           c.Bool("allow-not-ready"),
				Mode:                    mode,
				Colored:                 colored,
				MaxParallel:             maxParallel,
			})
			if errors.Is(err, topf.ErrDryRunChangesDetected) {
				return cli.Exit(err.Error(), 2)
			}

			return err
		},
	}
}

// applyModes maps user-facing mode names to their protobuf values.
// https://github.com/siderolabs/talos/blob/main/cmd/talosctl/pkg/talos/helpers/mode.go
//
//nolint:gochecknoglobals // read-only lookup table
var applyModes = map[string]machine.ApplyConfigurationRequest_Mode{
	"reboot":    machine.ApplyConfigurationRequest_REBOOT, //nolint:staticcheck // backwards compatibility
	"auto":      machine.ApplyConfigurationRequest_AUTO,
	"no-reboot": machine.ApplyConfigurationRequest_NO_REBOOT,
	"staged":    machine.ApplyConfigurationRequest_STAGED,
	"try":       machine.ApplyConfigurationRequest_TRY,
}

func validApplyModes() []string {
	modes := slices.Collect(maps.Keys(applyModes))
	slices.SortFunc(modes, func(a, b string) int {
		return cmp.Compare(int32(applyModes[a]), int32(applyModes[b]))
	})

	return modes
}

func parseApplyMode(mode string) (machine.ApplyConfigurationRequest_Mode, error) {
	val, ok := applyModes[mode]
	if !ok {
		return 0, fmt.Errorf("invalid apply mode %q, valid values: %s", mode, strings.Join(validApplyModes(), ", "))
	}

	return val, nil
}

func parseColored(colored string) (bool, error) {
	switch colored {
	case "always":
		return true, nil
	case "never":
		return false, nil
	case coloredAuto, "":
		return isatty.IsTerminal(os.Stdout.Fd()) && os.Getenv("NO_COLOR") == "", nil
	default:
		return false, fmt.Errorf("invalid colored value %q, valid values: auto, always, never", colored)
	}
}
