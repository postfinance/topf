// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

// Package upgrade contains the logic to upgrade Talos OS on cluster nodes
package upgrade

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/cosi-project/runtime/pkg/safe"
	"github.com/cosi-project/runtime/pkg/state"
	"github.com/postfinance/topf/internal/interactive"
	"github.com/postfinance/topf/internal/nodepool"
	"github.com/postfinance/topf/internal/progress"
	"github.com/postfinance/topf/internal/topf"
	"github.com/siderolabs/go-kubernetes/kubernetes/nodedrain"
	taloskubeclient "github.com/siderolabs/talos/cmd/talosctl/pkg/talos/kubeclient"
	talosnodedrain "github.com/siderolabs/talos/cmd/talosctl/pkg/talos/nodedrain"
	"github.com/siderolabs/talos/pkg/machinery/api/common"
	"github.com/siderolabs/talos/pkg/machinery/api/machine"
	"github.com/siderolabs/talos/pkg/machinery/client"
	"github.com/siderolabs/talos/pkg/machinery/constants"
	"github.com/siderolabs/talos/pkg/machinery/resources/k8s"
	"github.com/siderolabs/talos/pkg/machinery/resources/runtime"
	"github.com/siderolabs/talos/pkg/reporter"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/util/retry"
	"k8s.io/kubectl/pkg/drain"

	"github.com/blang/semver/v4"
)

// Options contains the options for the upgrade execution
type Options struct {
	// Only show what upgrades would be performed without actually upgrading
	DryRun bool

	// RebootMode controls how the node is rebooted after the upgrade.
	RebootMode machine.RebootRequest_Mode

	// Force skips the etcd health check of the legacy MachineService.Upgrade
	// RPC (Talos < 1.13). Has no effect on Talos >= 1.13.
	Force bool

	// AllowNotReady allows upgrading nodes that are not ready (have unmet conditions).
	AllowNotReady bool

	// Drain controls whether the Kubernetes node is cordoned and drained
	// before the reboot and uncordoned after the node becomes Ready again.
	Drain bool

	// DrainTimeout is the maximum time to wait for pod evictions to complete.
	DrainTimeout time.Duration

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

	// StageLabels are Kubernetes node labels (key=value) applied after
	// staging. Requires Stage.
	StageLabels []string

	// StageAnnotations are Kubernetes node annotations (key=value) applied
	// after staging. Requires Stage.
	StageAnnotations []string

	// StageTaints are Kubernetes node taints (key=value:Effect) applied
	// after staging. Requires Stage.
	StageTaints []string

	// stagePatch is the pre-parsed node patch (labels + annotations + taints), built
	// once in validateOptions. Zero-valued if no labels/annotations/taints are set.
	stagePatch corev1.Node

	// MaxParallel controls how many worker nodes are upgraded concurrently.
	// Control-plane nodes are always upgraded one at a time.
	MaxParallel nodepool.MaxParallel

	// ReporterMode controls per-node progress rendering (reporter vs slog).
	ReporterMode reporter.OutputMode

	// PendingTaints are Kubernetes node taints (key=value:Effect) applied
	// at the beginning for all target nodes and removed after upgrade.
	PendingTaints []string

	// pendingTaints are the pre-parsed Taints to apply to all nodes before an upgrade.
	pendingTaints []corev1.Taint
}

