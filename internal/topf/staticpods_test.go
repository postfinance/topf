// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package topf

import (
	"testing"
	"time"

	"github.com/cosi-project/runtime/pkg/state"
	"github.com/cosi-project/runtime/pkg/state/impl/inmem"
	"github.com/postfinance/topf/pkg/config"
	"github.com/siderolabs/talos/pkg/machinery/resources/k8s"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestStaticPodPending(t *testing.T) {
	updated := time.Date(2026, 12, 7, 17, 0, 0, 500_000_000, time.UTC)

	status := func(ready bool, started ...time.Time) *corev1.PodStatus {
		s := &corev1.PodStatus{Conditions: []corev1.PodCondition{{Type: corev1.PodReady, Status: corev1.ConditionFalse}}}
		if ready {
			s.Conditions[0].Status = corev1.ConditionTrue
		}

		for _, at := range started {
			s.ContainerStatuses = append(s.ContainerStatuses, corev1.ContainerStatus{
				Name:  "c",
				State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{StartedAt: metav1.NewTime(at)}},
			})
		}

		return s
	}

	tests := []struct {
		name    string
		status  *corev1.PodStatus
		pending bool
	}{
		{"restarted after the update", status(true, updated.Add(25*time.Second)), false},
		{"started in the same second", status(true, updated.Truncate(time.Second)), false},
		{"not restarted yet", status(true, updated.Add(-time.Minute)), true},
		{"one container not restarted yet", status(true, updated.Add(time.Second), updated.Add(-time.Minute)), true},
		{"not ready", status(false, updated.Add(25*time.Second)), true},
		{"no containers", status(true), true},
		{"container waiting", &corev1.PodStatus{
			Conditions:        []corev1.PodCondition{{Type: corev1.PodReady, Status: corev1.ConditionTrue}},
			ContainerStatuses: []corev1.ContainerStatus{{Name: "c", State: corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{}}}},
		}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reason := staticPodPending(updated, tt.status)
			assert.Equal(t, tt.pending, reason != "", "reason: %q", reason)
		})
	}
}

// TestStaticPodsPendingWithoutStatus covers a static pod without a
// StaticPodStatus: not started yet on control planes, never reported on workers.
func TestStaticPodsPendingWithoutStatus(t *testing.T) {
	st := state.WrapCore(inmem.NewState())

	nodename := k8s.NewNodename(k8s.NamespaceName, k8s.NodenameID)
	nodename.TypedSpec().Nodename = "node-1"
	require.NoError(t, st.Create(t.Context(), nodename))

	pod := k8s.NewStaticPod(k8s.NamespaceName, "haproxy")
	pod.TypedSpec().Pod = map[string]any{"metadata": map[string]any{"name": "haproxy"}}
	require.NoError(t, st.Create(t.Context(), pod))

	for role, want := range map[config.NodeRole]string{
		config.RoleControlPlane: "haproxy: not started",
		config.RoleWorker:       "",
	} {
		n := &Node{Node: &config.Node{Role: role}}

		pending, err := n.staticPodsPending(t.Context(), st)
		require.NoError(t, err)
		assert.Equal(t, want, pending, "role %s", role)
	}
}
