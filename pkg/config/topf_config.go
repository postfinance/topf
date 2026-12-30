// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

// Package config contains the topf.yaml configuration schema and parsing.
package config

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v4"
)

// TopfConfig is the main configuration structure for a Topf cluster
type TopfConfig struct {
	ClusterName       string   `yaml:"clusterName"`
	ClusterEndpoint   Endpoint `yaml:"clusterEndpoint"`
	KubernetesVersion string   `yaml:"kubernetesVersion"`
	TalosVersion      string   `yaml:"talosVersion,omitempty"`
	SchematicID       string   `yaml:"schematicId,omitempty"`

	// ConfigVersion is the Talos version whose machine config format is
	// generated, e.g. 1.14 (default: the version a node is running)
	ConfigVersion string `yaml:"configVersion,omitempty"`

	// TalosEndpoints optionally lists Talos API endpoints (host[:port]) that
	// route requests to the nodes without an endpoint of their own, e.g. a
	// load balancer in front of the control planes
	TalosEndpoints []string `yaml:"talosEndpoints,omitempty"`

	// Factory is the Talos image factory address (default: factory.talos.dev)
	Factory string `yaml:"factory,omitempty"`
	// Platform is the Talos platform identifier (default: metal)
	Platform string `yaml:"platform,omitempty"`
	// SecureBoot enables the secure boot installer variant
	SecureBoot bool `yaml:"secureboot,omitempty"`

	// SecretsProvider can be optionally set to the path of a binary which is
	// responsible for storing and retrieving secrets.yaml for a cluster. If not
	// set, will use a local secrets.yaml (see SecretsPath) with optional SOPS encryption.
	SecretsProvider string `yaml:"secretsProvider,omitempty"`

	// NodesProvider can be optionally set to the path of a binary which will provide additional nodes
	NodesProvider string `yaml:"nodesProvider,omitempty"`

	// HealthcheckProvider can be optionally set to the path of a binary which is run
	// after each changed node. The next node is only processed if it exits with 0.
	HealthcheckProvider string `yaml:"healthcheckProvider,omitempty"`

	// StabilizationProvider can be optionally set to the path of a binary which is run
	// after each changed node, once it is ready. The node counts as stable if it exits with 0.
	StabilizationProvider string `yaml:"stabilizationProvider,omitempty"`

	// PatchesDir is the directory containing patches and node-specific configurations.
	// Defaults to the directory containing the config file.
	PatchesDir string `yaml:"patchesDir,omitempty"`

	// ConfigDir is deprecated: use PatchesDir instead.
	ConfigDir string `yaml:"configDir,omitempty"`

	// SecretsPath is the path to the secrets.yaml file.
	// Relative paths are resolved against the directory containing the config file.
	// Defaults to "secrets.yaml" next to the config file.
	SecretsPath string `yaml:"secretsPath,omitempty"`

	Nodes []Node `yaml:"nodes"`

	// Data can contain arbitrary data that can be used when templating patches
	Data map[string]any `yaml:"data"`
}

// Parse decodes a topf.yaml document. Relative PatchesDir, SecretsPath and
// provider paths are resolved against baseDir, the absolute directory containing
// the config file.
// Nodes are sorted control-plane first, then by host.
// Parse does not access the filesystem.
func Parse(content []byte, baseDir string) (*TopfConfig, error) {
	if !filepath.IsAbs(baseDir) {
		return nil, fmt.Errorf("base directory %q is not absolute", baseDir)
	}

	cfg := &TopfConfig{}
	if err := yaml.Unmarshal(content, cfg); err != nil {
		return nil, fmt.Errorf("failed to decode config: %w", err)
	}

	// a default would change with every topf release and upgrade Kubernetes
	// with the next apply
	if cfg.KubernetesVersion == "" {
		return nil, errors.New("'kubernetesVersion' is required")
	}

	if cfg.ConfigDir != "" {
		return nil, errors.New("deprecated field 'configDir' found: use 'patchesDir' instead")
	}

	for _, e := range cfg.TalosEndpoints {
		if err := validateTalosEndpoint(e); err != nil {
			return nil, fmt.Errorf("'talosEndpoints': %w", err)
		}
	}

	cfg.PatchesDir = resolvePath(baseDir, cfg.PatchesDir, ".")
	cfg.SecretsPath = resolvePath(baseDir, cfg.SecretsPath, "secrets.yaml")
	cfg.SecretsProvider = resolveBinary(baseDir, cfg.SecretsProvider)
	cfg.NodesProvider = resolveBinary(baseDir, cfg.NodesProvider)
	cfg.HealthcheckProvider = resolveBinary(baseDir, cfg.HealthcheckProvider)
	cfg.StabilizationProvider = resolveBinary(baseDir, cfg.StabilizationProvider)

	if err := checkUniqueHosts(cfg.Nodes); err != nil {
		return nil, err
	}

	sortNodes(cfg.Nodes)

	return cfg, nil
}

// ParseNodes decodes a YAML list of nodes, as returned by a nodes provider.
func ParseNodes(content []byte) ([]Node, error) {
	var nodes []Node
	if err := yaml.Unmarshal(content, &nodes); err != nil {
		return nil, fmt.Errorf("failed to decode nodes: %w", err)
	}

	return nodes, nil
}

// AddNodes appends nodes and restores the node order. A host may only be listed once.
func (t *TopfConfig) AddNodes(nodes []Node) error {
	all := slices.Concat(t.Nodes, nodes)
	if err := checkUniqueHosts(all); err != nil {
		return err
	}

	t.Nodes = all
	sortNodes(t.Nodes)

	return nil
}

// checkUniqueHosts returns an error if a host is listed more than once.
func checkUniqueHosts(nodes []Node) error {
	seen := make(map[string]bool, len(nodes))

	for _, n := range nodes {
		if seen[n.Host] {
			return fmt.Errorf("node %s is listed more than once", n.Host)
		}

		seen[n.Host] = true
	}

	return nil
}

// resolvePath resolves path against baseDir, using fallback if path is empty.
func resolvePath(baseDir, path, fallback string) string {
	if path == "" {
		path = fallback
	}

	if filepath.IsAbs(path) {
		return path
	}

	return filepath.Join(baseDir, path)
}

// resolveBinary resolves a binary path against baseDir. Names without a slash
// are kept, as they are looked up in PATH.
func resolveBinary(baseDir, path string) string {
	if !strings.Contains(path, "/") {
		return path
	}

	return resolvePath(baseDir, path, "")
}

// sortNodes sorts control-plane nodes first, then by host.
func sortNodes(nodes []Node) {
	slices.SortStableFunc(nodes, func(a, b Node) int {
		if a.Role == RoleControlPlane && b.Role == RoleWorker {
			return -1
		} else if a.Role == RoleWorker && b.Role == RoleControlPlane {
			return 1
		}

		return strings.Compare(a.Host, b.Host)
	})
}
