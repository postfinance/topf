// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

// Package upgrade contains the logic to upgrade Talos OS on cluster nodes
package upgrade

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"regexp"
	"slices"
	"time"

	"github.com/postfinance/topf/internal/interactive"
	"github.com/postfinance/topf/internal/nodepool"
	"github.com/postfinance/topf/internal/progress"
	"github.com/postfinance/topf/internal/topf"
	"github.com/siderolabs/talos/pkg/machinery/api/common"
	"github.com/siderolabs/talos/pkg/machinery/api/machine"
	"github.com/siderolabs/talos/pkg/machinery/client"
	"github.com/siderolabs/talos/pkg/machinery/resources/runtime"
	"github.com/siderolabs/talos/pkg/reporter"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes"
)

// Options contains the options for the upgrade execution
type Options struct {
	// Only show what upgrades would be performed without actually upgrading
	DryRun bool

	// RebootMode controls how the node is rebooted after the upgrade.
	RebootMode machine.RebootRequest_Mode

	// AllowNotReady allows upgrading nodes that are not ready (have unmet conditions).
	AllowNotReady bool

	// Drain controls whether the Kubernetes node is cordoned and drained
	// before the reboot and uncordoned after the node becomes Ready again.
	Drain bool

	// DrainTimeout is the maximum time to wait for pod evictions to complete.
	DrainTimeout time.Duration

	// TaintPending taints all nodes to upgrade until they are upgraded, so that
	// drained pods prefer upgraded nodes. It requires Drain.
	TaintPending bool

	// StabilizationDuration is how long a node must stay ready after
	// rebooting before it is considered stable.
	StabilizationDuration time.Duration

	// SkipStabilization doesn't wait for nodes to stabilize after rebooting.
	SkipStabilization bool

	// SkipHealthcheckProvider skips the configured healthcheck provider.
	SkipHealthcheckProvider bool

	// DeleteIfEvictionFails retries the drain with direct pod deletion
	// (DELETE instead of EVICT, bypassing PDBs) if the graceful drain fails.
	DeleteIfEvictionFails bool

	// Stage installs upgrade artifacts without rebooting. The node is
	// labeled/tainted (if StageLabels/StageTaints are set) so an external
	// controller or human can reboot it later.
	Stage bool

	// StageLabels, StageAnnotations and StageTaints are added to the
	// Kubernetes node after staging. They require Stage.
	StageLabels      map[string]string
	StageAnnotations map[string]string
	StageTaints      []corev1.Taint

	// MaxParallel controls how many worker nodes are upgraded concurrently.
	// Control-plane nodes are always upgraded one at a time.
	MaxParallel nodepool.MaxParallel

	// ReporterMode controls per-node progress rendering (reporter vs slog).
	ReporterMode reporter.OutputMode
}

