// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package upgrade

import (
	"log/slog"
	"testing"

	"github.com/postfinance/topf/internal/progress"
	talosnodedrain "github.com/siderolabs/talos/cmd/talosctl/pkg/talos/nodedrain"
	"github.com/siderolabs/talos/pkg/reporter"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

// TestCordonUncordon asserts that Uncordon reverts cordonNode, but not a
// cordon set by someone else.
func TestCordonUncordon(t *testing.T) {
	for _, tt := range []struct {
		name            string
		alreadyCordoned bool
	}{
		{name: "schedulable node"},
		{name: "already cordoned node", alreadyCordoned: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			clientset := fake.NewClientset(&corev1.Node{
				ObjectMeta: metav1.ObjectMeta{Name: "node1"},
				Spec:       corev1.NodeSpec{Unschedulable: tt.alreadyCordoned},
			})

			unschedulable := func() bool {
				node, err := clientset.CoreV1().Nodes().Get(t.Context(), "node1", metav1.GetOptions{})
				require.NoError(t, err)

				return node.Spec.Unschedulable
			}

			require.NoError(t, cordonNode(t.Context(), clientset, "node1", progress.New(slog.New(slog.DiscardHandler), nil, "node1")))
			require.True(t, unschedulable(), "not cordoned")

			require.NoError(t, talosnodedrain.Uncordon(t.Context(), clientset, "node1", func(reporter.Update) {}))
			require.Equal(t, tt.alreadyCordoned, unschedulable())
		})
	}
}
