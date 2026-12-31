// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

package upgrade

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"sync"
	"time"

	"github.com/postfinance/topf/internal/progress"
	"github.com/postfinance/topf/internal/topf"
	"github.com/siderolabs/go-kubernetes/kubernetes/nodedrain"
	taloskubeconfig "github.com/siderolabs/talos/pkg/kubeconfig"
	"github.com/siderolabs/talos/pkg/machinery/constants"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/retry"
	"k8s.io/kubectl/pkg/drain"
)

func newK8sClientset(ctx context.Context, t topf.Topf) (kubernetes.Interface, error) {
	cpClient, err := t.ControlPlaneClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("creating control-plane client: %w", err)
	}
	defer cpClient.Close()

	kubeconfig, err := cpClient.Kubeconfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetching kubeconfig: %w", err)
	}

	// it comes from a node, so it is untrusted
	config, err := taloskubeconfig.LoadAndValidate(kubeconfig)
	if err != nil {
		return nil, err
	}

	restConfig, err := clientcmd.NewDefaultClientConfig(*config, &clientcmd.ConfigOverrides{}).ClientConfig()
	if err != nil {
		return nil, fmt.Errorf("loading kubeconfig: %w", err)
	}

	// the default of 5 requests per second is too low to drain several nodes at once
	restConfig.QPS, restConfig.Burst = 50, 100

	return kubernetes.NewForConfig(restConfig)
}

// uncordonPending reports whether the node has the annotation that drainNode sets
// and uncordonNode removes. talosctl sets the same one.
func uncordonPending(ctx context.Context, clientset kubernetes.Interface, k8sNodeName string) (bool, error) {
	node, err := clientset.CoreV1().Nodes().Get(ctx, k8sNodeName, metav1.GetOptions{})
	if err != nil {
		return false, fmt.Errorf("getting node %q: %w", k8sNodeName, err)
	}

	return metav1.HasAnnotation(node.ObjectMeta, constants.AnnotationClientCordonedKey), nil
}

func drainNode(ctx context.Context, clientset kubernetes.Interface, k8sNodeName string, opts Options, p progress.Progress) error {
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
		return gracefulErr
	}

	p.Warn(fmt.Sprintf("graceful drain failed, retrying with forced pod deletion: %v", gracefulErr))

	forcedErr := drainPods(ctx, clientset, k8sNodeName, opts.DrainTimeout, true, p)
	if forcedErr != nil {
		return errors.Join(gracefulErr, forcedErr)
	}

	p.Done("kubernetes node drained (forced)")

	return nil
}

func uncordonNode(ctx context.Context, clientset kubernetes.Interface, k8sNodeName string, p progress.Progress) error {
	pending, err := uncordonPending(ctx, clientset, k8sNodeName)
	if err != nil {
		p.Fail("uncordoning node failed")

		return err
	}

	// drainNode doesn't set the annotation if the node is already cordoned
	if !pending {
		p.Info("kubernetes node was already cordoned before the upgrade, leaving it cordoned")

		return nil
	}

	if err := nodedrain.Uncordon(ctx, clientset, k8sNodeName, constants.AnnotationClientCordonedKey); err != nil {
		p.Fail("uncordoning node failed")

		return err
	}

	p.Done("kubernetes node uncordoned")

	return nil
}

func drainPods(ctx context.Context, clientset kubernetes.Interface, k8sNodeName string, timeout time.Duration, disableEviction bool, p progress.Progress) error {
	var mu sync.Mutex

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
		// called concurrently, once per pod
		OnPodDeletionOrEvictionStarted: func(pod *corev1.Pod, _ bool) {
			mu.Lock()
			defer mu.Unlock()

			p.Running(fmt.Sprintf("removing pod %s/%s", pod.Namespace, pod.Name))
		},
	}

	if err := drain.RunNodeDrain(drainer, k8sNodeName); err != nil {
		return fmt.Errorf("draining node %q: %w", k8sNodeName, err)
	}

	return nil
}

// setStageMetadata adds the labels, annotations and taints of opts to the node.
func setStageMetadata(ctx context.Context, clientset kubernetes.Interface, k8sNodeName string, opts Options, p progress.Progress) error {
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