// Execute performs the Talos OS upgrades for all nodes in the cluster
func Execute(ctx context.Context, t topf.Topf, opts Options) error {
	logger := t.Logger().With("command", "upgrade")

	if opts.hasStageMetadata() && !opts.Stage {
		return errors.New("--stage-label, --stage-annotation, and --stage-taint require --stage")
	}

	if opts.TaintPending && (!opts.Drain || opts.Stage) {
		return errors.New("--taint-pending requires --drain and can't be used with --stage")
	}

	nodes, err := t.FilteredNodes(ctx)
	if err != nil {
		return err
	}

	if t.Confirm() && !opts.DryRun && opts.MaxParallel.Workers(nodes) > 1 {
		return errors.New("--max-parallel > 1 requires --confirm=false: interactive prompts cannot be answered during concurrent upgrades")
	}

	healthy := topf.HealthyNodes(logger, nodes, opts.AllowNotReady, runtime.MachineStageRunning, runtime.MachineStageBooting)
	if len(healthy) != len(nodes) {
		if slices.ContainsFunc(nodes, func(node *topf.Node) bool { return node.MachineStatus.Stage == runtime.MachineStageMaintenance }) {
			logger.Error("nodes in maintenance mode need their configuration first (topf apply)")
		}

		return errors.New("aborting due to errors with some nodes")
	}

	if opts.Stage {
		// a staged node keeps running
		opts.Drain = false
	}

	var clientset kubernetes.Interface

	if opts.Drain || opts.hasStageMetadata() {
		clientset, err = newK8sClientset(ctx, t)
		if err != nil {
			return err
		}
	}

	worklist, err := plan(ctx, clientset, logger, nodes, opts)
	if err != nil {
		return err
	}

	if len(worklist) == 0 {
		return nil
	}

	if opts.DryRun {
		return topf.ErrDryRunChangesDetected
	}

	if !opts.Stage {
		// fail early, before a node is changed
		if err := topf.ValidateProviders(t.Config(), opts.SkipStabilization, opts.SkipHealthcheckProvider); err != nil {
			return err
		}
	}

	toTaint := nodesToTaint(t, worklist, opts)

	// nodes that aren't upgraded, after an error or because the user skips them
	defer func() {
		if err := untaintNodes(ctx, clientset, toTaint); err != nil {
			logger.Warn("couldn't untaint all nodes, the next upgrade does it", "taint", pendingTaint.ToString(), "error", err)
		}
	}()

	if len(toTaint) > 0 {
		logger.Info("tainting the nodes to upgrade", "taint", pendingTaint.ToString(), "count", len(toTaint))
	}

	if err := taintNodes(ctx, clientset, toTaint); err != nil {
		return err
	}

	controlPlane, workers := nodepool.PartitionByRole(worklist)

	concurrency := opts.MaxParallel.Workers(nodes)
	rep := progress.NewReporter(logger, opts.ReporterMode, concurrency)

	// control-plane nodes are upgraded one at a time to preserve etcd quorum
	for _, node := range controlPlane {
		if err := upgradeNode(ctx, t, clientset, node, opts, progress.New(logger.With(node.Attrs()), rep, node.Node.Host)); err != nil {
			return err
		}
	}

	if len(workers) > 0 {
		logger.Info("upgrading worker nodes", "count", len(workers), "concurrency", concurrency)

		return nodepool.RunConcurrent(ctx, workers, concurrency,
			func(ctx context.Context, node *topf.Node, logger *slog.Logger) error {
				return upgradeNode(ctx, t, clientset, node, opts, progress.New(logger, rep, node.Node.Host))
			}, logger)
	}

	return nil
}

// nodesToTaint returns the Kubernetes names of the nodes, or nothing without
// opts.TaintPending or if the user declines.
func nodesToTaint(t topf.Topf, nodes []*topf.Node, opts Options) []string {
	if !opts.TaintPending {
		return nil
	}

	var names []string

	for _, node := range nodes {
		if name := node.KubernetesName(); name != "" {
			names = append(names, name)
		}
	}

	prompt := fmt.Sprintf("Do you want to taint %d nodes with %s until they are upgraded?", len(names), pendingTaint.ToString())
	if t.Confirm() && interactive.ConfirmPrompt(prompt) == 'n' {
		return nil
	}

	return names
}

// hasStageMetadata reports whether staged nodes get labels, annotations or taints.
func (o Options) hasStageMetadata() bool {
	return len(o.StageLabels) > 0 || len(o.StageAnnotations) > 0 || len(o.StageTaints) > 0
}

// plan returns the nodes that require an upgrade, and those whose last upgrade
// failed after the reboot.
func plan(ctx context.Context, clientset kubernetes.Interface, logger *slog.Logger, nodes []*topf.Node, opts Options) (worklist []*topf.Node, err error) {
	for _, node := range nodes {
		logger := logger.With(node.Attrs())

		outdated, err := needsUpgrade(node.RunningSchematic(), node.RunningVersion(), node.InstallerImageRef())
		if err != nil {
			return nil, fmt.Errorf("node %s: %w", node.Node.Host, err)
		}

		if outdated {
			logger.Info("upgrade required", "schematic", node.RunningSchematic(), "version", node.RunningVersion(), "installer", node.InstallerImageRef())

			worklist = append(worklist, node)

			continue
		}

		unfinished := false

		if opts.Drain && node.KubernetesName() != "" {
			unfinished, err = upgradeUnfinished(ctx, clientset, node.KubernetesName())
			if err != nil {
				return nil, fmt.Errorf("node %s: %w", node.Node.Host, err)
			}
		}

		if unfinished {
			logger.Info("already upgraded, but the last upgrade didn't finish")

			worklist = append(worklist, node)

			continue
		}

		logger.Info("no upgrade required")
	}

	return worklist, nil
}

