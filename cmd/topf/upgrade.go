// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/postfinance/topf/internal/cmd/upgrade"
	"github.com/postfinance/topf/internal/nodepool"
	"github.com/postfinance/topf/internal/topf"
	"github.com/siderolabs/talos/cmd/talosctl/pkg/talos/nodedrain"
	"github.com/siderolabs/talos/pkg/machinery/api/machine"
	"github.com/siderolabs/talos/pkg/reporter"
	"github.com/urfave/cli/v3"
	corev1 "k8s.io/api/core/v1"
)

func newUpgradeCmd() *cli.Command {
	return &cli.Command{
		Name:        "upgrade",
		Usage:       "upgrades talos on each node to the desired version",
		Description: `Issues upgrade commands to each node to upgrade Talos to the desired version specified in the installer image.`,
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:        "dry-run",
				Usage:       "only show what upgrades would be performed without actually upgrading",
				Sources:     cli.EnvVars("TOPF_DRY_RUN"),
				DefaultText: defaultTextFalse,
			},
			&cli.StringFlag{
				Name:    "max-parallel",
				Value:   "1",
				Usage:   "number of worker nodes to upgrade concurrently, as an integer (e.g. \"5\") or a percentage of the worker nodes (e.g. \"25%\"); control-plane nodes are always upgraded one at a time",
				Sources: cli.EnvVars("TOPF_MAX_PARALLEL"),
			},
			&cli.StringFlag{
				Name:    "reboot-mode",
				Value:   "default",
				Usage:   "select the reboot mode during upgrade: \"default\" uses kexec, \"powercycle\" does a full reboot",
				Sources: cli.EnvVars("TOPF_REBOOT_MODE"),
			},
			&cli.BoolFlag{
				Name:        "drain",
				Usage:       "cordon and drain the Kubernetes node before rebooting, then uncordon after the node becomes Ready again",
				Value:       true,
				Sources:     cli.EnvVars("TOPF_DRAIN"),
				DefaultText: defaultTextTrue,
			},
			&cli.DurationFlag{
				Name:    "drain-timeout",
				Usage:   "maximum time to wait for pod evictions (and, with --delete-if-eviction-fails, deletions) to complete during drain",
				Value:   nodedrain.DefaultDrainTimeout,
				Sources: cli.EnvVars("TOPF_DRAIN_TIMEOUT"),
			},
			&cli.BoolFlag{
				Name:        "delete-if-eviction-fails",
				Usage:       "if graceful drain fails (e.g. a PodDisruptionBudget blocks eviction), retry by deleting pods directly (DELETE instead of EVICT, bypassing PDBs); uses --drain-timeout for the delete fallback",
				Sources:     cli.EnvVars("TOPF_DELETE_IF_EVICTION_FAILS"),
				DefaultText: defaultTextFalse,
			},
			&cli.DurationFlag{
				Name:    "stabilization-duration",
				Usage:   "how long a node must stay ready after rebooting before it is considered stable",
				Value:   time.Second * 30,
				Sources: cli.EnvVars("TOPF_STABILIZATION_DURATION"),
			},
			&cli.BoolFlag{
				Name:        "skip-stabilization",
				Usage:       "don't wait for nodes to stabilize after rebooting and don't run the stabilization provider",
				Sources:     cli.EnvVars("TOPF_SKIP_STABILIZATION"),
				DefaultText: defaultTextFalse,
			},
			&cli.BoolFlag{
				Name:        "skip-healthcheck-provider",
				Usage:       "don't run the configured healthcheckProvider after each changed node",
				Sources:     cli.EnvVars("TOPF_SKIP_HEALTHCHECK_PROVIDER"),
				DefaultText: defaultTextFalse,
			},
			&cli.BoolFlag{
				Name:        "allow-not-ready",
				Usage:       "allow upgrading nodes that are not ready (have unmet conditions)",
				Sources:     cli.EnvVars("TOPF_ALLOW_NOT_READY"),
				DefaultText: defaultTextFalse,
			},
			&cli.BoolFlag{
				Name:        "stage",
				Usage:       "install upgrade artifacts without rebooting; the node can be rebooted later to complete the upgrade",
				Sources:     cli.EnvVars("TOPF_STAGE"),
				DefaultText: defaultTextFalse,
			},
			&cli.StringMapFlag{
				Name:      "stage-label",
				Usage:     "Kubernetes node label to apply after staging an upgrade (key=value); can be repeated; requires --stage",
				Sources:   cli.EnvVars("TOPF_STAGE_LABEL"),
				Validator: rejectEmptyKey,
			},
			&cli.StringMapFlag{
				Name:      "stage-annotation",
				Usage:     "Kubernetes node annotation to apply after staging an upgrade (key=value); can be repeated; requires --stage",
				Sources:   cli.EnvVars("TOPF_STAGE_ANNOTATION"),
				Validator: rejectEmptyKey,
			},
			&cli.StringSliceFlag{
				Name:    "stage-taint",
				Usage:   "Kubernetes node taint to apply after staging an upgrade (key[=value]:Effect); can be repeated; requires --stage",
				Sources: cli.EnvVars("TOPF_STAGE_TAINT"),
			},
			&cli.StringFlag{
				Name:    "progress",
				Value:   "AUTO",
				Usage:   "render per-node progress with the talos console reporter: \"AUTO\" enables it when stderr is a terminal and upgrades run sequentially, \"PLAIN\" always uses slog",
				Sources: cli.EnvVars("TOPF_PROGRESS"),
			},
		},
		Before: noPositionalArgs,
		Action: func(ctx context.Context, c *cli.Command) error {
			t := MustGetRuntime(ctx)

			rebootMode, err := parseRebootMode(c.String("reboot-mode"))
			if err != nil {
				return err
			}

			maxParallel, err := nodepool.ParseMaxParallel(c.String("max-parallel"))
			if err != nil {
				return err
			}

			reporterMode, err := parseProgressMode(c.String("progress"))
			if err != nil {
				return err
			}

			stageTaints, err := parseTaints(c.StringSlice("stage-taint"))
			if err != nil {
				return err
			}

			err = upgrade.Execute(ctx, t, upgrade.Options{
				DryRun:                  c.Bool("dry-run"),
				RebootMode:              rebootMode,
				AllowNotReady:           c.Bool("allow-not-ready"),
				Drain:                   c.Bool("drain"),
				DrainTimeout:            c.Duration("drain-timeout"),
				StabilizationDuration:   c.Duration("stabilization-duration"),
				SkipStabilization:       c.Bool("skip-stabilization"),
				SkipHealthcheckProvider: c.Bool("skip-healthcheck-provider"),
				DeleteIfEvictionFails:   c.Bool("delete-if-eviction-fails"),
				Stage:                   c.Bool("stage"),
				StageLabels:             c.StringMap("stage-label"),
				StageAnnotations:        c.StringMap("stage-annotation"),
				StageTaints:             stageTaints,
				MaxParallel:             maxParallel,
				ReporterMode:            reporterMode,
			})
			if errors.Is(err, topf.ErrDryRunChangesDetected) {
				return cli.Exit(err.Error(), 2)
			}

			return err
		},
	}
}

