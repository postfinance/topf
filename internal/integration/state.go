// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

//go:build integration

package integration

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/cosi-project/runtime/pkg/safe"
	"github.com/postfinance/topf/internal/cmd/apply"
	"github.com/postfinance/topf/internal/cmd/reset"
	"github.com/postfinance/topf/internal/cmd/upgrade"
	"github.com/postfinance/topf/internal/topf"
	"github.com/siderolabs/go-retry/retry"
	"github.com/siderolabs/talos/cmd/talosctl/pkg/talos/nodedrain"
	"github.com/siderolabs/talos/pkg/kubernetes"
	"github.com/siderolabs/talos/pkg/machinery/api/machine"
	"github.com/siderolabs/talos/pkg/machinery/resources/k8s"
	"github.com/siderolabs/talos/pkg/machinery/resources/runtime"
	"github.com/siderolabs/talos/pkg/reporter"
	"github.com/stretchr/testify/require"
)

// The two stages a test can require.
const (
	Maintenance = runtime.MachineStageMaintenance
	Running     = runtime.MachineStageRunning
)

// State is the state of the whole cluster: all nodes share it.
type State struct {
	Stage   runtime.MachineStage
	Version string
}

func (s State) String() string {
	return fmt.Sprintf("%s@%s", s.Stage, s.Version)
}

const (
	settleTimeout = 10 * time.Minute
	readyTimeout  = 5 * time.Minute
	stabilization = 5 * time.Second
)

// Ensure drives the cluster into want, one edge at a time:
//
//	install  maintenance@v        -> running@v (maintenance@previous -> running@any)
//	upgrade  running@previous     -> running@current
//	wipe     running@v            -> maintenance@previous (nodes boot the ISO)
//
// maintenance@previous means a fresh ISO boot, only reached by a wipe: an
// install on top of an installed system is a no-op. For a Running target,
// config drift left by an earlier test is reverted.
//
// Running nodes on another Kubernetes version than the base config (after
// TestKubernetesUpgrade) are wiped too: applying the base config would
// downgrade Kubernetes.
func (e *Env) Ensure(t *testing.T, want State) {
	t.Helper()

	ctx := t.Context()

	t.Logf("setup: ensure %s", want)

	for range 5 {
		rt := e.Runtime(t, want.Version)

		cur, err := e.observe(ctx, rt)
		require.NoErrorf(t, err, "setup: ensure %s", want)

		if cur.Stage == Running {
			k8s, err := kubernetesVersion(ctx, rt)
			require.NoErrorf(t, err, "setup: ensure %s", want)

			if k8s != e.KubernetesVersion {
				t.Logf("setup: ensure %s: currently %s with Kubernetes %s instead of %s", want, cur, k8s, e.KubernetesVersion)
				require.NoErrorf(t, e.Wipe(ctx, t), "setup: ensure %s from %s", want, cur)

				continue
			}
		}

		if cur == want {
			if want.Stage == Running {
				require.NoErrorf(t, e.reconcile(ctx, t, want.Version), "setup: ensure %s", want)
			}

			t.Logf("setup: reached %s", want)

			return
		}

		t.Logf("setup: ensure %s: currently %s", want, cur)
		require.NoErrorf(t, e.step(ctx, t, cur, want), "setup: ensure %s from %s", want, cur)
	}

	t.Fatalf("setup: ensure %s: not reached", want)
}

// step takes the next edge on the shortest path from cur to want.
func (e *Env) step(ctx context.Context, t *testing.T, cur, want State) error {
	switch {
	case cur.Version == want.Version && cur.Stage == Maintenance:
		return e.Install(ctx, t, want.Version)
	case cur == State{Maintenance, e.PreviousVersion}:
		// fresh ISO boot: any version installs
		return e.Install(ctx, t, want.Version)
	case cur.Stage == Maintenance:
		// upgrade and reset skip maintenance nodes: configure them first
		return e.Install(ctx, t, cur.Version)
	case cur.Version == e.PreviousVersion && want.Version == e.CurrentVersion:
		return e.Upgrade(ctx, t, want.Version)
	default:
		// the only way back to an older version is a fresh ISO boot
		return e.Wipe(ctx, t)
	}
}