// upgradeNode upgrades the node. If it already runs the new version, only the
// steps after the reboot are done.
func upgradeNode(ctx context.Context, t topf.Topf, clientset kubernetes.Interface, node *topf.Node, opts Options, p progress.Progress) error {
	outdated, err := needsUpgrade(node.RunningSchematic(), node.RunningVersion(), node.InstallerImageRef())
	if err != nil {
		return err
	}

	if t.Confirm() {
		prompt := fmt.Sprintf("Do you want to upgrade node %s with installer %s?", node.Node.Host, node.InstallerImageRef())
		if !outdated {
			prompt = fmt.Sprintf("The last upgrade of node %s didn't finish. Do you want to check and uncordon it?", node.Node.Host)
		}

		if interactive.ConfirmPrompt(prompt) == 'n' {
			p.Info("skipping upgrade")
			return nil
		}
	}

	nodeClient, err := node.Client(ctx)
	if err != nil {
		return err
	}
	defer nodeClient.Close()

	if node.KubernetesName() == "" && (opts.Drain || opts.hasStageMetadata()) {
		p.Info("not a Kubernetes node, not draining or labeling it")
	}

	if !outdated {
		return finishUpgrade(ctx, clientset, node, opts, p)
	}

	if err := install(ctx, nodeClient, node.InstallerImageRef(), p); err != nil {
		return err
	}

	if opts.Stage {
		if opts.hasStageMetadata() && node.KubernetesName() != "" {
			if err := setStageMetadata(ctx, clientset, node.KubernetesName(), opts, p); err != nil {
				return err
			}
		}

		p.Done("upgrade staged; node not rebooted — reboot manually to complete the upgrade")

		return nil
	}

	if opts.Drain && node.KubernetesName() != "" {
		if err := drainNode(ctx, clientset, node.KubernetesName(), opts, p); err != nil {
			p.Fail("draining node failed")

			return err
		}
	}

	p.Running(fmt.Sprintf("rebooting node (mode %s)", opts.RebootMode.String()))

	if err := nodeClient.Reboot(ctx, client.WithRebootMode(opts.RebootMode)); err != nil {
		p.Fail("reboot failed")

		return fmt.Errorf("reboot: %w", err)
	}

	if cerr := nodeClient.Close(); cerr != nil {
		t.Logger().Debug("closing per-node client after reboot", "error", cerr)
	}

	p.Running("reboot initiated")

	return finishUpgrade(ctx, clientset, node, opts, p)
}

// finishUpgrade waits until the rebooted node is stable, untaints and uncordons
// it if opts.Drain, and checks the health of the cluster.
func finishUpgrade(ctx context.Context, clientset kubernetes.Interface, node *topf.Node, opts Options, p progress.Progress) error {
	if opts.SkipStabilization {
		p.Warn("not waiting for the node to stabilize")
	} else if err := node.WaitUntilStable(ctx, p, opts.StabilizationDuration); err != nil {
		return err
	}

	if opts.Drain && node.KubernetesName() != "" {
		if err := uncordonNode(ctx, clientset, node.KubernetesName(), p); err != nil {
			return err
		}
	}

	if opts.SkipHealthcheckProvider {
		return nil
	}

	return node.RunHealthcheckProvider(p)
}

