// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

//go:build integration

package integration

import (
	"context"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cosi-project/runtime/pkg/resource"
	"github.com/cosi-project/runtime/pkg/safe"
	"github.com/cosi-project/runtime/pkg/state"
	"github.com/postfinance/topf/internal/cmd/apply"
	"github.com/postfinance/topf/internal/cmd/kubeconfig"
	"github.com/postfinance/topf/internal/cmd/talosconfig"
	"github.com/postfinance/topf/internal/topf"
	"github.com/postfinance/topf/pkg/config"
	"github.com/siderolabs/go-kubernetes/kubernetes/ssa"
	"github.com/siderolabs/go-kubernetes/kubernetes/upgrade"
	"github.com/siderolabs/go-retry/retry"
	"github.com/siderolabs/talos/pkg/cluster"
	kubeupgrade "github.com/siderolabs/talos/pkg/cluster/kubernetes"
	"github.com/siderolabs/talos/pkg/machinery/api/machine"
	"github.com/siderolabs/talos/pkg/machinery/client"
	clientconfig "github.com/siderolabs/talos/pkg/machinery/client/config"
	"github.com/siderolabs/talos/pkg/machinery/config/configpatcher"
	"github.com/siderolabs/talos/pkg/machinery/config/encoder"
	"github.com/siderolabs/talos/pkg/machinery/constants"
	configresource "github.com/siderolabs/talos/pkg/machinery/resources/config"
	"github.com/siderolabs/talos/pkg/machinery/resources/k8s"
	"github.com/siderolabs/talos/pkg/machinery/resources/runtime"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	k8sruntime "k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

// bootstrap installs and bootstraps version on maintenance nodes; a dry-run
// before must report changes.
func bootstrap(t *testing.T, env *Env, version string) {
	t.Helper()

	err := apply.Execute(t.Context(), env.Runtime(t, version), apply.Options{
		DryRun: true,
		Mode:   machine.ApplyConfigurationRequest_AUTO,
	})
	require.ErrorIs(t, err, topf.ErrDryRunChangesDetected, "dry-run against unconfigured nodes must report changes")

	require.NoError(t, env.Install(t.Context(), t, version), "install failed")
	assertState(t, env, State{Running, version}, "did not boot the installed version")
}

// applyClean applies the config of rt; a dry-run afterwards must be clean.
func applyClean(t *testing.T, rt topf.Topf) {
	t.Helper()

	err := apply.Execute(t.Context(), rt, apply.Options{
		StabilizationDuration: stabilization,
		Mode:                  machine.ApplyConfigurationRequest_AUTO,
	})
	require.NoError(t, err, "apply failed")

	err = apply.Execute(t.Context(), rt, apply.Options{DryRun: true, Mode: machine.ApplyConfigurationRequest_AUTO})
	require.NoError(t, err, "dry-run after apply must report no changes")
}

func assertState(t *testing.T, env *Env, want State, msg string) {
	t.Helper()

	cur, err := env.observe(t.Context(), env.Runtime(t, want.Version))
	require.NoError(t, err)
	require.Equal(t, want, cur, msg)
}

func waitForNodeLabel(t *testing.T, rt topf.Topf, key, value string, want int) {
	t.Helper()

	ctx := t.Context()

	err := retry.Constant(2*time.Minute, retry.WithUnits(5*time.Second)).RetryWithContext(ctx, func(ctx context.Context) error {
		labeled, err := labeledNodes(ctx, rt, key, value)
		if err != nil {
			return retry.ExpectedError(err)
		}

		if labeled != want {
			return retry.ExpectedErrorf("%d/%d nodes carry label %s=%s", labeled, want, key, value)
		}

		return nil
	})
	require.NoErrorf(t, err, "label %s=%s did not reach %d nodes within 2 minutes", key, value, want)
}

func labeledNodes(ctx context.Context, rt topf.Topf, key, value string) (int, error) {
	clientset, err := kubeClient(ctx, rt)
	if err != nil {
		return 0, err
	}

	nodes, err := clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return 0, err
	}

	labeled := 0

	for i := range nodes.Items {
		if nodes.Items[i].Labels[key] == value {
			labeled++
		}
	}

	return labeled, nil
}

