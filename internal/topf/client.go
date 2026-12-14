// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package topf

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/siderolabs/talos/pkg/machinery/client"
	clientconfig "github.com/siderolabs/talos/pkg/machinery/client/config"
	"github.com/siderolabs/talos/pkg/machinery/client/dialer"
	"github.com/siderolabs/talos/pkg/machinery/client/resolver"
	"github.com/siderolabs/talos/pkg/machinery/config/generate/secrets"
	"github.com/siderolabs/talos/pkg/machinery/constants"
	"github.com/siderolabs/talos/pkg/machinery/role"
	"google.golang.org/grpc"
)

// Client returns a talos API client, either insecure (if maintenance
// mode) or authenticated (if bootstrapped already) by probing the node endpoint
// for mTLS.
//
// A node without an endpoint of its own is reached through the talosEndpoints,
// if configured, which route requests to the node like talosctl. They can't
// route to nodes in maintenance mode, so if the node isn't reachable through
// them, the client falls back to the node's address.
func (n *Node) Client(ctx context.Context) (*client.Client, error) {
	var routeErr error

	if talosEndpoints := n.t.Config().TalosEndpoints; len(talosEndpoints) > 0 && n.Node.APIEndpoint == "" {
		c, err := n.authenticatedClient(ctx, talosEndpoints...)
		if err != nil {
			return nil, err
		}

		if _, routeErr = c.Version(ctx); routeErr == nil {
			return c, nil
		}

		c.Close()
	}

	endpoint := n.Node.Endpoint()

	mTLSRequired, err := checkForMTLS(ctx, endpoint)
	if err != nil {
		if routeErr != nil {
			return nil, fmt.Errorf("node not reachable through talosEndpoints (%w) nor at its endpoint (%w); nodes in maintenance mode are only reachable at their endpoint", routeErr, err)
		}

		return nil, err
	}

	if mTLSRequired {
		return n.authenticatedClient(ctx, endpoint)
	}

	return createInsecureClient(ctx, endpoint)
}

// authenticatedClient returns an mTLS client connected to the endpoints. Requests
// are routed to the node's address unless the client connects to it directly.
func (n *Node) authenticatedClient(ctx context.Context, endpoints ...string) (*client.Client, error) {
	secrets, err := n.t.Secrets()
	if err != nil {
		return nil, err
	}

	var target string
	if !slices.Equal(endpoints, []string{n.Node.Address()}) {
		target = n.Node.Address()
	}

	return createAuthenticatedClient(ctx, secrets, n.t.Config().ClusterName, target, endpoints...)
}

// authenticatedClientValidity is the validity of the client certificate used
// by topf itself. The certificate only lives in memory for the duration of a
// topf run, so it does not need the long-lived Talos default.
const authenticatedClientValidity = 24 * time.Hour

// createAuthenticatedClient creates a talos client using the given secrets
// bundle. If target is set, every request is routed through the endpoints to
// the target node.
func createAuthenticatedClient(ctx context.Context, secretsBundle *secrets.Bundle, clusterName, target string, endpoints ...string) (*client.Client, error) {
	clientCert, err := secretsBundle.GenerateTalosAPIClientCertificateWithTTL(role.MakeSet(role.Admin), authenticatedClientValidity)
	if err != nil {
		return nil, fmt.Errorf("failed to generate client certificate: %w", err)
	}

	// endpoints are set from client options
	talosConfig := clientconfig.NewConfig(clusterName, nil, secretsBundle.Certs.OS.Crt, clientCert)

	opts := []client.OptionFunc{
		client.WithConfig(talosConfig),
		client.WithEndpoints(endpoints...),
		client.WithDefaultGRPCDialOptions(),
	}

	if target != "" {
		opts = append(opts, withNode(target))
	}

	c, err := client.New(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to create talos client: %w", err)
	}

	return c, nil
}

// withNode sets the target node of every request, like talosctl --nodes.
func withNode(node string) client.OptionFunc {
	return client.WithGRPCDialOptions(
		grpc.WithChainUnaryInterceptor(func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
			return invoker(client.WithNode(ctx, node), method, req, reply, cc, opts...)
		}),
		grpc.WithChainStreamInterceptor(func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, streamer grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
			return streamer(client.WithNode(ctx, node), desc, cc, method, opts...)
		}),
	)
}

// createInsecureClient creates a talos client that skips TLS verification. Only
// useful for maintenance mode nodes.
func createInsecureClient(ctx context.Context, endpoint string) (*client.Client, error) {
	tlsConfig := &tls.Config{
		InsecureSkipVerify: true, //nolint:gosec // Required for Talos maintenance mode
	}

	c, err := client.New(ctx,
		client.WithTLSConfig(tlsConfig),
		client.WithEndpoints(endpoint),
		client.WithDefaultGRPCDialOptions(),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create insecure talos client: %w", err)
	}

	return c, nil
}

// checkForMTLS checks if the given endpoint (host[:port]) requires mTLS by
// attempting a TLS connection and seeing if a client certificate is requested.
// It respects HTTPS_PROXY/HTTP_PROXY environment variables.
func checkForMTLS(ctx context.Context, endpoint string) (bool, error) {
	certRequested := false

	tlsConfig := &tls.Config{
		InsecureSkipVerify: true, //nolint:gosec // Can't know which PKI is used
		GetClientCertificate: func(_ *tls.CertificateRequestInfo) (*tls.Certificate, error) {
			certRequested = true
			return nil, errors.New("aborting because client certificate requested")
		},
	}

	dialCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	address := resolver.EnsureEndpointsHavePorts([]string{endpoint}, constants.ApidPort)[0]

	conn, err := dialer.DynamicProxyDialer(dialCtx, address)
	if err != nil {
		return false, fmt.Errorf("connection failed: %w", err)
	}

	tlsConn := tls.Client(conn, tlsConfig)
	defer tlsConn.Close()

	if err := tlsConn.HandshakeContext(dialCtx); err != nil {
		if certRequested {
			return true, nil
		}

		return false, fmt.Errorf("connection failed: %w", err)
	}

	return certRequested, nil
}
