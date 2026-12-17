// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package talosconfig

import (
	stdx509 "crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"net/netip"
	"regexp"
	"slices"
	"testing"
	"time"

	"github.com/postfinance/topf/internal/topf"
	"github.com/postfinance/topf/pkg/config"
	clientconfig "github.com/siderolabs/talos/pkg/machinery/client/config"
	talosconfig "github.com/siderolabs/talos/pkg/machinery/config"
	"github.com/siderolabs/talos/pkg/machinery/config/generate/secrets"
)

type fakeTopf struct {
	topf.Topf
	cfg     *config.TopfConfig
	secrets *secrets.Bundle
	filter  *regexp.Regexp
}

func (f *fakeTopf) Config() *config.TopfConfig { return f.cfg }

func (f *fakeTopf) Secrets() (*secrets.Bundle, error) { return f.secrets, nil }

func (f *fakeTopf) MatchesNodesFilter(host string) bool { return f.filter.MatchString(host) }

func newFakeTopf(t *testing.T) *fakeTopf {
	t.Helper()

	bundle, err := secrets.NewBundle(secrets.NewFixedClock(time.Now()), talosconfig.TalosVersionCurrent)
	if err != nil {
		t.Fatalf("failed to generate secrets bundle: %v", err)
	}

	return &fakeTopf{
		cfg:     &config.TopfConfig{ClusterName: "test"},
		secrets: bundle,
		filter:  regexp.MustCompile(".*"),
	}
}

func parseClientCert(t *testing.T, raw []byte) *stdx509.Certificate {
	t.Helper()

	cfg, err := clientconfig.FromBytes(raw)
	if err != nil {
		t.Fatalf("failed to parse talosconfig: %v", err)
	}

	crtPEM, err := base64.StdEncoding.DecodeString(cfg.Contexts["test"].Crt)
	if err != nil {
		t.Fatalf("failed to decode certificate: %v", err)
	}

	block, _ := pem.Decode(crtPEM)
	if block == nil {
		t.Fatal("failed to decode certificate PEM")
	}

	crt, err := stdx509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatalf("failed to parse certificate: %v", err)
	}

	return crt
}

func TestGenerateRolesAndValidity(t *testing.T) {
	before := time.Now()

	raw, err := Generate(newFakeTopf(t), []string{"os:reader", "os:etcd:backup"}, 2*time.Hour)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	crt := parseClientCert(t, raw)

	// certificate times have second precision
	earliest := before.Add(2 * time.Hour).Truncate(time.Second)
	if latest := time.Now().Add(2 * time.Hour); crt.NotAfter.Before(earliest) || crt.NotAfter.After(latest) {
		t.Errorf("certificate expires at %s, want 2h from now", crt.NotAfter)
	}

	want := map[string]bool{"os:reader": true, "os:etcd:backup": true}
	if len(crt.Subject.Organization) != len(want) {
		t.Fatalf("certificate roles = %v, want os:reader and os:etcd:backup", crt.Subject.Organization)
	}

	for _, org := range crt.Subject.Organization {
		if !want[org] {
			t.Errorf("unexpected role %q in certificate", org)
		}
	}
}

func TestGenerateInvalidInput(t *testing.T) {
	tests := map[string]struct {
		roles    []string
		validity time.Duration
	}{
		"unknown role":      {roles: []string{"os:reeder"}, validity: time.Hour},
		"no roles":          {roles: []string{}, validity: time.Hour},
		"zero validity":     {roles: []string{"os:admin"}, validity: 0},
		"negative validity": {roles: []string{"os:admin"}, validity: -time.Hour},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := Generate(&fakeTopf{}, tc.roles, tc.validity); err == nil {
				t.Error("Generate() expected error, got nil")
			}
		})
	}
}

func TestGenerateEndpointsAndNodes(t *testing.T) {
	ip := netip.MustParseAddr("10.0.0.1")
	nodes := []config.Node{
		{Host: "cp1", IP: &ip, APIEndpoint: "127.0.0.1:50001", Role: config.RoleControlPlane},
		{Host: "cp2", Role: config.RoleControlPlane},
		{Host: "w1", APIEndpoint: "127.0.0.1:50003", Role: config.RoleWorker},
	}

	tests := map[string]struct {
		talosEndpoints []string
		filter         string
		wantEndpoints  []string
		wantNodes      []string
	}{
		"control-plane endpoints": {nil, ".*", []string{"127.0.0.1:50001", "cp2"}, []string{"10.0.0.1", "cp2", "w1"}},
		"talosEndpoints":          {[]string{"talos.example.com"}, ".*", []string{"talos.example.com"}, []string{"10.0.0.1", "cp2", "w1"}},
		"filter keeps endpoints":  {nil, "^w", []string{"127.0.0.1:50001", "cp2"}, []string{"w1"}},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			f := newFakeTopf(t)
			f.cfg.Nodes = nodes
			f.cfg.TalosEndpoints = tc.talosEndpoints
			f.filter = regexp.MustCompile(tc.filter)

			raw, err := Generate(f, []string{"os:admin"}, time.Hour)
			if err != nil {
				t.Fatalf("Generate() error = %v", err)
			}

			cfg, err := clientconfig.FromBytes(raw)
			if err != nil {
				t.Fatalf("failed to parse talosconfig: %v", err)
			}

			ctx := cfg.Contexts["test"]

			if !slices.Equal(ctx.Endpoints, tc.wantEndpoints) {
				t.Errorf("endpoints = %v, want %v", ctx.Endpoints, tc.wantEndpoints)
			}

			if !slices.Equal(ctx.Nodes, tc.wantNodes) {
				t.Errorf("nodes = %v, want %v", ctx.Nodes, tc.wantNodes)
			}
		})
	}
}

func TestGenerateNoMatchingNode(t *testing.T) {
	f := newFakeTopf(t)
	f.cfg.Nodes = []config.Node{{Host: "cp1", Role: config.RoleControlPlane}}
	f.filter = regexp.MustCompile("^none$")

	if _, err := Generate(f, []string{"os:admin"}, time.Hour); err == nil {
		t.Fatal("Generate() error = nil, want an error")
	}
}