func kubeClient(ctx context.Context, rt topf.Topf) (*kubernetes.Clientset, error) {
	cfg, err := kubeconfig.Generate(rt, kubeconfig.DefaultUser, []string{kubeconfig.DefaultGroup}, 1*time.Hour)
	if err != nil {
		return nil, err
	}

	restConfig, err := clientcmd.NewDefaultClientConfig(*cfg, &clientcmd.ConfigOverrides{}).ClientConfig()
	if err != nil {
		return nil, err
	}

	clientset, err := kubernetes.NewForConfig(restConfig)
	if err != nil {
		return nil, err
	}

	// probe the connection; callers poll on errors
	_, err = clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{Limit: 1})
	if err != nil {
		return nil, err
	}

	return clientset, nil
}

// setKubeconfig points KUBECONFIG to an admin kubeconfig for the cluster.
func setKubeconfig(t *testing.T, rt topf.Topf) {
	t.Helper()

	cfg, err := kubeconfig.Generate(rt, kubeconfig.DefaultUser, []string{kubeconfig.DefaultGroup}, 1*time.Hour)
	require.NoError(t, err)

	path := filepath.Join(t.TempDir(), "kubeconfig")
	require.NoError(t, clientcmd.WriteToFile(*cfg, path))
	t.Setenv("KUBECONFIG", path)
}

// setHealthcheckProvider sets the healthcheckProvider for runtimes built from
// env. The returned func returns the arguments of each call so far; the
// script must append them to HEALTHCHECK_LOG.
func setHealthcheckProvider(t *testing.T, env *Env, path string) func() []string {
	t.Helper()

	log := filepath.Join(t.TempDir(), "calls")
	t.Setenv("HEALTHCHECK_LOG", log)

	// topf.yaml is written to a temporary directory
	path, err := filepath.Abs(path)
	require.NoError(t, err)

	env.base["healthcheckProvider"] = path

	return func() []string {
		content, err := os.ReadFile(log)
		require.NoError(t, err, "healthcheck provider was not called")

		return strings.Split(strings.TrimSpace(string(content)), "\n")
	}
}

// nodeClient returns a Talos client for host, closed when t ends.
func nodeClient(t *testing.T, rt topf.Topf, host string) *client.Client {
	t.Helper()

	nodes, err := rt.FilteredNodes(t.Context())
	require.NoError(t, err)

	for _, n := range nodes {
		if n.Node.Host == host {
			c, err := n.Client(t.Context())
			require.NoError(t, err)
			t.Cleanup(func() { _ = c.Close() })

			return c
		}
	}

	t.Fatalf("node %s not found", host)

	return nil
}

// sysctl returns the value Talos set for the sysctl key on host, or "" if
// Talos does not manage it.
func sysctl(t *testing.T, rt topf.Topf, host, key string) string {
	t.Helper()

	c := nodeClient(t, rt, host)

	st, err := safe.StateGetByID[*runtime.KernelParamStatus](t.Context(), c.State(), "proc.sys."+key)
	if state.IsNotFoundError(err) {
		return ""
	}

	require.NoError(t, err)

	return st.TypedSpec().Current
}

// patchNodeConfig applies a strategic merge patch to the config on host,
// bypassing topf, like talosctl patch machineconfig.
func patchNodeConfig(t *testing.T, rt topf.Topf, host, patch string) {
	t.Helper()

	c := nodeClient(t, rt, host)

	mc, err := safe.StateGet[*configresource.MachineConfig](t.Context(), c.State(),
		resource.NewMetadata(configresource.NamespaceName, configresource.MachineConfigType, configresource.ActiveID, resource.VersionUndefined))
	require.NoError(t, err)

	p, err := configpatcher.LoadPatch([]byte(patch))
	require.NoError(t, err)

	out, err := configpatcher.Apply(configpatcher.WithConfig(mc.Provider()), []configpatcher.Patch{p})
	require.NoError(t, err)

	data, err := out.Bytes()
	require.NoError(t, err)

	_, err = c.ApplyConfiguration(t.Context(), &machine.ApplyConfigurationRequest{Data: data, Mode: machine.ApplyConfigurationRequest_NO_REBOOT})
	require.NoError(t, err, "failed to patch the config on %s", host)
}

// etcdMembers returns the number of etcd members, as seen by the first node.
func etcdMembers(t *testing.T, rt topf.Topf) int {
	t.Helper()

	resp, err := nodeClient(t, rt, "controlplane-1").EtcdMemberList(t.Context(), &machine.EtcdMemberListRequest{})
	require.NoError(t, err)
	require.NotEmpty(t, resp.GetMessages())

	return len(resp.GetMessages()[0].GetMembers())
}