// Execute performs the Talos OS upgrades for all nodes in the cluster
func Execute(ctx context.Context, t topf.Topf, opts Options) (err error) {
	logger := t.Logger().With("command", "upgrade")

	if err := validateOptions(&opts); err != nil {
		return err
	}

	nodes, err := t.FilteredNodes(ctx)
	if err != nil {
		return err
	}

	if t.Confirm() && !opts.DryRun && opts.MaxParallel.Workers(nodes) > 1 {
		return errors.New("--max-parallel > 1 requires --confirm=false: interactive prompts cannot be answered during concurrent upgrades")
	}

	if err := preChecks(logger, nodes, opts); err != nil {
		return err
	}

	worklist, err := plan(logger, nodes, opts)
	if err != nil {
		return err
	}

	if opts.DryRun {
		if len(worklist) > 0 {
			return topf.ErrDryRunChangesDetected
		}

		return nil
	}

	controlPlane, workers := nodepool.PartitionByRole(worklist)

	concurrency := opts.MaxParallel.Workers(nodes)
	rep := progress.NewReporter(opts.ReporterMode, concurrency)

	if len(opts.pendingTaints) > 0 {
		nodeNames := make([]string, len(worklist))
		for idx, node := range worklist {
			kNN, err := kubernetesNodeName(ctx, node)
			if err != nil {
				return err
			}

			nodeNames[idx] = kNN
		}

		p := progress.New(logger, rep, "")

		defer func() {
			if cleanupErr := modifyTaints(ctx, t, p, nodeNames, nil, opts.pendingTaints); cleanupErr != nil {
				err = errors.Join(err, fmt.Errorf("removing pending taints: %w", cleanupErr))
			}
		}()

		err = modifyTaints(ctx, t, p, nodeNames, opts.pendingTaints, nil)
		if err != nil {
			return err
		}
	}

	// control-plane nodes are upgraded one at a time to preserve etcd quorum
	for _, node := range controlPlane {
		if err := upgradeNode(ctx, t, node, opts, progress.New(logger.With(node.Attrs()), rep, node.Node.Host)); err != nil {
			return err
		}
	}

	if len(workers) > 0 {
		logger.Info("upgrading worker nodes", "count", len(workers), "concurrency", concurrency)

		return nodepool.RunConcurrent(ctx, workers, concurrency,
			func(ctx context.Context, node *topf.Node, logger *slog.Logger) error {
				return upgradeNode(ctx, t, node, opts, progress.New(logger, rep, node.Node.Host))
			}, logger)
	}

	return nil
}

// kubernetesNodeName returns the actual Kubernetes node name for the topf node
func kubernetesNodeName(ctx context.Context, node *topf.Node) (string, error) {
	nodeClient, err := node.Client(ctx)
	if err != nil {
		return "", err
	}
	defer nodeClient.Close()

	nN, err := talosnodedrain.GetKubernetesNodeName(ctx, nodeClient)
	if err != nil {
		return "", err
	}

	if nN == "" {
		return "", fmt.Errorf("can't resolve Kubernetes hostname for: %s", node.Node.Host)
	}

	return nN, nil
}

func validateOptions(opts *Options) error {
	if opts.Stage && len(opts.PendingTaints) > 0 {
		return errors.New("--pending-taint cannot be combined with --stage")
	}

	pendingTaints, err := parseTaints(opts.PendingTaints)
	if err != nil {
		return err
	}

	opts.pendingTaints = pendingTaints

	for _, taint := range opts.pendingTaints {
		if taint.Effect != corev1.TaintEffectPreferNoSchedule {
			return fmt.Errorf("invalid --pending-taint effect %q: only %s is allowed", taint.Effect, corev1.TaintEffectPreferNoSchedule)
		}
	}

	if !opts.Stage {
		if len(opts.StageLabels) > 0 || len(opts.StageAnnotations) > 0 || len(opts.StageTaints) > 0 {
			return errors.New("--stage-label, --stage-annotation, and --stage-taint require --stage")
		}

		return nil
	}

	if len(opts.StageLabels) == 0 && len(opts.StageAnnotations) == 0 && len(opts.StageTaints) == 0 {
		return nil
	}

	stagePatch := corev1.Node{
		ObjectMeta: metav1.ObjectMeta{
			Labels:      map[string]string{},
			Annotations: map[string]string{},
		},
	}

	for _, l := range opts.StageLabels {
		k, v, ok := strings.Cut(l, "=")
		if !ok || k == "" {
			return fmt.Errorf("invalid label %q: expected key=value", l)
		}

		stagePatch.Labels[k] = v
	}

	for _, a := range opts.StageAnnotations {
		k, v, ok := strings.Cut(a, "=")
		if !ok || k == "" {
			return fmt.Errorf("invalid annotation %q: expected key=value", a)
		}

		stagePatch.Annotations[k] = v
	}

	taints, err := parseTaints(opts.StageTaints)
	if err != nil {
		return err
	}

	stagePatch.Spec.Taints = taints
	opts.stagePatch = stagePatch

	return nil
}