// observe waits for the nodes to settle in maintenance or running and returns
// their common state.
func (e *Env) observe(ctx context.Context, rt topf.Topf) (State, error) {
	var nodes []*topf.Node

	err := retry.Constant(settleTimeout, retry.WithUnits(10*time.Second), retry.WithErrorLogging(true)).RetryWithContext(ctx, func(ctx context.Context) error {
		var err error

		nodes, err = rt.FilteredNodes(ctx)
		if err != nil {
			return retry.ExpectedError(err)
		}

		for _, n := range nodes {
			if n.Error != nil {
				return retry.ExpectedErrorf("node %s: %w", n.Node.Host, n.Error)
			}

			if s := n.MachineStatus.Stage; s != Maintenance && s != Running {
				return retry.ExpectedErrorf("node %s in stage %s", n.Node.Host, s)
			}
		}

		return nil
	})
	if err != nil {
		return State{}, fmt.Errorf("nodes did not settle within %s: %w\n%s", settleTimeout, err, describeNodes(nodes))
	}

	if len(nodes) != e.Nodes {
		return State{}, fmt.Errorf("expected %d nodes, got %d", e.Nodes, len(nodes))
	}

	cur := stateOf(nodes[0])

	for _, n := range nodes[1:] {
		s := stateOf(n)
		if s.Version != cur.Version {
			return State{}, fmt.Errorf("nodes run different versions, recreate the cluster:\n%s", describeNodes(nodes))
		}

		// e.g. an interrupted TestNodeRejoin: an install fixes it
		if s.Stage == Maintenance {
			cur.Stage = Maintenance
		}
	}

	return cur, nil
}

// kubernetesVersion returns the Kubernetes version of the kubelets, which
// talosctl upgrade-k8s upgrades last. All nodes must run the same version.
func kubernetesVersion(ctx context.Context, rt topf.Topf) (string, error) {
	nodes, err := rt.FilteredNodes(ctx)
	if err != nil {
		return "", err
	}

	versions := map[string][]string{}

	for _, n := range nodes {
		v, err := kubeletVersion(ctx, n)
		if err != nil {
			return "", fmt.Errorf("node %s: %w", n.Node.Host, err)
		}

		versions[v] = append(versions[v], n.Node.Host)
	}

	if len(versions) != 1 {
		return "", fmt.Errorf("nodes run different Kubernetes versions: %v", versions)
	}

	for v := range versions {
		return v, nil
	}

	return "", errors.New("no nodes")
}

func kubeletVersion(ctx context.Context, n *topf.Node) (string, error) {
	c, err := n.Client(ctx)
	if err != nil {
		return "", err
	}

	defer c.Close() //nolint:errcheck

	spec, err := safe.StateGetByID[*k8s.KubeletSpec](ctx, c.State(), k8s.KubeletID)
	if err != nil {
		return "", fmt.Errorf("kubelet spec: %w", err)
	}

	tag, ok := kubernetes.VersionFromImageRef(spec.TypedSpec().Image)
	if !ok {
		return "", fmt.Errorf("no version in kubelet image %q", spec.TypedSpec().Image)
	}

	return normalizeVersion(tag), nil
}

func stateOf(n *topf.Node) State {
	return State{n.MachineStatus.Stage, normalizeVersion(n.RunningVersion())}
}

