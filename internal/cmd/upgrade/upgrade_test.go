// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package upgrade

import (
	"log/slog"
	"testing"

	"github.com/cosi-project/runtime/pkg/state"
	"github.com/cosi-project/runtime/pkg/state/impl/inmem"
	"github.com/postfinance/topf/internal/progress"
	talosnodedrain "github.com/siderolabs/talos/cmd/talosctl/pkg/talos/nodedrain"
	"github.com/siderolabs/talos/pkg/machinery/resources/k8s"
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

func TestAddMarksKeepsExisting(t *testing.T) {
	controlPlane := corev1.Taint{Key: "node-role.kubernetes.io/control-plane", Effect: corev1.TaintEffectNoSchedule}
	reboot := corev1.Taint{Key: "example.com/reboot-pending", Value: "v1.15.0", Effect: corev1.TaintEffectNoSchedule}

	node := &corev1.Node{
		ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"zone": "a"}},
		Spec: corev1.NodeSpec{Taints: []corev1.Taint{
			controlPlane,
			{Key: reboot.Key, Value: "v1.14.0", Effect: reboot.Effect},
		}},
	}

	addMarks(node, Options{
		StageLabels:      map[string]string{"reboot": "pending"},
		StageAnnotations: map[string]string{"staged-by": "topf"},
		StageTaints:      []corev1.Taint{reboot},
	})

	require.Equal(t, map[string]string{"zone": "a", "reboot": "pending"}, node.Labels)
	require.Equal(t, map[string]string{"staged-by": "topf"}, node.Annotations)
	require.Equal(t, []corev1.Taint{controlPlane, reboot}, node.Spec.Taints)
}

func TestHasKubelet(t *testing.T) {
	st := state.WrapCore(inmem.NewState())

	// Talos can set the node name without a kubelet
	nodename := k8s.NewNodename(k8s.NamespaceName, k8s.NodenameID)
	nodename.TypedSpec().Nodename = "node1"
	require.NoError(t, st.Create(t.Context(), nodename))

	kubelet, err := hasKubelet(t.Context(), st)
	require.NoError(t, err)
	require.False(t, kubelet)

	require.NoError(t, st.Create(t.Context(), k8s.NewKubeletConfig(k8s.NamespaceName, k8s.KubeletID)))

	kubelet, err = hasKubelet(t.Context(), st)
	require.NoError(t, err)
	require.True(t, kubelet)
}
