// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package config

import (
	"cmp"
	"errors"
	"fmt"
	"net/netip"
	"slices"

	"go.yaml.in/yaml/v4"
)

// Node is the struct containing the configuration info for a node
type Node struct {
	// Host is the name of the node. Can be FQDN or short name
	Host string `yaml:"host"`
	// IP is optional and used to address the node instead of resolving "host"
	IP *netip.Addr `yaml:"ip,omitempty"`
	// APIEndpoint optionally overrides the host[:port] of the node's Talos API.
	// It takes precedence over the cluster-level TalosEndpoints.
	APIEndpoint string         `yaml:"endpoint,omitempty"`
	Role        NodeRole       `yaml:"role"`
	Classes     []string       `yaml:"classes,omitempty"`
	Data        map[string]any `yaml:"data,omitempty"`

	// TalosVersion overrides the cluster-level Talos version for this node
	TalosVersion string `yaml:"talosVersion,omitempty"`
	// ConfigVersion overrides the cluster-level config version for this node
	ConfigVersion string `yaml:"configVersion,omitempty"`
	// SchematicID overrides the cluster-level schematic ID for this node
	SchematicID string `yaml:"schematicId,omitempty"`
	// Factory overrides the cluster-level image factory address for this node
	Factory string `yaml:"factory,omitempty"`
	// Platform overrides the cluster-level platform identifier for this node
	Platform string `yaml:"platform,omitempty"`
	// SecureBoot overrides the cluster-level secure boot setting for this node.
	// Use SecureBootEnabled for the effective value.
	SecureBoot bool `yaml:"secureboot,omitempty"`

	// secureBootSet tells an explicit false from an unset SecureBoot. SecureBoot
	// is not a pointer, as templates treat a pointer to false as true.
	secureBootSet bool
}

// Address returns the address the cluster knows the node by (talosctl
// --nodes): the IP if set, otherwise the Host.
func (n *Node) Address() string {
	if n.IP != nil {
		return n.IP.String()
	}

	return n.Host
}

// Endpoint returns the node's own Talos API endpoint (talosctl --endpoints):
// the APIEndpoint if set, otherwise the Address.
func (n *Node) Endpoint() string {
	return cmp.Or(n.APIEndpoint, n.Address())
}

// SecureBootEnabled returns the node's own secure boot setting if set,
// otherwise the cluster-level one.
func (n *Node) SecureBootEnabled(cluster bool) bool {
	if n.secureBootSet {
		return n.SecureBoot
	}

	return n.SecureBoot || cluster
}

// UnmarshalYAML implements yaml.Unmarshaler and performs additional validation
func (n *Node) UnmarshalYAML(yamlNode *yaml.Node) error {
	type raw Node

	if err := yamlNode.Decode((*raw)(n)); err != nil {
		return err
	}

	var explicit struct {
		SecureBoot *bool `yaml:"secureboot"`
	}

	if err := yamlNode.Decode(&explicit); err != nil {
		return err
	}

	n.secureBootSet = explicit.SecureBoot != nil

	if n.Host == "" {
		return errors.New("node 'host' can't be empty")
	}

	if n.Role == "" {
		return errors.New("node 'role' can't be empty")
	}

	if slices.Contains(n.Classes, "") {
		return errors.New("node 'classes' can't contain an empty class")
	}

	if n.APIEndpoint != "" {
		if err := validateTalosEndpoint(n.APIEndpoint); err != nil {
			return fmt.Errorf("node 'endpoint': %w", err)
		}
	}

	return nil
}