// install pulls the installer image and installs it. The node keeps running the
// old version until it is rebooted.
func install(ctx context.Context, c *client.Client, installerImage string, p progress.Progress) error {
	containerdInstance := systemContainerdInstance()

	p.Running("beginning to pull the installer image")

	imageName, err := pullInstallerImage(ctx, c, containerdInstance, installerImage, p)
	if err != nil {
		p.Fail("pulling installer image failed")

		return fmt.Errorf("pulling installer image: %w", err)
	}

	if err := runInstaller(ctx, c, containerdInstance, imageName, p); err != nil {
		p.Fail("running installer failed")

		return fmt.Errorf("running installer: %w", err)
	}

	return nil
}

func systemContainerdInstance() *common.ContainerdInstance {
	return &common.ContainerdInstance{
		Driver:    common.ContainerDriver_CRI,
		Namespace: common.ContainerdNamespace_NS_SYSTEM,
	}
}

// pullInstallerImage returns the name under which the node stores the image,
// e.g. repo@digest for repo:tag@digest.
func pullInstallerImage(ctx context.Context, c *client.Client, containerdInstance *common.ContainerdInstance, imageRef string, p progress.Progress) (string, error) {
	stream, err := c.ImageService().Pull(ctx, &machine.ImageServicePullRequest{
		Containerd: containerdInstance,
		ImageRef:   imageRef,
	})
	if err != nil {
		return "", err
	}

	for {
		resp, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return "", errors.New("image pull stream ended without confirmation")
		}

		if err != nil {
			return "", err
		}

		switch payload := resp.GetResponse().(type) {
		case *machine.ImageServicePullResponse_PullProgress:
			msg := payload.PullProgress.GetProgress().Fmt()
			if msg == "" {
				continue
			}

			p.Running(fmt.Sprintf("layer %s: %s", payload.PullProgress.GetLayerId(), msg))
		case *machine.ImageServicePullResponse_Name:
			p.Done("pulled installer image " + payload.Name)

			return payload.Name, nil
		}
	}
}

func runInstaller(ctx context.Context, c *client.Client, containerdInstance *common.ContainerdInstance, imageName string, p progress.Progress) error {
	stream, err := c.LifecycleService().Upgrade(ctx, &machine.LifecycleServiceUpgradeRequest{
		Containerd: containerdInstance,
		Source: &machine.InstallArtifactsSource{
			ImageName: imageName,
		},
	})
	if err != nil {
		return err
	}

	for {
		resp, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return errors.New("upgrade stream ended without exit code")
		}

		if err != nil {
			return err
		}

		installProgress := resp.GetProgress()
		if installProgress == nil {
			continue
		}

		switch update := installProgress.GetResponse().(type) {
		case *machine.LifecycleServiceInstallProgress_Message:
			p.Running(update.Message)
		case *machine.LifecycleServiceInstallProgress_ExitCode:
			if update.ExitCode != 0 {
				return fmt.Errorf("exit code %d", update.ExitCode)
			}

			p.Done("upgrade artifacts installed")

			return nil
		}
	}
}

// installerImagePattern matches <repository>:v<version>, optionally followed by a
// digest. Image factory repositories end with the schematic ID.
var installerImagePattern = regexp.MustCompile(`^(?:.+/)?(?:([0-9a-f]{64})|[^/:@]+):v?([^/:@]+)(?:@.+)?$`)

// extractSchematicAndVersion returns an empty schematic for custom images, which
// are not built by the image factory.
func extractSchematicAndVersion(image string) (schematic, version string, err error) {
	matches := installerImagePattern.FindStringSubmatch(image)
	if matches == nil {
		return "", "", fmt.Errorf("invalid installer image %q: expected <repository>:v<version>", image)
	}

	return matches[1], matches[2], nil
}

// needsUpgrade compares what a node runs with its installer image. For a custom
// image, whose schematic is unknown, only the version is compared.
func needsUpgrade(runningSchematic, runningVersion, installerImage string) (bool, error) {
	schematic, version, err := extractSchematicAndVersion(installerImage)
	if err != nil {
		return false, err
	}

	return runningVersion != version || (schematic != "" && runningSchematic != schematic), nil
}