// parseTaints extracts taints from string slices
func parseTaints(taintStrings []string) ([]corev1.Taint, error) {
	taints := make([]corev1.Taint, len(taintStrings))
	for i, tw := range taintStrings {
		kv, effect, ok := strings.Cut(tw, ":")
		if !ok || effect == "" {
			return nil, fmt.Errorf("invalid taint %q: expected key[=value]:Effect", tw)
		}

		k, v := kv, ""
		if before, after, ok := strings.Cut(kv, "="); ok {
			k, v = before, after
		}

		if k == "" {
			return nil, fmt.Errorf("invalid taint %q: expected key[=value]:Effect", tw)
		}

		taints[i] = corev1.Taint{
			Key:    k,
			Value:  v,
			Effect: corev1.TaintEffect(effect),
		}
	}

	return taints, nil
}

// modifyTaints adds or removes specified taints to nodeNames. It'll reread the node if there's a conflict on apply.
func modifyTaints(ctx context.Context, t topf.Topf, p progress.Progress, nodeNames []string, addTaints []corev1.Taint, removeTaints []corev1.Taint) error {
	clientset, err := newK8sClientset(ctx, t, p)
	if err != nil {
		return fmt.Errorf("creating kubernetes client for modifying taints: %w", err)
	}

	dropTaints := slices.Concat(removeTaints, addTaints)

	var errs []error

	for _, nodeName := range nodeNames {
		if err := retry.RetryOnConflict(retry.DefaultBackoff, func() error {
			// we first get current taints and add ours because Kubernetes handles taints as a whole list so we can't patch in selective taints
			currentNodeData, err := clientset.CoreV1().Nodes().Get(ctx, nodeName, metav1.GetOptions{})
			if err != nil {
				return fmt.Errorf("can't get current node data: %w", err)
			}

			var cleanedTaints []corev1.Taint

			for _, taint := range currentNodeData.Spec.Taints {
				remove := slices.ContainsFunc(dropTaints, func(r corev1.Taint) bool {
					return taint.MatchTaint(&r)
				})
				if !remove {
					cleanedTaints = append(cleanedTaints, taint)
				}
			}

			cleanedTaints = append(cleanedTaints, addTaints...)
			currentNodeData.Spec.Taints = cleanedTaints

			_, err = clientset.CoreV1().Nodes().Update(ctx, currentNodeData, metav1.UpdateOptions{})
			if err != nil {
				return fmt.Errorf("can't update taints on node: %w", err)
			}

			return nil
		}); err != nil {
			errs = append(errs, fmt.Errorf("error modifying taints on node %q: %w", nodeName, err))
		}
	}

	return errors.Join(errs...)
}

// preChecks verifies that every node is reachable, in a processable stage
// (maintenance is not processable for upgrades), and ready, reporting all
// problems at once. The readiness check is skipped when opts.AllowNotReady.
func preChecks(logger *slog.Logger, nodes []*topf.Node, opts Options) error {
	abort := false

	for _, node := range nodes {
		logger := logger.With(node.Attrs())

		if node.Error != nil {
			logger.Error("node pre-checks", "error", node.Error)

			abort = true

			continue
		}

		if !opts.AllowNotReady && !node.MachineStatus.Status.Ready {
			logger.Error("node not ready", "unmet conditions", node.MachineStatus.Status.UnmetConditions)

			abort = true
		}

		st := node.MachineStatus.Stage
		switch {
		case st == runtime.MachineStageMaintenance:
			logger.Error("node is in maintenance mode; apply its configuration first (topf apply), then upgrade")

			abort = true
		case !slices.Contains([]runtime.MachineStage{runtime.MachineStageRunning, runtime.MachineStageBooting}, st):
			logger.Error("node in unprocessable stage", "stage", st.String())

			abort = true
		}
	}

	if abort {
		return errors.New("aborting due to errors with some nodes")
	}

	return nil
}