// staticPodStatus returns the status of the static pod name on host, as
// kubelet reports it to Talos.
func staticPodStatus(t *testing.T, rt topf.Topf, host, name string) *corev1.PodStatus {
	t.Helper()

	c := nodeClient(t, rt, host)

	nodename, err := safe.StateGetByID[*k8s.Nodename](t.Context(), c.State(), k8s.NodenameID)
	require.NoError(t, err)

	st, err := safe.StateGetByID[*k8s.StaticPodStatus](t.Context(), c.State(), "kube-system/"+name+"-"+nodename.TypedSpec().Nodename)
	require.NoError(t, err)

	var status corev1.PodStatus
	require.NoError(t, k8sruntime.DefaultUnstructuredConverter.FromUnstructured(st.TypedSpec().PodStatus, &status))

	return &status
}

func containerIDs(s *corev1.PodStatus) []string {
	var ids []string
	for _, c := range s.ContainerStatuses {
		ids = append(ids, c.ContainerID)
	}

	return ids
}

func podReady(s *corev1.PodStatus) bool {
	for _, c := range s.Conditions {
		if c.Type == corev1.PodReady {
			return c.Status == corev1.ConditionTrue
		}
	}

	return false
}

// forward forwards connections from a local port to target, until t ends. It
// returns the local address and the number of connections.
func forward(t *testing.T, target string) (string, *atomic.Int64) {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { _ = ln.Close() })

	var count atomic.Int64

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}

			count.Add(1)

			go func() {
				defer conn.Close()

				upstream, err := net.Dial("tcp", target)
				if err != nil {
					return
				}
				defer upstream.Close()

				go io.Copy(upstream, conn)

				io.Copy(conn, upstream)
			}()
		}
	}()

	return ln.Addr().String(), &count
}

// upgradeKubernetes runs what talosctl upgrade-k8s --from from --to to runs,
// with its defaults, through a talosconfig from topf talosconfig and the first
// control plane as the node, like docs/kubernetes-upgrade.md.
func upgradeKubernetes(t *testing.T, rt topf.Topf, from, to string) {
	t.Helper()

	raw, err := talosconfig.Generate(rt, []string{string(talosconfig.DefaultRole)}, time.Hour)
	require.NoError(t, err)

	cfg, err := clientconfig.FromBytes(raw)
	require.NoError(t, err)

	c, err := client.New(t.Context(), client.WithConfig(cfg))
	require.NoError(t, err)

	provider := &cluster.ConfigClientProvider{DefaultClient: c}
	t.Cleanup(func() { _ = provider.Close() })

	state := struct {
		cluster.ClientProvider
		cluster.K8sProvider
	}{
		ClientProvider: provider,
		K8sProvider:    &cluster.KubernetesClient{ClientProvider: provider},
	}

	path, err := upgrade.NewPath(from, to)
	require.NoError(t, err)

	var controlPlane string

	for _, n := range rt.Config().Nodes {
		if n.Role == config.RoleControlPlane {
			controlPlane = n.Address()

			break
		}
	}

	ctx := client.WithNode(t.Context(), controlPlane)

	err = kubeupgrade.Upgrade(ctx, &state, kubeupgrade.UpgradeOptions{
		Path:                   path,
		LogOutput:              testWriter{t},
		PrePullImages:          true,
		UpgradeKubelet:         true,
		EncoderOpt:             encoder.WithComments(encoder.CommentsDocs | encoder.CommentsExamples),
		KubeletImage:           constants.KubeletImage,
		APIServerImage:         constants.KubernetesAPIServerImage,
		ControllerManagerImage: constants.KubernetesControllerManagerImage,
		SchedulerImage:         constants.KubernetesSchedulerImage,
		ProxyImage:             constants.KubeProxyImage,
		ReconcileTimeout:       5 * time.Minute,
		InventoryPolicy:        ssa.InventoryPolicyAdoptIfNoInventory,
	})
	require.NoErrorf(t, err, "Kubernetes upgrade from %s to %s failed", from, to)
}

// testWriter writes each line of the upgrade log to the test log.
type testWriter struct{ t *testing.T }

func (w testWriter) Write(p []byte) (int, error) {
	w.t.Log(strings.TrimRight(string(p), "\n"))

	return len(p), nil
}
