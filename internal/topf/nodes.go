// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package topf

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"

	"github.com/cosi-project/runtime/pkg/safe"
	"github.com/postfinance/topf/internal/tmpl"
	"github.com/postfinance/topf/pkg/config"
	"github.com/siderolabs/talos/cmd/talosctl/pkg/talos/nodedrain"
	"github.com/siderolabs/talos/pkg/machinery/cel"
	"github.com/siderolabs/talos/pkg/machinery/cel/celenv"
	talosconfig "github.com/siderolabs/talos/pkg/machinery/config"
	"github.com/siderolabs/talos/pkg/machinery/config/bundle"
	"github.com/siderolabs/talos/pkg/machinery/config/configpatcher"
	"github.com/siderolabs/talos/pkg/machinery/config/generate"
	runtimetypes "github.com/siderolabs/talos/pkg/machinery/config/types/runtime"
	"github.com/siderolabs/talos/pkg/machinery/resources/runtime"
	"go.yaml.in/yaml/v4"
)

const defaultInstallDisk string = "/dev/sda" // as defined in talos/gen/config.go

func installerImagePatch(image string, versionContract *talosconfig.VersionContract) (configpatcher.Patch, error) {
	var patchBytes []byte

	var err error

	if versionContract.UnattendedInstallConfig() {
		// we reuse the upstream default: https://github.com/siderolabs/talos/blob/v1.14.0/pkg/machinery/config/generate/init.go#L299-L314
		unattended := runtimetypes.NewUnattendedInstallConfigV1Alpha1()
		unattended.Installer.Image = image
		unattended.ProvisioningSpec.Wipe = new(false)

		expr, exprErr := cel.ParseBooleanExpression(fmt.Sprintf("disk.dev_path == %q", defaultInstallDisk), celenv.DiskLocator())
		if exprErr != nil {
			return nil, fmt.Errorf("failed to build install disk selector: %w", exprErr)
		}

		unattended.ProvisioningSpec.DiskSelector.Match = expr
		patchBytes, err = yaml.Marshal(unattended)
	} else {
		patchBytes, err = yaml.Marshal(map[string]any{
			"machine": map[string]any{
				"install": map[string]any{
					"image": image,
				},
			},
		})
	}

	if err != nil {
		return nil, err
	}

	return configpatcher.LoadPatch(patchBytes)
}

// collectNodeInfo queries a live node via COSI to populate MachineStatus,
// Schematic, TalosVersion and the Kubernetes name.
func (n *Node) collectNodeInfo(ctx context.Context) error {
	nodeClient, err := n.Client(ctx)
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}

	machineStatus, err := safe.StateGetResource(ctx, nodeClient.State(), runtime.NewMachineStatus())
	if err != nil {
		return fmt.Errorf("unable to get machine status: %w", err)
	}

	n.MachineStatus = *machineStatus.TypedSpec()

	extensions, err := safe.StateListAll[*runtime.ExtensionStatus](ctx, nodeClient.State())
	if err != nil {
		return fmt.Errorf("couldn't list extensions: %w", err)
	}

	// it's possible that the schematic extension is not present
	// in which case we have to assume the default one
	n.runtimeData.SchematicID = DefaultSchematic

	for extension := range extensions.All() {
		if extension.TypedSpec().Metadata.Name == "schematic" {
			n.runtimeData.SchematicID = extension.TypedSpec().Metadata.Version
		}
	}

	// Collect Talos version via COSI client because it is also available on maintenance mode
	versions, err := safe.StateListAll[*runtime.Version](ctx, nodeClient.State())
	if err != nil {
		return fmt.Errorf("couldn't list versions: %w", err)
	}

	for v := range versions.All() {
		if v.Metadata().Type() == runtime.VersionType {
			n.runtimeData.TalosVersion = strings.TrimPrefix(v.TypedSpec().Version, "v")
		}
	}

	n.kubernetesName, err = nodedrain.GetKubernetesNodeName(ctx, nodeClient)
	if err != nil {
		return fmt.Errorf("unable to get the Kubernetes node name: %w", err)
	}

	return nil
}