// plan determines which nodes require an upgrade
func plan(logger *slog.Logger, nodes []*topf.Node, opts Options) (worklist []*topf.Node, err error) {
	for _, node := range nodes {
		logger := logger.With(node.Attrs())

		installerImage := node.InstallerImageRef()

		schematic, talosVersion, err := extractSchematicAndVersion(installerImage)
		if err != nil {
			return nil, fmt.Errorf("couldn't extract schematic and version from installer image '%s': %w", installerImage, err)
		}

		if !needsUpgrade(node.RunningSchematic(), node.RunningVersion(), schematic, talosVersion) {
			logger.Info("no upgrade required")
			continue
		}

		logger.Info("upgrade required",
			"schematic_actual", node.RunningSchematic(),
			"schematic_desired", schematic,
			"version_actual", node.RunningVersion(),
			"version_desired", talosVersion,
			"installer", installerImage)

		if opts.Stage && !supportsLifecycleUpgrade(node.RunningVersion()) {
			return nil, fmt.Errorf("node %s runs Talos %s: --stage requires Talos >= 1.13", node.Node.Host, node.RunningVersion())
		}

		worklist = append(worklist, node)
	}

	return worklist, nil
}

func upgradeNode(ctx context.Context, t topf.Topf, node *topf.Node, opts Options, p progress.Progress) error {
	if t.Confirm() {
		prompt := fmt.Sprintf("Do you want to upgrade node %s with installer %s?", node.Node.Host, node.InstallerImageRef())

		if interactive.ConfirmPrompt(prompt) == 'n' {
			p.Info("skipping upgrade")
			return nil
		}
	}

	if supportsLifecycleUpgrade(node.RunningVersion()) {
		if err := upgradeNodeLifecycle(ctx, t, node, opts, p); err != nil {
			return err
		}
	} else {
		p.Info("node running Talos < 1.13, using legacy upgrade RPC", "running_version", node.RunningVersion())

		if err := upgradeNodeLegacy(ctx, node, opts, p); err != nil {
			return err
		}
	}

	// a staged node still runs the old version
	if opts.Stage {
		return nil
	}

	if !opts.SkipHealthcheckProvider {
		if err := node.Healthcheck(p); err != nil {
			return err
		}
	}

	if len(opts.pendingTaints) == 0 {
		return nil
	}

	nodeName, err := kubernetesNodeName(ctx, node)
	if err != nil {
		return err
	}

	return modifyTaints(ctx, t, p, []string{nodeName}, nil, opts.pendingTaints)
}

func supportsLifecycleUpgrade(runningVersion string) bool {
	if runningVersion == "" {
		return true
	}

	v, err := semver.ParseTolerant(runningVersion)
	if err != nil {
		return true
	}

	return v.GTE(semver.MustParse("1.13.0"))
}

