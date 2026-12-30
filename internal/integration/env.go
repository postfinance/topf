// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

//go:build integration

// Package integration contains end-to-end tests for topf, run against a live
// Talos cluster behind the "integration" build tag.
//
// All tests share one cluster and two Talos versions: CurrentVersion, the
// minor topf is built against, and PreviousVersion, the minor before, booted
// from the ISO. Only the upgrade between them uses PreviousVersion. Each test
// declares the State it needs and Env.Ensure drives the cluster there, always
// with the Kubernetes version of the base config.
package integration

import (
	"errors"
	"log/slog"
	"maps"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/postfinance/topf/internal/topf"
	"github.com/postfinance/topf/pkg/config"
	"github.com/siderolabs/talos/pkg/machinery/version"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v4"
)

// Paths relative to the package dir, the test binary's working directory.
const (
	configPath = "../../test/e2e/topf.yaml"
	// localConfigPath (gitignored) optionally adapts the base config to a local cluster
	// its top-level keys replace those of the base config, its
	// nodes are merged into the base nodes by host.
	localConfigPath   = "../../test/e2e/topf.local.yaml"
	clusterPath       = "../../test/e2e/cluster.yaml"
	healthcheckPath   = "../../test/e2e/healthcheck.sh"
	stabilizationPath = "../../test/e2e/stabilization.sh"
)

// Env is the shared test environment: the base config and the two Talos
// versions. It is read-only: tests get their own config through Runtime and
// never modify the base config on disk.
type Env struct {
	// PreviousVersion is the previous minor: the nodes boot it from the ISO,
	// on a fresh cluster and after a wipe. Read from test/e2e/cluster.yaml.
	PreviousVersion string
	// CurrentVersion is the version topf is built against: the go.mod
	// version of the Talos machinery.
	CurrentVersion string
	// KubernetesVersion is the kubernetesVersion of the base config, the
	// version every test starts with.
	KubernetesVersion string
	// Nodes is the number of nodes in the base config.
	Nodes int

	base        map[string]any
	patchesDir  string
	secretsPath string
}

// Patch is an extra patch file for a test's config, written below the
// patches dir (e.g. Path "all/01-label.yaml").
type Patch struct {
	Path    string
	Content string
}

func newEnv(t *testing.T) *Env {
	t.Helper()

	path, err := filepath.Abs(configPath)
	require.NoError(t, err)

	content, err := os.ReadFile(path)
	require.NoError(t, err, "failed to read base config")

	var base map[string]any
	require.NoError(t, yaml.Unmarshal(content, &base))

	applyLocalConfig(t, base)

	content, err = yaml.Marshal(base)
	require.NoError(t, err)

	cfg, err := config.Parse(content, filepath.Dir(path))
	require.NoError(t, err, "failed to parse base config")

	checkReachable(t, cfg.Nodes)

	env := &Env{
		PreviousVersion:   isoVersion(t),
		CurrentVersion:    normalizeVersion(version.Tag),
		KubernetesVersion: normalizeVersion(cfg.KubernetesVersion),
		Nodes:             len(cfg.Nodes),
		base:              base,
		patchesDir:        cfg.PatchesDir,
		secretsPath:       cfg.SecretsPath,
	}
	env.checkVersions(t)

	return env
}

// checkReachable fails unless the Talos API port of every node is open.
func checkReachable(t *testing.T, nodes []config.Node) {
	t.Helper()

	dialer := net.Dialer{Timeout: time.Second}

	for _, n := range nodes {
		conn, err := dialer.DialContext(t.Context(), "tcp", net.JoinHostPort(n.Address(), "50000"))
		require.NoErrorf(t, err, "node %s not reachable, is the cluster running? (task e2e:cluster)", n.Host)
		require.NoError(t, conn.Close())
	}
}

// checkVersions fails unless the versions are of different minors, so the
// upgrade test really covers a minor upgrade.
func (e *Env) checkVersions(t *testing.T) {
	t.Helper()

	require.NotEqualf(t, minor(e.PreviousVersion), minor(e.CurrentVersion),
		"previous and current version must be different minors, got %s and %s", e.PreviousVersion, e.CurrentVersion)
}

// applyLocalConfig merges the optional local config into base.
func applyLocalConfig(t *testing.T, base map[string]any) {
	t.Helper()

	content, err := os.ReadFile(localConfigPath)
	if errors.Is(err, os.ErrNotExist) {
		return
	}

	require.NoError(t, err, "failed to read local config")

	var local map[string]any
	require.NoError(t, yaml.Unmarshal(content, &local), "failed to parse %s", localConfigPath)

	t.Logf("using local config %s", localConfigPath)

	localNodes, _ := local["nodes"].([]any)
	delete(local, "nodes")
	maps.Copy(base, local)

	baseNodes, _ := base["nodes"].([]any)

	for _, n := range localNodes {
		ln, _ := n.(map[string]any)

		i := slices.IndexFunc(baseNodes, func(b any) bool {
			bn, _ := b.(map[string]any)
			return bn["host"] == ln["host"]
		})
		require.NotEqualf(t, -1, i, "%s: node %v not in the base config", localConfigPath, ln["host"])

		bn, _ := baseNodes[i].(map[string]any)
		maps.Copy(bn, ln)
	}
}

// isoVersion reads the Talos version the nodes boot from the ISO.
func isoVersion(t *testing.T) string {
	t.Helper()

	content, err := os.ReadFile(clusterPath)
	require.NoError(t, err, "failed to read cluster config")

	var cluster struct {
		TalosVersion string `yaml:"talos-version"`
	}

	require.NoError(t, yaml.Unmarshal(content, &cluster), "failed to parse cluster config")
	require.NotEmpty(t, cluster.TalosVersion, "no talos-version in %s", clusterPath)

	return normalizeVersion(cluster.TalosVersion)
}

func minor(v string) string {
	parts := strings.SplitN(v, ".", 3)

	return strings.Join(parts[:min(2, len(parts))], ".")
}

// Runtime builds a topf runtime from a temp copy of the base config with
// talosVersion set and the extra patches added. Secrets are shared.
func (e *Env) Runtime(t testing.TB, version string, extra ...Patch) topf.Topf {
	t.Helper()

	return e.FilteredRuntime(t, version, "", extra...)
}

// FilteredRuntime is Runtime limited to the nodes matching the regex filter,
// like --nodes-filter.
func (e *Env) FilteredRuntime(t testing.TB, version, filter string, extra ...Patch) topf.Topf {
	t.Helper()

	dir := t.TempDir()
	patches := filepath.Join(dir, "patches")

	require.NoError(t, os.CopyFS(patches, os.DirFS(e.patchesDir)), "failed to copy patches")

	for _, p := range extra {
		path := filepath.Join(patches, p.Path)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
		require.NoError(t, os.WriteFile(path, []byte(p.Content), 0o600))
	}

	cfg := maps.Clone(e.base)
	cfg["talosVersion"] = version
	cfg["patchesDir"] = patches
	cfg["secretsPath"] = e.secretsPath

	content, err := yaml.Marshal(cfg)
	require.NoError(t, err)

	path := filepath.Join(dir, "topf.yaml")
	require.NoError(t, os.WriteFile(path, content, 0o600))

	rt, err := topf.NewTopfRuntime(topf.RuntimeConfig{
		ConfigPath:       path,
		NodesRegexFilter: filter,
		Logger:           slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo})),
		Redact:           true,
		Confirm:          false,
		TopfVersion:      "integration-test",
	})
	require.NoError(t, err, "failed to build topf runtime")

	return rt
}

func normalizeVersion(v string) string {
	return strings.TrimPrefix(v, "v")
}