// rebootModes maps user-facing mode names to their protobuf values, using the
// RebootRequest_Mode enum consumed by the Reboot RPC of the
// LifecycleService-based upgrade flow.
// https://github.com/siderolabs/talos/blob/main/cmd/talosctl/pkg/talos/helpers/mode.go
var rebootModes = map[string]machine.RebootRequest_Mode{ //nolint:gochecknoglobals // read-only lookup table
	"default":    machine.RebootRequest_DEFAULT,
	"powercycle": machine.RebootRequest_POWERCYCLE,
}

func validRebootModes() []string {
	modes := slices.Collect(maps.Keys(rebootModes))
	slices.SortFunc(modes, func(a, b string) int {
		return cmp.Compare(int32(rebootModes[a]), int32(rebootModes[b]))
	})

	return modes
}

func parseRebootMode(mode string) (machine.RebootRequest_Mode, error) {
	val, ok := rebootModes[mode]
	if !ok {
		return 0, fmt.Errorf("invalid reboot mode %q, valid values: %s", mode, strings.Join(validRebootModes(), ", "))
	}

	return val, nil
}

func parseProgressMode(mode string) (reporter.OutputMode, error) {
	switch strings.ToUpper(mode) {
	case "AUTO":
		return reporter.OutputModeAuto, nil
	case "PLAIN":
		return reporter.OutputModePlain, nil
	default:
		return 0, fmt.Errorf("invalid progress mode %q, valid values: AUTO, PLAIN", mode)
	}
}

func rejectEmptyKey(values map[string]string) error {
	if value, ok := values[""]; ok {
		return fmt.Errorf("%q has no key, expected key=value", "="+value)
	}

	return nil
}

// parseTaints parses taints in the form key[=value]:Effect.
func parseTaints(values []string) ([]corev1.Taint, error) {
	taints := make([]corev1.Taint, 0, len(values))

	for _, taint := range values {
		keyValue, effect, _ := strings.Cut(taint, ":")
		key, value, _ := strings.Cut(keyValue, "=")

		if key == "" || effect == "" {
			return nil, fmt.Errorf("invalid taint %q: expected key[=value]:Effect", taint)
		}

		taints = append(taints, corev1.Taint{Key: key, Value: value, Effect: corev1.TaintEffect(effect)})
	}

	return taints, nil
}