func upgradeNodeLifecycle(ctx context.Context, t topf.Topf, node *topf.Node, opts Options, p progress.Progress) error {
	installerImage := node.InstallerImageRef()

	nodeClient, err := node.Client(ctx)
	if err != nil {
		return err
	}
	defer nodeClient.Close()

	if opts.Drain {
		kubelet, err := hasKubelet(ctx, nodeClient.State())
		if err != nil {
			return err
		}

		if !kubelet {
			p.Info("node has no kubelet, skipping drain")

			opts.Drain = false
		}
	}

	k8sNodeName := ""

	if opts.Drain || (opts.Stage && hasStagePatch(opts.stagePatch)) {
		k8sNodeName, err = talosnodedrain.GetKubernetesNodeName(ctx, nodeClient)
		if err != nil {
			return fmt.Errorf("resolving kubernetes node name: %w", err)
		}
	}

	containerdInstance := systemContainerdInstance()

	p.Running("beginning to pull the installer image")

	if err := pullInstallerImage(ctx, nodeClient, containerdInstance, installerImage, p); err != nil {
		p.Fail("pulling installer image failed")

		return fmt.Errorf("pulling installer image: %w", err)
	}

	if err := runUpgrade(ctx, nodeClient, containerdInstance, installerImage, p); err != nil {
		p.Fail("upgrade failed")

		return fmt.Errorf("upgrade: %w", err)
	}

	if opts.Stage {
		if hasStagePatch(opts.stagePatch) {
			if err := applyStagePatch(ctx, t, k8sNodeName, opts.stagePatch, p); err != nil {
				return err
			}
		}

		p.Done("upgrade staged; node not rebooted — reboot manually to complete the upgrade")

		return nil
	}

	if opts.Drain {
		if err := drainNode(ctx, t, opts, k8sNodeName, p); err != nil {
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
		p.Debug("closing per-node client after reboot", "error", cerr)
	}

	p.Running("reboot initiated")

	if err = stabilize(ctx, node, opts, p); err != nil {
		return err
	}

	if opts.Drain {
		if err := uncordonNode(ctx, t, k8sNodeName, p); err != nil {
			return err
		}
	}

	return nil
}

//nolint:staticcheck // the non-deprecated replacement (LifecycleClient.Upgrade) requires Talos >= 1.13
func upgradeNodeLegacy(ctx context.Context, node *topf.Node, opts Options, p progress.Progress) error {
	installerImage := node.InstallerImageRef()

	nodeClient, err := node.Client(ctx)
	if err != nil {
		return err
	}
	defer nodeClient.Close()

	p.Info("issuing legacy upgrade", "installer", installerImage, "force", opts.Force)

	_, err = nodeClient.MachineService().Upgrade(ctx, &machine.UpgradeRequest{
		Image:      installerImage,
		Preserve:   true, // talos default since v1.8+
		Force:      opts.Force,
		RebootMode: toLegacyRebootMode(opts.RebootMode),
	})
	if err != nil {
		p.Fail("legacy upgrade failed")

		return fmt.Errorf("legacy upgrade: %w", err)
	}

	p.Running("upgrade initiated")

	if err = stabilize(ctx, node, opts, p); err != nil {
		return err
	}

	return nil
}

func toLegacyRebootMode(mode machine.RebootRequest_Mode) machine.UpgradeRequest_RebootMode {
	switch mode {
	case machine.RebootRequest_POWERCYCLE:
		return machine.UpgradeRequest_POWERCYCLE
	default:
		return machine.UpgradeRequest_DEFAULT
	}
}

func newK8sClientset(ctx context.Context, t topf.Topf, p progress.Progress) (kubernetes.Interface, error) {
	cpClient, err := t.ControlPlaneClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("creating control-plane client: %w", err)
	}

	clientset, err := taloskubeclient.FromTalosClient(ctx, cpClient)

	if cerr := cpClient.Close(); cerr != nil {
		p.Debug("closing control-plane client", "error", cerr)
	}

	if err != nil {
		return nil, fmt.Errorf("creating kubernetes client: %w", err)
	}

	return clientset, nil
}

// hasKubelet reports whether the node runs a kubelet. Talos creates the
// KubeletConfig resource only if Kubernetes is configured on the node.
func hasKubelet(ctx context.Context, st state.State) (bool, error) {
	_, err := safe.StateGetByID[*k8s.KubeletConfig](ctx, st, k8s.KubeletID)
	if state.IsNotFoundError(err) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("getting kubelet config: %w", err)
	}

	return true, nil
}