func (t *topf) generateNodeConfig(ctx context.Context, node *Node) error {
	t.Logger().With(node.Attrs()).Debug("generating configuration bundle")

	resolvedSchematic, err := t.resolveSchematic(ctx, node)
	if err != nil {
		return fmt.Errorf("failed to resolve schematic ID: %w", err)
	}

	node.resolvedSchematic = resolvedSchematic

	patches, err := t.patches.Load(t.templateContext(node))
	if err != nil {
		return fmt.Errorf("couldn't load patches: %w", err)
	}

	versionContract, err := talosconfig.ParseContractFromVersion(node.resolvedConfigVersion())
	if err != nil {
		return err
	}

	installPatch, err := installerImagePatch(node.InstallerImage(), versionContract)
	if err != nil {
		return fmt.Errorf("failed to build installer image patch: %w", err)
	}

	patches = append([]configpatcher.Patch{installPatch}, patches...)

	secretsBundle, err := t.Secrets()
	if err != nil {
		return fmt.Errorf("failed to get secrets bundle: %w", err)
	}

	configBundleOpts := []bundle.Option{
		bundle.WithInputOptions(
			&bundle.InputOptions{
				ClusterName: t.Config().ClusterName,
				Endpoint:    t.Config().ClusterEndpoint.String(),
				KubeVersion: strings.TrimPrefix(t.Config().KubernetesVersion, "v"),
				GenOptions: []generate.Option{
					generate.WithSecretsBundle(secretsBundle),
					generate.WithVersionContract(versionContract),
				},
			},
		),
		bundle.WithVerbose(false), // prevent printing "generating PKI and tokens"
	}

	switch node.Node.Role {
	case config.RoleControlPlane:
		configBundleOpts = append(configBundleOpts, bundle.WithPatchControlPlane(patches))
	case config.RoleWorker:
		configBundleOpts = append(configBundleOpts, bundle.WithPatchWorker(patches))
	}

	configBundle, err := bundle.NewBundle(configBundleOpts...)
	if err != nil {
		return err
	}

	node.ConfigBundle = configBundle

	return nil
}

// MatchesNodesFilter reports whether host matches the nodes-filter regex.
func (t *topf) MatchesNodesFilter(host string) bool {
	return t.nodesFilter.MatchString(host)
}

// filterNodes returns the configured nodes that match the nodes-filter regex.
func (t *topf) filterNodes() []*Node {
	cfg := t.Config()

	nodes := make([]*Node, 0, len(cfg.Nodes))

	for i := range cfg.Nodes {
		nodeCfg := &cfg.Nodes[i]

		if !t.MatchesNodesFilter(nodeCfg.Host) {
			continue
		}

		nodes = append(nodes, &Node{Node: nodeCfg, t: t})
	}

	return nodes
}

// FilteredNodes gathers information about each configured node matching the
// nodes-filter regex. Per-node errors are recorded in Node.Error.
func (t *topf) FilteredNodes(ctx context.Context) ([]*Node, error) {
	nodes := t.filterNodes()

	var wg sync.WaitGroup

	for _, node := range nodes {
		wg.Add(1)

		go func(node *Node) {
			defer wg.Done()

			t.Logger().With(node.Attrs()).Debug("collecting data")

			if err := node.collectNodeInfo(ctx); err != nil {
				node.Error = err
				return
			}

			if err := t.generateNodeConfig(ctx, node); err != nil {
				node.Error = err
			}
		}(node)
	}

	wg.Wait()

	return nodes, nil
}

// HealthyNodes returns the nodes without an error that are ready and in one of
// the given stages. It logs what is wrong with the other nodes.
func HealthyNodes(logger *slog.Logger, nodes []*Node, allowNotReady bool, stages ...runtime.MachineStage) []*Node {
	var healthy []*Node

	for _, node := range nodes {
		logger := logger.With(node.Attrs())

		if node.Error != nil {
			logger.Error("node failed the pre-flight checks", "error", node.Error)
			continue
		}

		status := node.MachineStatus.Status

		readyOK := status.Ready || allowNotReady
		if !readyOK {
			logger.Error("node not ready", "unmet conditions", status.UnmetConditions)
		}

		stageOK := slices.Contains(stages, node.MachineStatus.Stage)
		if !stageOK {
			logger.Error("node in unprocessable stage", "stage", node.MachineStatus.Stage.String())
		}

		if readyOK && stageOK {
			healthy = append(healthy, node)
		}
	}

	return healthy
}

// templateContext returns the template data for node from its current state.
func (t *topf) templateContext(node *Node) *tmpl.Context {
	return &tmpl.Context{
		TopfConfig: t.Config(),
		Node: tmpl.Node{
			Node:                  *node.Node,
			ResolvedSchematicID:   node.resolvedSchematic,
			ResolvedConfigVersion: node.resolvedConfigVersion(),
			RuntimeData:           node.runtimeData,
		},
	}
}

// resolveSchematic returns the effective schematic ID of node (node -> cluster -> default)
// with @-references resolved.
func (t *topf) resolveSchematic(ctx context.Context, node *Node) (string, error) {
	cfg := t.Config()
	factory := cmp.Or(node.Node.Factory, cfg.Factory, DefaultFactory)
	id := cmp.Or(node.Node.SchematicID, cfg.SchematicID, DefaultSchematic)

	return t.resolver.Resolve(ctx, factory, id, t.templateContext(node))
}
