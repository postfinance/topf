// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

// Package topf contains the internal implementations of Topf
package topf

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/postfinance/topf/internal/maskedwriter"
	"github.com/postfinance/topf/internal/patches"
	"github.com/postfinance/topf/internal/schematic"
	"github.com/postfinance/topf/internal/secrets"
	"github.com/postfinance/topf/pkg/config"
	"github.com/postfinance/topf/pkg/providers"
	"github.com/siderolabs/talos/pkg/machinery/client"
	talossecrets "github.com/siderolabs/talos/pkg/machinery/config/generate/secrets"
)

// Topf is the main interface to interact with a Topf cluster runtime
type Topf interface {
	// Config returns the cluster configuration
	Config() *config.TopfConfig

	// Secrets returns the lazy loaded secrets bundle
	Secrets() (*talossecrets.Bundle, error)

	// Logger returns the configured logger
	Logger() *slog.Logger

	// FilteredNodes returns nodes matching the nodes-filter regex, with
	// live node info gathered concurrently. Per-node errors are recorded
	// in Node.Error.
	FilteredNodes(context.Context) ([]*Node, error)

	// Render generates machine config bundles for all nodes matching the
	// nodes-filter regex.
	// When online is true, live nodes are queried for their actual running Talos version.
	Render(context.Context, bool) ([]*Node, error)

	// ControlPlaneClient returns a Talos client connected to a control-plane
	// node (from the unfiltered node list), for cluster-wide RPCs only
	// available on control-plane nodes (e.g. Kubeconfig).
	ControlPlaneClient(context.Context) (*client.Client, error)

	// Writer returns a writer targeting os.Stdout. When the runtime was
	// created with Redact=true, secrets and private keys are replaced with
	// "<redacted>" before being written.
	Writer() io.Writer

	// AddSecretsToMask registers additional sensitive strings for redaction.
	// Has no effect when redaction is disabled.
	AddSecretsToMask(sensitive []string)

	// Confirm returns whether confirmation prompts are enabled
	Confirm() bool

	// TopfVersion returns the topf version string
	TopfVersion() string

	// MatchesNodesFilter reports whether host matches the nodes-filter regex.
	MatchesNodesFilter(host string) bool

	// ResolveSchematic returns the effective schematic ID of node
	// (node -> cluster -> default). @-prefixed references are resolved
	// relative to the directory containing topf.yaml.
	ResolveSchematic(ctx context.Context, node *config.Node) (string, error)
}

// RuntimeConfig contains configuration for creating a Topf runtime
type RuntimeConfig struct {
	// ConfigPath is the path to the topf.yaml configuration file
	ConfigPath string

	// NodesRegexFilter is an optional regex pattern to filter which nodes to operate on
	// Empty string means all nodes
	NodesRegexFilter string

	// Logger is the runtime logger
	Logger *slog.Logger

	// Redact controls whether sensitive values are masked in output
	Redact bool

	// Confirm controls whether confirmation prompts are shown before destructive actions
	Confirm bool

	// SubmitToFactory controls whether schematics are submitted to the image factory API.
	// By default, schematic IDs are computed locally.
	SubmitToFactory bool

	// TopfVersion is the topf version string
	TopfVersion string
}

// NewLogger builds the runtime logger from the given options
func NewLogger(logLevel string, jsonLog bool) (*slog.Logger, error) {
	level, err := parseLogLevel(logLevel)
	if err != nil {
		return nil, fmt.Errorf("invalid log level: %w", err)
	}

	opts := &slog.HandlerOptions{
		Level: level,
	}

	var handler slog.Handler
	if jsonLog {
		handler = slog.NewJSONHandler(os.Stderr, opts)
	} else {
		handler = slog.NewTextHandler(os.Stderr, opts)
	}

	return slog.New(handler), nil
}