func drainNode(ctx context.Context, t topf.Topf, opts Options, k8sNodeName string, p progress.Progress) error {
	clientset, err := newK8sClientset(ctx, t, p)
	if err != nil {
		return fmt.Errorf("creating kubernetes client for drain: %w", err)
	}

	p.Running("draining kubernetes node")

	drainCtx, cancel := context.WithTimeout(ctx, opts.DrainTimeout)
	defer cancel()

	if err := cordonNode(drainCtx, clientset, k8sNodeName, p); err != nil {
		return err
	}

	gracefulErr := drainPods(drainCtx, clientset, k8sNodeName, opts.DrainTimeout, false, p)
	if gracefulErr == nil {
		p.Done("kubernetes node drained")

		return nil
	}

	if !opts.DeleteIfEvictionFails {
		return fmt.Errorf("draining node: %w", gracefulErr)
	}

	p.Warn("graceful drain failed, retrying with forced pod deletion", "k8s_node", k8sNodeName, "error", gracefulErr)

	forcedErr := drainPods(ctx, clientset, k8sNodeName, opts.DrainTimeout, true, p)
	if forcedErr != nil {
		return fmt.Errorf("draining node: %w", errors.Join(gracefulErr, forcedErr))
	}

	p.Done("kubernetes node drained (forced)")

	return nil
}

func uncordonNode(ctx context.Context, t topf.Topf, k8sNodeName string, p progress.Progress) error {
	clientset, err := newK8sClientset(ctx, t, p)
	if err != nil {
		return fmt.Errorf("creating kubernetes client for uncordon: %w", err)
	}

	report := func(u reporter.Update) {
		p.Running("uncordon: " + u.Message)
	}

	if err := talosnodedrain.Uncordon(ctx, clientset, k8sNodeName, report); err != nil {
		p.Fail("uncordoning node failed")

		return fmt.Errorf("uncordoning node: %w", err)
	}

	p.Done("kubernetes node uncordoned")

	return nil
}

// cordonNode sets the annotation that talosnodedrain.Uncordon requires, so that
// a node cordoned by someone else stays cordoned.
func cordonNode(ctx context.Context, clientset kubernetes.Interface, nodeName string, p progress.Progress) error {
	p.Running("cordoning kubernetes node")

	if err := nodedrain.Cordon(ctx, clientset, nodeName, constants.AnnotationClientCordonedKey); err != nil {
		return fmt.Errorf("cordoning node %q: %w", nodeName, err)
	}

	p.Running("kubernetes node cordoned")

	return nil
}

func drainPods(ctx context.Context, clientset kubernetes.Interface, nodeName string, timeout time.Duration, deleteIfEvictionFails bool, p progress.Progress) error {
	drainCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	action := "evicting"
	if deleteIfEvictionFails {
		action = "deleting"
	}

	var announced sync.Map

	drainer := &drain.Helper{
		Ctx:                 drainCtx,
		Client:              clientset,
		Force:               true,
		GracePeriodSeconds:  -1,
		IgnoreAllDaemonSets: true,
		DeleteEmptyDirData:  true,
		DisableEviction:     deleteIfEvictionFails,
		Timeout:             timeout,
		Out:                 io.Discard,
		ErrOut:              io.Discard,
		OnPodDeletionOrEvictionStarted: func(pod *corev1.Pod, usingEviction bool) {
			key := pod.Namespace + "/" + pod.Name
			if _, dup := announced.LoadOrStore(key, struct{}{}); dup {
				return
			}

			verb := "deleting"
			if usingEviction {
				verb = "evicting"
			}

			p.Running(fmt.Sprintf("%s pod %s/%s", verb, pod.Namespace, pod.Name))
		},
		OnPodDeletionOrEvictionFinished: func(pod *corev1.Pod, _ bool, err error) {
			announced.Delete(pod.Namespace + "/" + pod.Name)

			if err != nil {
				p.Warn("drain", "k8s_node", nodeName, "message", fmt.Sprintf("failed to %s pod %s/%s: %v", action, pod.Namespace, pod.Name, err))

				return
			}

			p.Running(fmt.Sprintf("%s pod %s/%s", action, pod.Namespace, pod.Name))
		},
	}

	if err := drain.RunNodeDrain(drainer, nodeName); err != nil {
		return fmt.Errorf("draining node %q: %w", nodeName, err)
	}

	return nil
}