// reconcile waits for the nodes to be ready (a config change may still be
// rolling out) and reverts drift from the base config.
func (e *Env) reconcile(ctx context.Context, t *testing.T, version string) error {
	rt := e.Runtime(t, version)

	if err := WaitForReady(ctx, rt); err != nil {
		return err
	}

	err := apply.Execute(ctx, rt, apply.Options{DryRun: true, Mode: machine.ApplyConfigurationRequest_AUTO})
	if errors.Is(err, topf.ErrDryRunChangesDetected) {
		t.Logf("setup: config drift, applying the base config")

		err = apply.Execute(ctx, rt, apply.Options{
			StabilizationDuration: stabilization,
			Mode:                  machine.ApplyConfigurationRequest_AUTO,
		})
	}

	if err != nil {
		return fmt.Errorf("reconcile config: %w", err)
	}

	return WaitForReady(ctx, rt)
}

// Install applies the base config at version to maintenance nodes,
// bootstraps etcd and waits for the nodes to be ready.
func (e *Env) Install(ctx context.Context, t *testing.T, version string) error {
	t.Logf("install %s", version)

	rt := e.Runtime(t, version)

	err := apply.Execute(ctx, rt, apply.Options{
		AutoBootstrap:         true,
		AllowNotReady:         true,
		StabilizationDuration: stabilization,
		Mode:                  machine.ApplyConfigurationRequest_AUTO,
	})
	if err != nil {
		return fmt.Errorf("install %s: %w", version, err)
	}

	return WaitForReady(ctx, rt)
}

// Upgrade upgrades running nodes to version, one at a time with drain.
func (e *Env) Upgrade(ctx context.Context, t *testing.T, version string) error {
	t.Logf("upgrade to %s", version)

	err := upgrade.Execute(ctx, e.Runtime(t, version), upgrade.Options{
		RebootMode:            machine.RebootRequest_DEFAULT,
		Drain:                 true,
		DrainTimeout:          nodedrain.DefaultDrainTimeout,
		TaintPending:          true,
		StabilizationDuration: stabilization,
		ReporterMode:          reporter.OutputModePlain,
	})
	if err != nil {
		return fmt.Errorf("upgrade to %s: %w", version, err)
	}

	return nil
}

// Wipe wipes the whole system disk of the running nodes, so they boot the
// ISO again into maintenance at the previous version.
func (e *Env) Wipe(ctx context.Context, t *testing.T) error {
	t.Logf("wipe")

	err := reset.Execute(ctx, e.Runtime(t, e.PreviousVersion), reset.Options{
		WipeMode:           machine.ResetRequest_SYSTEM_DISK,
		Graceful:           false,
		Reboot:             true,
		WaitForMaintenance: true,
	})
	if err != nil {
		return fmt.Errorf("wipe: %w", err)
	}

	return nil
}

// WaitForReady waits until all nodes are running, ready and error free.
func WaitForReady(ctx context.Context, rt topf.Topf) error {
	rt.Logger().Info("waiting for nodes to be ready", "timeout", readyTimeout)

	var nodes []*topf.Node

	err := retry.Constant(readyTimeout, retry.WithUnits(10*time.Second), retry.WithErrorLogging(true)).RetryWithContext(ctx, func(ctx context.Context) error {
		var err error

		nodes, err = rt.FilteredNodes(ctx)
		if err != nil {
			return retry.ExpectedError(err)
		}

		for _, n := range nodes {
			if n.Error != nil || n.MachineStatus.Stage != Running || !n.MachineStatus.Status.Ready {
				return retry.ExpectedErrorf("node %s not ready", n.Node.Host)
			}
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("nodes did not become ready within %s: %w\n%s", readyTimeout, err, describeNodes(nodes))
	}

	return nil
}

func describeNodes(nodes []*topf.Node) string {
	var sb strings.Builder

	for _, n := range nodes {
		fmt.Fprintf(&sb, "- %s: %s ready=%t error=%v", n.Node.Host, stateOf(n), n.MachineStatus.Status.Ready, n.Error)

		for _, c := range n.MachineStatus.Status.UnmetConditions {
			fmt.Fprintf(&sb, " [%s: %s]", c.Name, c.Reason)
		}

		sb.WriteString("\n")
	}

	return sb.String()
}
