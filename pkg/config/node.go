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
	// SchematicID overrides the cluster-level schematic ID for this node
	SchematicID string `yaml:"schematicId,omitempty"`
	// Factory overrides the cluster-level image factory address for this node
	Factory string `yaml:"factory,omitempty"`
	// Platform overrides the cluster-level platform identifier for this node
	Platform string `yaml:"platform,omitempty"`
	// SecureBoot enables the secure boot installer variant for this node
	SecureBoot bool `yaml:"secureboot,omitempty"`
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

// UnmarshalYAML implements yaml.Unmarshaler and performs additional validation
func (n *Node) UnmarshalYAML(yamlNode *yaml.Node) error {
	type raw Node

	if err := yamlNode.Decode((*raw)(n)); err != nil {
		return err
	}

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