// NewTopfRuntime creates a new Topf runtime from the given configuration
func NewTopfRuntime(cfg RuntimeConfig) (Topf, error) {
	t := &topf{
		logger:  cfg.Logger,
		confirm: cfg.Confirm,
		version: cfg.TopfVersion,
	}

	// created before anything is read, so secrets found while loading are masked
	if cfg.Redact {
		t.maskedWriter = maskedwriter.New(os.Stdout, nil)
	}

	secretsResolver := secrets.NewResolver(func(found []string) {
		t.AddSecretsToMask(withBase64(found))
	})

	topfConfig, err := loadConfig(cfg.ConfigPath, secretsResolver)
	if err != nil {
		return nil, err
	}

	// Validate patchesDir exists and is a directory
	if stat, err := os.Stat(topfConfig.PatchesDir); err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("patches directory does not exist: %s", topfConfig.PatchesDir)
		}

		return nil, fmt.Errorf("failed to access patches directory: %w", err)
	} else if !stat.IsDir() {
		return nil, fmt.Errorf("patches path is not a directory: %s", topfConfig.PatchesDir)
	}

	// Compile nodes filter regex; empty means all nodes
	t.nodesFilter = regexp.MustCompile(".*")

	if cfg.NodesRegexFilter != "" {
		t.nodesFilter, err = regexp.Compile(cfg.NodesRegexFilter)
		if err != nil {
			return nil, fmt.Errorf("invalid nodes selector regex: %w", err)
		}
	}

	t.TopfConfig = topfConfig
	t.patches = &patches.Loader{Dir: topfConfig.PatchesDir, Secrets: secretsResolver}
	t.secretsProvider = newSecretsProvider(topfConfig)
	t.resolver = schematic.NewResolver(filepath.Dir(cfg.ConfigPath), cfg.TopfVersion, secretsResolver,
		schematic.WithSubmitToFactory(cfg.SubmitToFactory), schematic.WithLogger(cfg.Logger))

	return t, nil
}

type topf struct {
	*config.TopfConfig
	mu sync.Mutex

	patches         *patches.Loader
	secretsBundle   *talossecrets.Bundle
	logger          *slog.Logger
	maskedWriter    *maskedwriter.Writer
	confirm         bool
	version         string
	resolver        *schematic.Resolver
	secretsProvider providers.SecretsProvider
	nodesFilter     *regexp.Regexp
}

func (t *topf) Config() *config.TopfConfig {
	return t.TopfConfig
}

func (t *topf) TopfVersion() string {
	return t.version
}

// Logger returns the configured logger for this runtime
func (t *topf) Logger() *slog.Logger {
	return t.logger
}

func (t *topf) Writer() io.Writer {
	if t.maskedWriter != nil {
		return t.maskedWriter
	}

	return os.Stdout
}

func (t *topf) AddSecretsToMask(sensitive []string) {
	if t.maskedWriter != nil {
		t.maskedWriter.AddSecrets(sensitive)
	}
}

func (t *topf) Confirm() bool {
	return t.confirm
}

func (t *topf) ResolveSchematic(ctx context.Context, node *config.Node) (string, error) {
	return t.resolveSchematic(ctx, &Node{Node: node, t: t})
}

// ControlPlaneClient returns a Talos API client connected to a control-plane
// node from the full (unfiltered) node list. The Kubeconfig RPC and other
// cluster-wide operations are only available on control-plane nodes.
func (t *topf) ControlPlaneClient(ctx context.Context) (*client.Client, error) {
	for i := range t.Nodes {
		nodeCfg := &t.Nodes[i]

		if nodeCfg.Role != config.RoleControlPlane {
			continue
		}

		node := &Node{Node: nodeCfg, t: t}

		c, err := node.Client(ctx)
		if err != nil {
			t.logger.Warn("failed to connect to control-plane node, trying next", "node", nodeCfg.Host, "error", err)
			continue
		}

		return c, nil
	}

	return nil, errors.New("no reachable control-plane node available")
}

// parseLogLevel converts a string log level to slog.Level
func parseLogLevel(levelStr string) (slog.Level, error) {
	switch strings.ToLower(levelStr) {
	case "", "info":
		return slog.LevelInfo, nil
	case "debug":
		return slog.LevelDebug, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, fmt.Errorf("unknown log level %q, valid levels: debug, info, warn, error", levelStr)
	}
}
