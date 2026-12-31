// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package upgrade

import (
	"log/slog"
	"testing"

	"github.com/postfinance/topf/internal/progress"
	"github.com/siderolabs/talos/pkg/machinery/constants"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func TestMergeStageMetadata(t *testing.T) {
	controlPlane := corev1.Taint{Key: "node-role.kubernetes.io/control-plane", Effect: corev1.TaintEffectNoSchedule}
	reboot := corev1.Taint{Key: "example.com/reboot-pending", Value: "v1.15.0", Effect: corev1.TaintEffectNoSchedule}

	node := &corev1.Node{
		ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"zone": "a"}},
		Spec: corev1.NodeSpec{Taints: []corev1.Taint{
			controlPlane,
			{Key: reboot.Key, Value: "v1.14.0", Effect: reboot.Effect},
		}},
	}

	mergeStageMetadata(node, Options{
		StageLabels:      map[string]string{"reboot": "pending"},
		StageAnnotations: map[string]string{"staged-by": "topf"},
		StageTaints:      []corev1.Taint{reboot},
	})

	require.Equal(t, map[string]string{"zone": "a", "reboot": "pending"}, node.Labels)
	require.Equal(t, map[string]string{"staged-by": "topf"}, node.Annotations)
	require.Equal(t, []corev1.Taint{controlPlane, reboot}, node.Spec.Taints)
}

func TestTaintNodes(t *testing.T) {
	dedicated := corev1.Taint{Key: "dedicated", Value: "db", Effect: corev1.TaintEffectNoSchedule}
	names := []string{"worker-1", "worker-2"}

	clientset := fake.NewClientset(
		&corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: "worker-1"}, Spec: corev1.NodeSpec{Taints: []corev1.Taint{dedicated}}},
		&corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: "worker-2"}, Spec: corev1.NodeSpec{Taints: []corev1.Taint{pendingTaint}}},
	)

	requireTaints := func(name string, want ...corev1.Taint) {
		node, err := clientset.CoreV1().Nodes().Get(t.Context(), name, metav1.GetOptions{})
		require.NoError(t, err)
		require.ElementsMatch(t, want, node.Spec.Taints)
	}

	require.NoError(t, taintNodes(t.Context(), clientset, names))
	requireTaints("worker-1", dedicated, pendingTaint)
	requireTaints("worker-2", pendingTaint)

	require.NoError(t, untaintNodes(t.Context(), clientset, names))
	requireTaints("worker-1", dedicated)
	requireTaints("worker-2")
}

func TestUncordonNode(t *testing.T) {
	const name = "worker-1"

	p := progress.New(slog.New(slog.DiscardHandler), nil, name)

	for _, tc := range []struct {
		name                              string
		annotated, unschedulable, tainted bool
		wantUnfinished, wantUnschedulable bool
	}{
		{name: "cordoned by topf", annotated: true, unschedulable: true, wantUnfinished: true},
		{name: "cordoned by hand", unschedulable: true, wantUnschedulable: true},
		{name: "cordoned by topf, uncordoned by hand", annotated: true, wantUnfinished: true},
		{name: "cordoned by hand, tainted", unschedulable: true, tainted: true, wantUnfinished: true, wantUnschedulable: true},
		{name: "tainted", tainted: true, wantUnfinished: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			node := &corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: name}, Spec: corev1.NodeSpec{Unschedulable: tc.unschedulable}}
			if tc.annotated {
				metav1.SetMetaDataAnnotation(&node.ObjectMeta, constants.AnnotationClientCordonedKey, "true")
			}

			if tc.tainted {
				node.Spec.Taints = []corev1.Taint{pendingTaint}
			}

			clientset := fake.NewClientset(node)

			unfinished, err := upgradeUnfinished(t.Context(), clientset, name)
			require.NoError(t, err)
			require.Equal(t, tc.wantUnfinished, unfinished)

			require.NoError(t, uncordonNode(t.Context(), clientset, name, p))

			node, err = clientset.CoreV1().Nodes().Get(t.Context(), name, metav1.GetOptions{})
			require.NoError(t, err)
			require.Equal(t, tc.wantUnschedulable, node.Spec.Unschedulable)
			require.NotContains(t, node.Annotations, constants.AnnotationClientCordonedKey)
			require.Empty(t, node.Spec.Taints)
		})
	}
}