func hasStagePatch(p corev1.Node) bool {
	return len(p.Labels) > 0 || len(p.Annotations) > 0 || len(p.Spec.Taints) > 0
}

func applyStagePatch(ctx context.Context, t topf.Topf, nodeName string, patch corev1.Node, p progress.Progress) error {
	clientset, err := newK8sClientset(ctx, t, p)
	if err != nil {
		return fmt.Errorf("creating kubernetes client for staging: %w", err)
	}

	patchData, err := json.Marshal(patch)
	if err != nil {
		return fmt.Errorf("marshaling node patch: %w", err)
	}

	p.Running("applying node patch")

	if _, err := clientset.CoreV1().Nodes().Patch(ctx, nodeName, types.StrategicMergePatchType, patchData, metav1.PatchOptions{}); err != nil {
		return fmt.Errorf("patching node %q: %w", nodeName, err)
	}

	return nil
}

func systemContainerdInstance() *common.ContainerdInstance {
	return &common.ContainerdInstance{
		Driver:    common.ContainerDriver_CRI,
		Namespace: common.ContainerdNamespace_NS_SYSTEM,
	}
}

func pullInstallerImage(ctx context.Context, c *client.Client, containerdInstance *common.ContainerdInstance, imageRef string, p progress.Progress) error {
	stream, err := c.ImageService().Pull(ctx, &machine.ImageServicePullRequest{
		Containerd: containerdInstance,
		ImageRef:   imageRef,
	})
	if err != nil {
		return err
	}

	for {
		resp, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return errors.New("image pull stream ended without confirmation")
		}

		if err != nil {
			return err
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

			return nil
		}
	}
}

func runUpgrade(ctx context.Context, c *client.Client, containerdInstance *common.ContainerdInstance, imageRef string, p progress.Progress) error {
	stream, err := c.LifecycleService().Upgrade(ctx, &machine.LifecycleServiceUpgradeRequest{
		Containerd: containerdInstance,
		Source: &machine.InstallArtifactsSource{
			ImageName: imageRef,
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

		progress := resp.GetProgress()
		if progress == nil {
			continue
		}

		switch update := progress.GetResponse().(type) {
		case *machine.LifecycleServiceInstallProgress_Message:
			p.Running(update.Message)
		case *machine.LifecycleServiceInstallProgress_ExitCode:
			if update.ExitCode != 0 {
				return fmt.Errorf("upgrade failed with exit code %d", update.ExitCode)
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
		return "", "", errors.New("invalid format: expected <repository>:v<version>")
	}

	return matches[1], matches[2], nil
}

// needsUpgrade compares what a node runs with its installer image. For a custom
// image, whose schematic is unknown (empty), only the version is compared.
func needsUpgrade(runningSchematic, runningVersion, schematic, version string) bool {
	return runningVersion != version || (schematic != "" && runningSchematic != schematic)
}

// stabilize waits until the node is stable after its reboot, unless
// opts.SkipStabilization.
func stabilize(ctx context.Context, node *topf.Node, opts Options, p progress.Progress) error {
	if opts.SkipStabilization {
		p.Warn("not waiting for the node to stabilize")

		return nil
	}

	if err := node.Stabilize(ctx, p, opts.StabilizationDuration); err != nil {
		p.Fail("node didn't stabilize")

		return fmt.Errorf("node didn't stabilize: %w", err)
	}

	p.Done("node stable")

	return nil
}
