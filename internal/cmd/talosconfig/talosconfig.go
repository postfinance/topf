// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

// Package talosconfig contains the logic to generate talosconfig file
package talosconfig

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/postfinance/topf/internal/topf"
	"github.com/postfinance/topf/pkg/config"
	clientconfig "github.com/siderolabs/talos/pkg/machinery/client/config"
	"github.com/siderolabs/talos/pkg/machinery/constants"
	"github.com/siderolabs/talos/pkg/machinery/role"
)

// DefaultValidity is the default validity of the client certificate,
// matching the Talos default.
const DefaultValidity = constants.TalosAPIDefaultCertificateValidityDuration

// DefaultRole is the default Talos role of the client certificate.
const DefaultRole = role.Admin

// Generate returns a talosconfig with a client certificate for the given
// roles, valid for the given duration.
func Generate(t topf.Topf, roles []string, validity time.Duration) ([]byte, error) {
	if validity <= 0 {
		return nil, fmt.Errorf("validity must be positive, got %s", validity)
	}

	roleSet, unknownRoles := role.Parse(roles)
	if len(unknownRoles) > 0 {
		return nil, fmt.Errorf("unknown roles: %s", strings.Join(unknownRoles, ", "))
	}

	if roleSet.Empty() {
		return nil, errors.New("at least one role is required")
	}

	secretsBundle, err := t.Secrets()
	if err != nil {
		return nil, fmt.Errorf("failed to load secrets bundle: %w", err)
	}

	clientCert, err := secretsBundle.GenerateTalosAPIClientCertificateWithTTL(roleSet, validity)
	if err != nil {
		return nil, fmt.Errorf("failed to generate client certificate: %w", err)
	}

	clusterName := t.Config().ClusterName

	talosCfg := clientconfig.NewConfig(clusterName, nil, secretsBundle.Certs.OS.Crt, clientCert)
	if err := setEndpointsAndNodes(talosCfg.Contexts[clusterName], t.Config(), t.MatchesNodesFilter); err != nil {
		return nil, err
	}

	return talosCfg.Bytes()
}

// setEndpointsAndNodes sets the endpoints to the talosEndpoints, or else to
// the endpoints of all control-plane nodes, and the nodes to the addresses of
// the nodes matching the nodes-filter. The endpoints ignore the filter: they
// are how talosctl reaches the cluster, the nodes are what it acts on.
func setEndpointsAndNodes(talosCtx *clientconfig.Context, cfg *config.TopfConfig, matches func(host string) bool) error {
	talosCtx.Endpoints = slices.Clone(cfg.TalosEndpoints)
	talosCtx.Nodes = nil

	for _, node := range cfg.Nodes {
		if matches(node.Host) {
			talosCtx.Nodes = append(talosCtx.Nodes, node.Address())
		}

		if len(cfg.TalosEndpoints) == 0 && node.Role == config.RoleControlPlane {
			talosCtx.Endpoints = append(talosCtx.Endpoints, node.Endpoint())
		}
	}

	if len(cfg.Nodes) > 0 && len(talosCtx.Nodes) == 0 {
		return errors.New("no node matches the nodes filter")
	}

	return nil
}
