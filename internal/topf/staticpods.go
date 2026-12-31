// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package topf

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/cosi-project/runtime/pkg/safe"
	"github.com/cosi-project/runtime/pkg/state"
	"github.com/postfinance/topf/pkg/config"
	"github.com/siderolabs/talos/pkg/machinery/resources/k8s"
	corev1 "k8s.io/api/core/v1"
	k8sruntime "k8s.io/apimachinery/pkg/runtime"
)

// staticPodsPending returns why the node's static pods don't run their
// current manifests yet, or "" if they all do.
//
// Talos updates a StaticPod resource when its manifest changes (e.g. after a
// config apply), but kubelet only picks the change up on its next poll of
// Talos' static pod server and restarts the pod then: tens of seconds later,
// while the node still reports ready. A pod runs its current manifest once
// all its containers started after the manifest's last update.
func (n *Node) staticPodsPending(ctx context.Context, st state.State) (string, error) {
	// Talos can't query kubelet on worker nodes and never reports the status
	// of their static pods
	if n.Node.Role != config.RoleControlPlane {
		return "", nil
	}

	pods, err := safe.StateListAll[*k8s.StaticPod](ctx, st)
	if err != nil {
		return "", fmt.Errorf("couldn't list static pods: %w", err)
	}

	if pods.Len() == 0 {
		return "", nil
	}

	nodename, err := safe.StateGetByID[*k8s.Nodename](ctx, st, k8s.NodenameID)
	if err != nil {
		return "", fmt.Errorf("couldn't get nodename: %w", err)
	}

	var pending []string

	for pod := range pods.All() {
		var manifest corev1.Pod
		if err := k8sruntime.DefaultUnstructuredConverter.FromUnstructured(pod.TypedSpec().Pod, &manifest); err != nil {
			return "", fmt.Errorf("couldn't decode static pod %s: %w", pod.Metadata().ID(), err)
		}

		namespace := manifest.Namespace
		if namespace == "" {
			namespace = corev1.NamespaceDefault // kubelet's default
		}

		// kubelet names a static pod <name>-<nodename>
		id := fmt.Sprintf("%s/%s-%s", namespace, manifest.Name, nodename.TypedSpec().Nodename)

		status, err := safe.StateGetByID[*k8s.StaticPodStatus](ctx, st, id)
		if state.IsNotFoundError(err) {
			pending = append(pending, manifest.Name+": not started")

			continue
		}

		if err != nil {
			return "", fmt.Errorf("couldn't get static pod status %s: %w", id, err)
		}

		var podStatus corev1.PodStatus
		if err := k8sruntime.DefaultUnstructuredConverter.FromUnstructured(status.TypedSpec().PodStatus, &podStatus); err != nil {
			return "", fmt.Errorf("couldn't decode static pod status %s: %w", id, err)
		}

		if reason := staticPodPending(pod.Metadata().Updated(), &podStatus); reason != "" {
			pending = append(pending, manifest.Name+": "+reason)
		}
	}

	return strings.Join(pending, ", "), nil
}

// staticPodPending returns why a static pod whose manifest was last updated
// at updated doesn't run it yet, or "" if it does.
func staticPodPending(updated time.Time, status *corev1.PodStatus) string {
	if status.Phase == corev1.PodSucceeded {
		return "" // ran to completion, like Talos' own readiness check
	}

	ready := false

	for _, c := range status.Conditions {
		if c.Type == corev1.PodReady {
			ready = c.Status == corev1.ConditionTrue
		}
	}

	if !ready {
		return "not ready"
	}

	if len(status.ContainerStatuses) == 0 {
		return "no containers"
	}

	// startedAt has second precision
	updated = updated.Truncate(time.Second)

	for _, c := range status.ContainerStatuses {
		if c.State.Running == nil {
			return c.Name + " not running"
		}

		if c.State.Running.StartedAt.Time.Before(updated) {
			return "waiting for kubelet to restart it with the updated manifest"
		}
	}

	return ""
}
