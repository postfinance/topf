// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package topf

import (
	"cmp"
	"fmt"
	"log/slog"
	"strings"

	"github.com/postfinance/topf/internal/tmpl"
	"github.com/postfinance/topf/pkg/config"
	"github.com/siderolabs/talos/pkg/images"
	talosconfig "github.com/siderolabs/talos/pkg/machinery/config"
	"github.com/siderolabs/talos/pkg/machinery/config/bundle"
	"github.com/siderolabs/talos/pkg/machinery/constants"
	"github.com/siderolabs/talos/pkg/machinery/gendata"
	"github.com/siderolabs/talos/pkg/machinery/resources/runtime"
	"github.com/siderolabs/talos/pkg/machinery/version"
)

var (
	// DefaultSchematic is the schematic used by Talos when no extensions are configured
	DefaultSchematic = images.DefaultInstallerImageSchematic //nolint:gochecknoglobals // exported read-only default sourced from talos, treated as constant
	// DefaultFactory is the default Talos image factory address
	DefaultFactory = gendata.ImageFactory //nolint:gochecknoglobals // exported read-only default sourced from talos, treated as constant
	// DefaultPlatform is the default Talos platform identifier
	DefaultPlatform = constants.PlatformMetal //nolint:gochecknoglobals // exported read-only default sourced from talos, treated as constant
)

// Node contains runtime state information about a Talos node
// wrapping the configured Node from Topf config
type Node struct {
	t    Topf
	Node *config.Node

	MachineStatus     runtime.MachineStatusSpec
	runtimeData       tmpl.RuntimeData
	resolvedSchematic string
	kubernetesName    string
	ConfigBundle      *bundle.Bundle `yaml:"-"`
	Error             error          `yaml:",omitempty"`
}

// resolvedTalosVersion returns the configured Talos version (node -> cluster ->
// bundled), without v prefix.
func (n *Node) resolvedTalosVersion() string {
	return strings.TrimPrefix(cmp.Or(n.Node.TalosVersion, n.t.Config().TalosVersion, version.Tag), "v")
}

// resolvedConfigVersion returns the Talos version whose config format is
// generated (configVersion of node -> cluster -> running version ->
// resolvedTalosVersion), without v prefix.
func (n *Node) resolvedConfigVersion() string {
	return strings.TrimPrefix(cmp.Or(n.Node.ConfigVersion, n.t.Config().ConfigVersion, n.runtimeData.TalosVersion, n.resolvedTalosVersion()), "v")
}

// RunningVersion returns the Talos version reported by the live node.
// Empty if collectNodeInfo has not been called.
func (n *Node) RunningVersion() string {
	return n.runtimeData.TalosVersion
}

// RunningSchematic returns the schematic ID reported by the live node.
// Empty if collectNodeInfo has not been called.
func (n *Node) RunningSchematic() string {
	return n.runtimeData.SchematicID
}

// KubernetesName returns the name of the node in Kubernetes. Empty for a node
// without Kubernetes, or if collectNodeInfo has not been called.
func (n *Node) KubernetesName() string {
	return n.kubernetesName
}

// ResolvedSchematic returns the schematic ID after @-prefixed references
// have been expanded. Empty if generateNodeConfig has not been called.
func (n *Node) ResolvedSchematic() string {
	return n.resolvedSchematic
}

// InstallerImage returns the fully resolved installer image for this node.
// The schematic ID is the resolved value (after @-prefixed references have been expanded).
// Factory, platform, talosVersion, and secureboot resolve per node -> cluster config -> default.
func (n *Node) InstallerImage() string {
	cfg := n.t.Config()
	factory := cmp.Or(n.Node.Factory, cfg.Factory, DefaultFactory)
	platform := cmp.Or(n.Node.Platform, cfg.Platform, DefaultPlatform)
	schematic := cmp.Or(n.resolvedSchematic, DefaultSchematic)

	installer := platform + "-installer"
	if n.Node.SecureBootEnabled(cfg.SecureBoot) {
		installer += "-secureboot"
	}

	return fmt.Sprintf("%s/%s/%s:v%s", factory, installer, schematic, n.resolvedTalosVersion())
}

// MarshalYAML implements custom YAML marshalling for topf nodes -o yaml. The
// keys are camelCase like the node fields; the running* keys hold what the
// node reports, as opposed to the configured node.talosVersion/schematicId.
func (n *Node) MarshalYAML() (any, error) {
	aux := &struct {
		Node                *config.Node              `yaml:"node"`
		MachineStatus       runtime.MachineStatusSpec `yaml:"machineStatus"`
		RunningSchematicID  string                    `yaml:"runningSchematicId"`
		RunningTalosVersion string                    `yaml:"runningTalosVersion"`
		Error               string                    `yaml:"error,omitempty"`
	}{
		Node:                n.Node,
		MachineStatus:       n.MachineStatus,
		RunningSchematicID:  n.runtimeData.SchematicID,
		RunningTalosVersion: n.runtimeData.TalosVersion,
	}

	if n.Error != nil {
		aux.Error = n.Error.Error()
	}

	return aux, nil
}

// Attrs returns a key/value for use with slog.Logger.With
func (n *Node) Attrs() slog.Attr {
	return slog.String("node", n.Node.Host)
}

// ConfigProvider returns the config bundle associated with the node's role
func (n *Node) ConfigProvider() talosconfig.Provider {
	var provider talosconfig.Provider

	if n.Node.Role == config.RoleControlPlane {
		provider = n.ConfigBundle.ControlPlaneCfg
	} else {
		provider = n.ConfigBundle.WorkerCfg
	}

	return provider
}

// InstallerImageRef returns the installer image from the generated config.
// UnattendedInstallConfig takes priority; machine.install.image may carry a
// stale default during v1.13 → v1.14 upgrades.
func (n *Node) InstallerImageRef() string {
	if unattended := n.ConfigProvider().UnattendedInstallConfig(); unattended != nil {
		if image := unattended.InstallerImage(); image != "" {
			return image
		}
	}

	if image := n.ConfigProvider().Machine().Install().Image(); image != "" {
		return image
	}

	return ""
}
