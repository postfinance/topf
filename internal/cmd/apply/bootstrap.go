// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package apply

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/postfinance/topf/internal/topf"
	"github.com/postfinance/topf/pkg/config"
	"github.com/siderolabs/go-retry/retry"
	"github.com/siderolabs/talos/pkg/machinery/api/machine"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// bootstrap sends the etcd bootstrap request to the first control plane node.
// It does not wait for etcd or the nodes to become ready.
func bootstrap(ctx context.Context, logger *slog.Logger, nodes []*topf.Node) error {
	if len(nodes) == 0 || nodes[0].Node.Role != config.RoleControlPlane {
		logger.Warn("bootstrap requires at least 1 control plane node, not sending bootstrap request")

		return nil
	}

	logger.Info("starting bootstrap process", "timeout", "10 minutes")

	alreadyBootstrapped := false

	err := retry.Constant(time.Minute*10,
		retry.WithUnits(time.Second*5),
		retry.WithAttemptTimeout(15*time.Second),
		retry.WithErrorLogging(logger.Enabled(ctx, slog.LevelDebug)),
	).RetryWithContext(ctx, func(ctx context.Context) error {
		bootstrapped, err := tryBootstrap(ctx, logger, nodes[0])
		if err != nil {
			return err
		}

		alreadyBootstrapped = bootstrapped

		return nil
	})
	if err != nil {
		return fmt.Errorf("bootstrap failed: %w", err)
	}

	if !alreadyBootstrapped {
		logger.Info("etcd bootstrap request accepted")
	}

	return nil
}

// tryBootstrap sends a single bootstrap request.
// Returns (true, nil) if already bootstrapped, (false, nil) if bootstrap succeeded,
// or a retryable error if bootstrap should be retried.
func tryBootstrap(ctx context.Context, logger *slog.Logger, node *topf.Node) (alreadyBootstrapped bool, err error) {
	nodeClient, err := node.Client(ctx)
	if err != nil {
		return false, retry.ExpectedErrorf("couldn't get client for bootstrap: %w", err)
	}
	defer nodeClient.Close()

	if _, err = nodeClient.MachineService().Bootstrap(ctx, &machine.BootstrapRequest{}); err != nil {
		if status.Code(err) == codes.AlreadyExists {
			logger.Info("etcd already bootstrapped")
			return true, nil
		}

		return false, retry.ExpectedError(err)
	}

	return false, nil
}
