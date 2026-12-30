// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package upgrade

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/cosi-project/runtime/pkg/safe"
	"github.com/cosi-project/runtime/pkg/state"
	"github.com/postfinance/topf/internal/progress"
	"github.com/postfinance/topf/internal/topf"
	"github.com/siderolabs/go-kubernetes/kubernetes/nodedrain"
	taloskubeclient "github.com/siderolabs/talos/cmd/talosctl/pkg/talos/kubeclient"
	"github.com/siderolabs/talos/pkg/machinery/constants"
	"github.com/siderolabs/talos/pkg/machinery/resources/k8s"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/util/retry"
	"k8s.io/kubectl/pkg/drain"
)

func newK8sClientset(ctx context.Context, t topf.Topf) (kubernetes.Interface, error) {
	cpClient, err := t.ControlPlaneClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("creating control-plane client: %w", err)
	}

	clientset, err := taloskubeclient.FromTalosClient(ctx, cpClient)

	if cerr := cpClient.Close(); cerr != nil {
		t.Logger().Debug("closing control-plane client", "error", cerr)
	}

	if err != nil {
		return nil, fmt.Errorf("creating kubernetes client: %w", err)
	}

	return clientset, nil
}

// hasKubelet reports whether the node runs a kubelet. Talos creates the
// KubeletConfig resource only if Kubernetes is configured on the node.
func hasKubelet(ctx context.Context, st state.State) (bool, error) {
	_, err := safe.StateGetByID[*k8s.KubeletConfig](ctx, st, k8s.KubeletID)
	if state.IsNotFoundError(err) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("getting kubelet config: %w", err)
	}

	return true, nil
}

// cordonedByTopf reports whether the node was cordoned by drainNode, or by
// talosctl, which sets the same annotation.
func cordonedByTopf(ctx context.Context, node *topf.Node) (bool, error) {
	nodeClient, err := node.Client(ctx)
	if err != nil {
		return false, err
	}
	defer nodeClient.Close()

	statuses, err := safe.StateListAll[*k8s.NodeStatus](ctx, nodeClient.State())
	if err != nil {
		return false, fmt.Errorf("getting kubernetes node status: %w", err)
	}

	// Talos only has the status of its own node, and none without a kubelet
	if statuses.Len() == 0 {
		return false, nil
	}

	status := statuses.Get(0).TypedSpec()
	_, annotated := status.Annotations[constants.AnnotationClientCordonedKey]

	return annotated && status.Unschedulable, nil
}

func drainNode(ctx context.Context, t topf.Topf, opts Options, k8sNodeName string, p progress.Progress) error {
	clientset, err := newK8sClientset(ctx, t)
	if err != nil {
		return fmt.Errorf("creating kubernetes client for drain: %w", err)
	}

	p.Running("draining kubernetes node")

	// the annotation keeps uncordonNode from uncordoning a node cordoned by someone else
	if err := nodedrain.Cordon(ctx, clientset, k8sNodeName, constants.AnnotationClientCordonedKey); err != nil {
		return err
	}

	gracefulErr := drainPods(ctx, clientset, k8sNodeName, opts.DrainTimeout, false, p)
	if gracefulErr == nil {
		p.Done("kubernetes node drained")

		return nil
	}

	if !opts.DeleteIfEvictionFails {
		return fmt.Errorf("draining node: %w", gracefulErr)
	}

	p.Warn(fmt.Sprintf("graceful drain failed, retrying with forced pod deletion: %v", gracefulErr))

	forcedErr := drainPods(ctx, clientset, k8sNodeName, opts.DrainTimeout, true, p)
	if forcedErr != nil {
		return fmt.Errorf("draining node: %w", errors.Join(gracefulErr, forcedErr))
	}

	p.Done("kubernetes node drained (forced)")

	return nil
}

func uncordonNode(ctx context.Context, t topf.Topf, k8sNodeName string, p progress.Progress) error {
	clientset, err := newK8sClientset(ctx, t)
	if err != nil {
		return fmt.Errorf("creating kubernetes client for uncordon: %w", err)
	}

	if err := nodedrain.Uncordon(ctx, clientset, k8sNodeName, constants.AnnotationClientCordonedKey); err != nil {
		p.Fail("uncordoning node failed")

		return err
	}

	p.Done("kubernetes node uncordoned")

	return nil
}

func drainPods(ctx context.Context, clientset kubernetes.Interface, k8sNodeName string, timeout time.Duration, disableEviction bool, p progress.Progress) error {
	drainer := &drain.Helper{
		Ctx:                  ctx,
		Client:               clientset,
		Force:                true,
		GracePeriodSeconds:   -1,
		IgnoreAllDaemonSets:  true,
		DeleteEmptyDirData:   true,
		DisableEviction:      disableEviction,
		EvictErrorRetryDelay: 5 * time.Second,
		Timeout:              timeout,
		Out:                  io.Discard,
		ErrOut:               io.Discard,
		OnPodDeletionOrEvictionStarted: func(pod *corev1.Pod, _ bool) {
			p.Running(fmt.Sprintf("removing pod %s/%s", pod.Namespace, pod.Name))
		},
	}

	if err := drain.RunNodeDrain(drainer, k8sNodeName); err != nil {
		return fmt.Errorf("draining node %q: %w", k8sNodeName, err)
	}

	return nil
}

// setStageMetadata adds the labels, annotations and taints of opts to the node.
func setStageMetadata(ctx context.Context, t topf.Topf, k8sNodeName string, opts Options, p progress.Progress) error {
	clientset, err := newK8sClientset(ctx, t)
	if err != nil {
		return fmt.Errorf("creating kubernetes client for staging: %w", err)
	}

	p.Running("setting labels, annotations and taints")

	// not a patch, as that would replace all taints of the node
	return retry.RetryOnConflict(retry.DefaultBackoff, func() error {
		node, err := clientset.CoreV1().Nodes().Get(ctx, k8sNodeName, metav1.GetOptions{})
		if err != nil {
			return fmt.Errorf("getting node %q: %w", k8sNodeName, err)
		}

		mergeStageMetadata(node, opts)

		if _, err := clientset.CoreV1().Nodes().Update(ctx, node, metav1.UpdateOptions{}); err != nil {
			return fmt.Errorf("updating node %q: %w", k8sNodeName, err)
		}

		return nil
	})
}

// mergeStageMetadata merges the labels, annotations and taints of opts into
// node, without saving it.
func mergeStageMetadata(node *corev1.Node, opts Options) {
	for k, v := range opts.StageLabels {
		metav1.SetMetaDataLabel(&node.ObjectMeta, k, v)
	}

	for k, v := range opts.StageAnnotations {
		metav1.SetMetaDataAnnotation(&node.ObjectMeta, k, v)
	}

	for _, taint := range opts.StageTaints {
		// a node can have only one taint per key and effect
		node.Spec.Taints = slices.DeleteFunc(node.Spec.Taints, func(t corev1.Taint) bool { return t.MatchTaint(&taint) })
		node.Spec.Taints = append(node.Spec.Taints, taint)
	}
}
