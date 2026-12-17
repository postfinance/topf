// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"errors"
	"strings"

	"github.com/postfinance/topf/internal/cmd/reset"
	"github.com/urfave/cli/v3"
)

func newResetCmd() *cli.Command {
	return &cli.Command{
		Name:  "reset",
		Usage: "reset talos node(s) by wiping system partitions and/or user disks",
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "full",
				Usage:   "REMOVED: use --system-labels-to-wipe instead",
				Sources: cli.EnvVars("TOPF_FULL"),
				Hidden:  true,
				Action:  removedFullFlag,
			},
			&cli.StringFlag{
				Name:      "wipe-mode",
				Value:     "all",
				Usage:     "disk reset mode: " + strings.Join(reset.WipeModes(), ", "),
				Sources:   cli.EnvVars("TOPF_WIPE_MODE"),
				Validator: func(s string) error { _, err := reset.ParseWipeMode(s); return err },
			},
			&cli.StringSliceFlag{
				Name:    "system-labels-to-wipe",
				Usage:   "if set, only wipe the system disk partitions with these labels (e.g. STATE,EPHEMERAL) and keep the others intact",
				Sources: cli.EnvVars("TOPF_SYSTEM_LABELS_TO_WIPE"),
			},
			&cli.StringSliceFlag{
				Name:    "user-disks-to-wipe",
				Usage:   "if set, wipe the given user disk devices (e.g. /dev/sdb)",
				Sources: cli.EnvVars("TOPF_USER_DISKS_TO_WIPE"),
			},
			&cli.BoolFlag{
				Name:        "graceful",
				Value:       true,
				Usage:       "if true, attempt to cordon/drain node and leave etcd (if applicable)",
				Sources:     cli.EnvVars("TOPF_GRACEFUL"),
				DefaultText: defaultTextTrue,
			},
			&cli.BoolFlag{
				Name:        "reboot",
				Usage:       "reboot the node after resetting instead of shutting it down (implied by --wait-for-maintenance)",
				Sources:     cli.EnvVars("TOPF_REBOOT"),
				DefaultText: defaultTextFalse,
			},
			&cli.BoolFlag{
				Name:        "wait-for-maintenance",
				Usage:       "wait for all reset nodes to reach maintenance mode",
				Sources:     cli.EnvVars("TOPF_WAIT_FOR_MAINTENANCE"),
				DefaultText: defaultTextFalse,
			},
		},
		Description: `This command resets Talos node(s) by wiping system partitions and/or user disks, mirroring "talosctl reset".`,
		Before:      noPositionalArgs,
		Action: func(ctx context.Context, c *cli.Command) error {
			t := MustGetRuntime(ctx)

			mode, err := reset.ParseWipeMode(c.String("wipe-mode"))
			if err != nil {
				return err
			}

			reboot, err := resolveReboot(c)
			if err != nil {
				return err
			}

			opts := reset.Options{
				WipeMode:           mode,
				SystemLabelsToWipe: c.StringSlice("system-labels-to-wipe"),
				UserDisksToWipe:    c.StringSlice("user-disks-to-wipe"),
				Graceful:           c.Bool("graceful"),
				Reboot:             reboot,
				WaitForMaintenance: c.Bool("wait-for-maintenance"),
			}

			return reset.Execute(ctx, t, opts)
		},
	}
}

// removedFullFlag rejects the removed --full flag (and TOPF_FULL). It is kept
// so that the env var does not get silently ignored, which would fall back to
// wiping all system partitions.
func removedFullFlag(_ context.Context, _ *cli.Command, full bool) error {
	if full {
		return errors.New("--full (TOPF_FULL) has been removed: wiping all system partitions is the default, remove the flag")
	}

	return errors.New("--full (TOPF_FULL) has been removed: use --system-labels-to-wipe STATE,EPHEMERAL instead of --full=false")
}

// resolveReboot returns whether nodes should reboot after the reset. Like
// talosctl, nodes shut down by default. --wait-for-maintenance implies a
// reboot, as a node that shuts down never reaches maintenance mode, and
// rejects an explicit --reboot=false.
func resolveReboot(c *cli.Command) (bool, error) {
	if !c.Bool("wait-for-maintenance") {
		return c.Bool("reboot"), nil
	}

	if c.IsSet("reboot") && !c.Bool("reboot") {
		return false, errors.New("--wait-for-maintenance requires --reboot: nodes that shut down never reach maintenance mode")
	}

	return true, nil
}
