// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package topf

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/cosi-project/runtime/pkg/resource"
	"github.com/cosi-project/runtime/pkg/safe"
	"github.com/postfinance/topf/internal/diffcolor"
	"github.com/postfinance/topf/internal/interactive"
	"github.com/siderolabs/talos/pkg/machinery/api/machine"
	"github.com/siderolabs/talos/pkg/machinery/client"
	talosconfig "github.com/siderolabs/talos/pkg/machinery/config"
	"github.com/siderolabs/talos/pkg/machinery/config/container"
	"github.com/siderolabs/talos/pkg/machinery/config/encoder"
	configresource "github.com/siderolabs/talos/pkg/machinery/resources/config"
	"github.com/siderolabs/talos/pkg/machinery/resources/runtime"
)

// ErrDryRunChangesDetected is returned by Apply when running in dry-run mode
// and changes were detected. Callers can use this to exit with a non-zero status.
var ErrDryRunChangesDetected = errors.New("dry-run: changes detected")

// Apply applies the configuration bundle to the node.
// If dryRun is true, only shows what changes would be applied without actually applying them.
func (n *Node) Apply(ctx context.Context, logger *slog.Logger, dryRun bool, colored bool, mode machine.ApplyConfigurationRequest_Mode) (bool, error) {
	logger = logger.With(n.Attrs())

	if n.ConfigBundle == nil {
		return false, errors.New("cannot apply config: config bundle is empty")
	}

	nodeClient, err := n.Client(ctx)
	if err != nil {
		return false, err
	}
	defer nodeClient.Close()

	configBytes, err := n.ConfigProvider().EncodeBytes(encoder.WithComments(encoder.CommentsDisabled), encoder.WithOmitEmpty(true))
	if err != nil {
		return false, err
	}

	logger.Info("dry-run apply")

	// first pass is a dry-run apply
	response, err := nodeClient.MachineService().ApplyConfiguration(ctx, &machine.ApplyConfigurationRequest{
		Data:   configBytes,
		DryRun: true,
		Mode:   mode,
	})
	if err != nil {
		return false, fmt.Errorf("failed to apply machine config: %w", err)
	}

	applyResponse := response.GetMessages()[0]

	// no better way from API than matching on this until
	if strings.HasSuffix(applyResponse.GetModeDetails(), "\nNo changes.") {
		logger.Info("no changes to apply")
		return false, nil
	}

	if len(applyResponse.GetWarnings()) > 0 {
		logger.Warn("dry-run", "warnings", strings.Join(applyResponse.GetWarnings(), ", "))
	}

	if dryRun || n.t.Confirm() {
		if err := n.printDiff(ctx, nodeClient, applyResponse.GetMode(), colored); err != nil {
			return false, err
		}
	}

	// in dry-run mode, signal that changes were detected
	if dryRun {
		return false, ErrDryRunChangesDetected
	}

	// ask for user confirmation
	if n.t.Confirm() {
		if interactive.ConfirmPrompt(fmt.Sprintf("Do you want to apply the above changes to %s (Mode: %s)?", n.Node.Host, applyResponse.GetMode().String())) == 'n' {
			logger.Info("skipping")
			return false, nil
		}
	}

	// actually apply config
	response, err = nodeClient.MachineService().ApplyConfiguration(ctx, &machine.ApplyConfigurationRequest{
		Data: configBytes,
		Mode: mode,
	})
	if err != nil {
		return false, fmt.Errorf("failed to apply machine config: %w", err)
	}

	applyResponse = response.GetMessages()[0]

	logger.Info("applied machine config", "mode", applyResponse.GetMode())

	return true, nil
}

// printDiff prints the apply mode and the changes to the current config of the node.
func (n *Node) printDiff(ctx context.Context, nodeClient *client.Client, mode machine.ApplyConfigurationRequest_Mode, colored bool) error {
	current, err := n.currentConfig(ctx, nodeClient)
	if err != nil {
		return err
	}

	diff, err := n.t.Redactor().Diff(current, n.ConfigProvider())
	if err != nil {
		return fmt.Errorf("failed to create diff: %w", err)
	}

	output := fmt.Sprintf("Mode: %s\n\n%s", mode, diff)
	if colored {
		output = diffcolor.Colorize(output)
	}

	fmt.Println("     " + strings.ReplaceAll(output, "\n", "\n     "))

	return nil
}

// currentConfig returns the machine config the node runs with. It is empty in maintenance mode.
func (n *Node) currentConfig(ctx context.Context, nodeClient *client.Client) (talosconfig.Provider, error) { //nolint:ireturn // Talos only has the interface
	if n.MachineStatus.Stage == runtime.MachineStageMaintenance {
		return container.New()
	}

	machineConfig, err := safe.StateGet[*configresource.MachineConfig](
		ctx, nodeClient.State(),
		resource.NewMetadata(configresource.NamespaceName, configresource.MachineConfigType, configresource.ActiveID, resource.VersionUndefined),
	)
	if err != nil {
		return nil, fmt.Errorf("couldn't get machine config: %w", err)
	}

	return machineConfig.Provider(), nil
}
