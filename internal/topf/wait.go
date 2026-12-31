// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package topf

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/cosi-project/runtime/pkg/safe"
	"github.com/postfinance/topf/internal/progress"
	"github.com/siderolabs/go-retry/retry"
	"github.com/siderolabs/talos/pkg/machinery/api/machine"
	"github.com/siderolabs/talos/pkg/machinery/client"
	"github.com/siderolabs/talos/pkg/machinery/resources/runtime"
)

// WaitUntilStable waits until the talos machine is stable (running and ready) for a given duration.
// Then it runs the stabilization provider, if configured.
func (n *Node) WaitUntilStable(ctx context.Context, p progress.Progress, stabilizationDuration time.Duration) error { //nolint:gocognit // TODO: refactor
	// machine status covers apid, machined, kubelet, etcd, trustd, time, network, service, staticPods, nodeReady
	waitForMachineReady := func(ctx context.Context) error {
		// immediately start watching for machine status events such that we don't miss those between
		// after initial check and starting to watch
		eventChannel := make(chan client.EventResult)

		nodeClient, err := n.Client(ctx)
		if err != nil {
			return retry.ExpectedErrorf("couldn't get client: %w", err)
		}
		defer nodeClient.Close()

		err = nodeClient.EventsWatchV2(ctx, eventChannel)
		if err != nil {
			return retry.ExpectedErrorf("couldn't watch events: %w", err)
		}

		machineStatus, err := safe.ReaderGetByID[*runtime.MachineStatus](ctx, nodeClient.State(), runtime.MachineStatusID)
		if err != nil {
			return retry.ExpectedErrorf("couldn't get machine status: %s", err)
		}

		if machineStatus.TypedSpec().Stage != runtime.MachineStageRunning {
			return retry.ExpectedErrorf("machine not in stage running: %s", machineStatus.TypedSpec().Stage)
		}

		if !machineStatus.TypedSpec().Status.Ready {
			reasons := []string{}
			for _, cond := range machineStatus.TypedSpec().Status.UnmetConditions {
				reasons = append(reasons, fmt.Sprintf("%s: %s", cond.Name, cond.Reason))
			}

			return retry.ExpectedErrorf("machine not ready (%v)", reasons)
		}

		// ready doesn't cover static pods that kubelet hasn't restarted with
		// their updated manifests yet: checked until the end of the window
		staticPodsRolledOut := func() error {
			pending, err := n.staticPodsPending(ctx, nodeClient.State())
			if err != nil {
				return retry.ExpectedError(err)
			}

			if pending != "" {
				p.Running("static pods rolling out: " + pending)

				return retry.ExpectedErrorf("static pods rolling out (%s)", pending)
			}

			return nil
		}

		if err := staticPodsRolledOut(); err != nil {
			return err
		}

		// healthy and rolled out: stay so for the stabilization duration
		stabilizationDeadline := time.After(stabilizationDuration)
		staticPodsTicker := time.NewTicker(2 * time.Second)

		defer staticPodsTicker.Stop()

		p.Running("machine ready, waiting for stabilization...")

		for {
			select {
			case <-stabilizationDeadline:
				// nothing bad happened
				return nil
			case <-staticPodsTicker.C:
				if err := staticPodsRolledOut(); err != nil {
					return err
				}
			case e := <-eventChannel:
				if e.Error != nil {
					return retry.ExpectedErrorf("error event received: %w", e.Error)
				}

				// we're mainly interested in machine status events
				switch msg := e.Event.Payload.(type) {
				case *machine.MachineStatusEvent:
					if msg.GetStage() != machine.MachineStatusEvent_RUNNING {
						return retry.ExpectedErrorf("machine not in stage running: %s", msg.GetStage())
					}

					if !msg.GetStatus().GetReady() {
						reasons := []string{}
						for _, cond := range msg.GetStatus().GetUnmetConditions() {
							reasons = append(reasons, fmt.Sprintf("%s: %s", cond.GetName(), cond.GetReason()))
						}

						return retry.ExpectedErrorf("machine not ready (%v)", reasons)
					}
				default:
					// just for debugging we show unrelated events
					n.t.Logger().With(n.Attrs()).Debug("event", "type", e.Event.TypeURL, "payload", e.Event.Payload)
				}
			}
		}
	}

	if err := retry.Constant(time.Minute*15, retry.WithErrorLogging(n.t.Logger().Enabled(ctx, slog.LevelDebug))).RetryWithContext(ctx, waitForMachineReady); err != nil {
		p.Fail("node didn't stabilize")

		return fmt.Errorf("node %s didn't stabilize: %w", n.Node.Host, err)
	}

	p.Done("node stable")

	return n.runProvider("stabilization", n.t.Config().StabilizationProvider, p)
}

// WaitForMaintenance waits for the talos machine to reach maintenance mode
func (n *Node) WaitForMaintenance(ctx context.Context, logger *slog.Logger) error {
	return retry.Constant(time.Minute*15,
		retry.WithErrorLogging(logger.Enabled(ctx, slog.LevelDebug)),
	).RetryWithContext(ctx, func(ctx context.Context) error {
		nodeClient, err := n.Client(ctx)
		if err != nil {
			return retry.ExpectedErrorf("couldn't get client: %w", err)
		}
		defer nodeClient.Close()

		machineStatus, err := safe.ReaderGetByID[*runtime.MachineStatus](ctx, nodeClient.State(), runtime.MachineStatusID)
		if err != nil {
			return retry.ExpectedErrorf("couldn't get machine status: %s", err)
		}

		if machineStatus.TypedSpec().Stage != runtime.MachineStageMaintenance {
			return retry.ExpectedErrorf("machine not in maintenance mode: %s", machineStatus.TypedSpec().Stage)
		}

		return nil
	})
}
