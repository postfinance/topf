// Copyright 2026 PostFinance AG
// SPDX-License-Identifier: MIT

//go:build integration

package integration

// Each test first brings the cluster into the state it needs, so any one can
// run alone:
//
//	task e2e -- -run '^TestUpgrade$'
//
// Tests run in source order, which keeps a full run cheap: read-only tests,
// then config changes (the next Ensure reverts them), then lifecycle steps.
// Never use t.Parallel: all tests share one cluster.

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"testing"

	"github.com/blang/semver/v4"
	"github.com/cosi-project/runtime/pkg/safe"
	"github.com/postfinance/topf/internal/cmd/apply"
	"github.com/postfinance/topf/internal/cmd/reset"
	"github.com/postfinance/topf/internal/cmd/upgrade"
	"github.com/postfinance/topf/internal/topf"
	"github.com/siderolabs/go-kubernetes/kubernetes/nodedrain"
	talosnodedrain "github.com/siderolabs/talos/cmd/talosctl/pkg/talos/nodedrain"
	"github.com/siderolabs/talos/pkg/machinery/api/machine"
	"github.com/siderolabs/talos/pkg/machinery/constants"
	"github.com/siderolabs/talos/pkg/machinery/resources/runtime"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// TestBootstrapPrevious installs the previous minor on fresh ISO-booted nodes.
func TestBootstrapPrevious(t *testing.T) {
	env := newEnv(t)
	env.Ensure(t, State{Maintenance, env.PreviousVersion})

	bootstrap(t, env, env.PreviousVersion)
}

// TestUpgrade upgrades from the previous to the current minor, then applies
// the config as a user would: first in the previous minor's format with
// configVersion, then with the current minor's documents. The healthcheck
// provider must run once after each node.
func TestUpgrade(t *testing.T) {
	env := newEnv(t)
	env.Ensure(t, State{Running, env.PreviousVersion})

	setKubeconfig(t, env.Runtime(t, env.PreviousVersion))
	calls := setHealthcheckProvider(t, env, healthcheckPath)

	stabilizationProvider, err := filepath.Abs(stabilizationPath)
	require.NoError(t, err)
	env.base["stabilizationProvider"] = stabilizationProvider

	require.NoError(t, env.Upgrade(t.Context(), t, env.CurrentVersion), "upgrade failed")
	require.Equal(t, []string{
		"stabilization topf-e2e controlplane-1 cordoned=1 pending=4",
		"healthcheck topf-e2e controlplane-1",
		"stabilization topf-e2e controlplane-2 cordoned=1 pending=3",
		"healthcheck topf-e2e controlplane-2",
		"stabilization topf-e2e controlplane-3 cordoned=1 pending=2",
		"healthcheck topf-e2e controlplane-3",
		"stabilization topf-e2e worker-1 cordoned=1 pending=1",
		"healthcheck topf-e2e worker-1",
	}, calls(), "provider calls")
	assertState(t, env, State{Running, env.CurrentVersion}, "not on the current version")

	env.base["configVersion"] = minor(env.PreviousVersion)
	applyClean(t, env.Runtime(t, env.CurrentVersion))

	delete(env.base, "configVersion")
	applyClean(t, env.Runtime(t, env.CurrentVersion))
}

// TestUpgradeIdempotent asserts an upgrade to the running version is a no-op.
func TestUpgradeIdempotent(t *testing.T) {
	env := newEnv(t)
	env.Ensure(t, State{Running, env.CurrentVersion})

	rt := env.Runtime(t, env.CurrentVersion)
	err := upgrade.Execute(t.Context(), rt, upgrade.Options{DryRun: true, Drain: true})
	require.NoError(t, err, "dry-run must plan no upgrade")

	require.NoError(t, env.Upgrade(t.Context(), t, env.CurrentVersion), "upgrade failed")
	assertState(t, env, State{Running, env.CurrentVersion}, "upgrade changed the version")
}

// TestUpgradeRerun runs an upgrade again after a failed one left an upgraded
// node cordoned: it must repeat the checks of that node and only then uncordon it.
func TestUpgradeRerun(t *testing.T) {
	env := newEnv(t)
	env.Ensure(t, State{Running, env.CurrentVersion})

	const host = "controlplane-2"

	rt := env.Runtime(t, env.CurrentVersion)
	setKubeconfig(t, rt)

	nodeName, err := talosnodedrain.GetKubernetesNodeName(t.Context(), nodeClient(t, rt, host))
	require.NoError(t, err)

	clientset, err := kubeClient(t.Context(), rt)
	require.NoError(t, err)
	require.NoError(t, nodedrain.Cordon(t.Context(), clientset, nodeName, constants.AnnotationClientCordonedKey))

	nodeSpec := func() corev1.NodeSpec {
		node, err := clientset.CoreV1().Nodes().Get(t.Context(), nodeName, metav1.GetOptions{})
		require.NoError(t, err)

		return node.Spec
	}

	err = upgrade.Execute(t.Context(), rt, upgrade.Options{DryRun: true, Drain: true})
	require.ErrorIs(t, err, topf.ErrDryRunChangesDetected, "dry-run must detect the cordoned node")

	failing := filepath.Join(t.TempDir(), "fail.sh")
	require.NoError(t, os.WriteFile(failing, []byte("#!/bin/sh\nexit 1\n"), 0o700))

	calls := setHealthcheckProvider(t, env, healthcheckPath)

	env.base["stabilizationProvider"] = failing
	require.ErrorContains(t, env.Upgrade(t.Context(), t, env.CurrentVersion), "stabilization provider failed for node "+host)
	require.True(t, nodeSpec().Unschedulable, "uncordoned despite the failed check")
	require.NotContains(t, fmt.Sprint(nodeSpec().Taints), "topf/upgrade-pending", "still tainted after the failed upgrade")

	stabilizationProvider, err := filepath.Abs(stabilizationPath)
	require.NoError(t, err)
	env.base["stabilizationProvider"] = stabilizationProvider

	require.NoError(t, env.Upgrade(t.Context(), t, env.CurrentVersion), "upgrade failed")
	require.Equal(t, []string{
		"stabilization topf-e2e controlplane-2 cordoned=1 pending=1",
		"healthcheck topf-e2e controlplane-2",
	}, calls(), "provider calls")
	require.False(t, nodeSpec().Unschedulable, "still cordoned")
}

// TestDryRunClean asserts a dry-run after an apply reports no changes.
func TestDryRunClean(t *testing.T) {
	env := newEnv(t)
	env.Ensure(t, State{Running, env.CurrentVersion})

	applyClean(t, env.Runtime(t, env.CurrentVersion))
}

// TestPatchLayers asserts each patch layer reaches exactly its nodes. Each
// layer sets a sysctl in the base patches (*/10-layers.yaml, all/11-*.tpl).
func TestPatchLayers(t *testing.T) {
	env := newEnv(t)
	env.Ensure(t, State{Running, env.CurrentVersion})

	rt := env.Runtime(t, env.CurrentVersion)

	for _, tc := range []struct{ key, cp1, cp2, cp3, worker string }{
		{"fs.inotify.max_user_watches", "100001", "100001", "100001", "100001"}, // all
		{"fs.inotify.max_queued_events", "100002", "100002", "100002", ""},      // control-plane
		{"kernel.keys.maxbytes", "200003", "", "", ""},                          // class special
		{"kernel.keys.maxkeys", "2004", "2001", "2001", "2001"},                 // node overrides all
		{"net.core.netdev_max_backlog", "", "1005", "", ""},                     // template, node data
	} {
		for host, want := range map[string]string{"controlplane-1": tc.cp1, "controlplane-2": tc.cp2, "controlplane-3": tc.cp3, "worker-1": tc.worker} {
			require.Equalf(t, want, sysctl(t, rt, host, tc.key), "%s on %s", tc.key, host)
		}
	}
}

// TestDriftReverted patches a node behind topf's back: a dry-run must detect
// it and apply must revert it.
func TestDriftReverted(t *testing.T) {
	env := newEnv(t)
	env.Ensure(t, State{Running, env.CurrentVersion})

	rt := env.Runtime(t, env.CurrentVersion)
	patchNodeConfig(t, rt, "controlplane-2", `machine:
  sysctls:
    net.core.somaxconn: "4097"
`)

	err := apply.Execute(t.Context(), rt, apply.Options{DryRun: true, Mode: machine.ApplyConfigurationRequest_AUTO})
	require.ErrorIs(t, err, topf.ErrDryRunChangesDetected, "dry-run must detect the drift")

	applyClean(t, rt)
}

// TestRedactedDiff checks that the diff shows changes of and around secrets, but not
// the secrets: in a marked field, in a field that Talos knows, and from vals.
func TestRedactedDiff(t *testing.T) {
	env := newEnv(t)
	env.Ensure(t, State{Running, env.CurrentVersion})

	secrets := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(secrets, "password"), []byte("vals-secret"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(secrets, "json"), []byte("{\n  \"key\": \"json-secret\"\n}"), 0o600))

	patch := func(state string) Patch {
		return Patch{Path: "all/90-redact.yaml", Content: `machine:
  env:
    TOPF_REDACT: https://admin:ref+file://` + secrets + `/password+@` + state + `.example.com
  files:
    - path: /var/etc/topf-redact
      op: create
      permissions: 0o600
      content: | # topf:redact
        [auth]
        token = ` + state + `-secret
---
apiVersion: v1alpha1
kind: RegistryAuthConfig
name: topf-redact.example.com
username: topf
password: ` + state + `-secret
---
apiVersion: v1alpha1
kind: ExtensionServiceConfig
name: topf-redact
configFiles:
  - mountPath: /etc/topf-redact
    content: |
      state = ` + state + `
      ref+file://` + secrets + `/json
      end
`}
	}

	applyClean(t, env.Runtime(t, env.CurrentVersion, patch("old")))

	stdout := os.Stdout
	out, err := os.Create(filepath.Join(t.TempDir(), "stdout"))
	require.NoError(t, err)

	os.Stdout = out
	rt := env.Runtime(t, env.CurrentVersion, patch("new"))
	err = apply.Execute(t.Context(), rt, apply.Options{DryRun: true, Mode: machine.ApplyConfigurationRequest_AUTO})
	os.Stdout = stdout

	require.ErrorIs(t, err, topf.ErrDryRunChangesDetected)

	diff, err := os.ReadFile(out.Name())
	require.NoError(t, err)

	for _, want := range []string{
		"-        - content: <redacted>\n",
		"+        - content: <redacted>\n",
		"-password: <redacted>\n",
		"+password: <redacted>\n",
		"-        TOPF_REDACT: https://admin:<redacted>@old.example.com\n",
		"+        TOPF_REDACT: https://admin:<redacted>@new.example.com\n",
		"-        state = old\n",
		"+        state = new\n",
		"         <redacted>\n",
	} {
		require.Contains(t, string(diff), want)
	}

	require.NotContains(t, string(diff), "-secret")
}

// TestNodesFilter applies a patch to one node only; the others stay untouched.
func TestNodesFilter(t *testing.T) {
	env := newEnv(t)
	env.Ensure(t, State{Running, env.CurrentVersion})

	patch := Patch{Path: "all/50-filter.yaml", Content: `machine:
  sysctls:
    kernel.keys.gc_delay: "301"
`}

	applyClean(t, env.FilteredRuntime(t, env.CurrentVersion, "^controlplane-2$", patch))

	for _, host := range []string{"controlplane-1", "controlplane-3", "worker-1"} {
		rt := env.FilteredRuntime(t, env.CurrentVersion, "^"+host+"$", patch)
		err := apply.Execute(t.Context(), rt, apply.Options{DryRun: true, Mode: machine.ApplyConfigurationRequest_AUTO})
		require.ErrorIsf(t, err, topf.ErrDryRunChangesDetected, "%s must not have been patched", host)
	}

	rt := env.Runtime(t, env.CurrentVersion, patch)
	require.Equal(t, "301", sysctl(t, rt, "controlplane-2", "kernel.keys.gc_delay"))
}

// TestHealthcheckProviderFailure applies a patch to all nodes with a failing
// healthcheck provider: apply must stop after the first node.
func TestHealthcheckProviderFailure(t *testing.T) {
	env := newEnv(t)
	env.Ensure(t, State{Running, env.CurrentVersion})

	script := filepath.Join(t.TempDir(), "fail.sh")
	require.NoError(t, os.WriteFile(script, []byte("#!/bin/sh\necho \"$*\" >> \"$HEALTHCHECK_LOG\"\nexit 1\n"), 0o700))

	calls := setHealthcheckProvider(t, env, script)

	const key = "kernel.keys.root_maxkeys"

	rt := env.Runtime(t, env.CurrentVersion, Patch{Path: "all/50-healthcheck.yaml", Content: `machine:
  sysctls:
    kernel.keys.root_maxkeys: "1000001"
`})

	err := apply.Execute(t.Context(), rt, apply.Options{
		StabilizationDuration: stabilization,
		Mode:                  machine.ApplyConfigurationRequest_AUTO,
	})
	require.ErrorContains(t, err, "healthcheck provider failed for node controlplane-1")
	require.Equal(t, []string{"healthcheck topf-e2e controlplane-1"}, calls(), "healthcheck provider calls")

	for host, want := range map[string]string{"controlplane-1": "1000001", "controlplane-2": "", "controlplane-3": "", "worker-1": ""} {
		require.Equalf(t, want, sysctl(t, rt, host, key), "%s on %s", key, host)
	}
}

// TestTalosEndpoints reaches the nodes through controlplane-1 as
// talosEndpoints, except controlplane-3, whose own endpoint takes precedence.
// Both are local forwards counting their connections. A patch for
// controlplane-2 must reach exactly that node, through unary and streaming
// requests. If the talosEndpoints fail, as for nodes in maintenance mode, the
// client falls back to the node's address.
func TestTalosEndpoints(t *testing.T) {
	env := newEnv(t)
	env.Ensure(t, State{Running, env.CurrentVersion})

	nodes := map[string]map[string]any{}

	baseNodes, ok := env.base["nodes"].([]any)
	require.True(t, ok)

	for _, n := range baseNodes {
		node, ok := n.(map[string]any)
		require.True(t, ok)

		nodes[fmt.Sprint(node["host"])] = node
	}

	talosEndpoint, viaTalosEndpoint := forward(t, net.JoinHostPort(fmt.Sprint(nodes["controlplane-1"]["ip"]), "50000"))
	ownEndpoint, viaOwnEndpoint := forward(t, net.JoinHostPort(fmt.Sprint(nodes["controlplane-3"]["ip"]), "50000"))

	env.base["talosEndpoints"] = []any{talosEndpoint}
	nodes["controlplane-3"]["endpoint"] = ownEndpoint

	const key = "kernel.keys.root_maxbytes"

	patch := Patch{Path: "node/controlplane-2/50-routed.yaml", Content: `machine:
  sysctls:
    kernel.keys.root_maxbytes: "25000001"
`}

	applyClean(t, env.Runtime(t, env.CurrentVersion, patch))

	// one node at a time, to see which forward each one uses
	for _, tc := range []struct {
		host, want  string
		ownEndpoint bool
	}{
		{"controlplane-1", "", false},
		{"controlplane-2", "25000001", false},
		{"controlplane-3", "", true},
		{"worker-1", "", false},
	} {
		viaTalos, viaOwn := viaTalosEndpoint.Load(), viaOwnEndpoint.Load()

		rt := env.FilteredRuntime(t, env.CurrentVersion, "^"+tc.host+"$", patch)
		c := nodeClient(t, rt, tc.host)

		// the client silently falls back to the node's address if routing fails
		wantEndpoint := talosEndpoint
		if tc.ownEndpoint {
			wantEndpoint = ownEndpoint
		}

		require.Equalf(t, []string{wantEndpoint}, c.GetEndpoints(), "endpoint of %s", tc.host)

		// unary request (COSI get)
		require.Equalf(t, tc.want, sysctl(t, rt, tc.host, key), "%s on %s", key, tc.host)

		// streaming request (COSI list): must be routed like the unary one
		params, err := safe.StateListAll[*runtime.KernelParamStatus](t.Context(), c.State())
		require.NoErrorf(t, err, "streaming request to %s failed", tc.host)

		var streamed string
		if p, ok := params.Find(func(p *runtime.KernelParamStatus) bool { return p.Metadata().ID() == "proc.sys."+key }); ok {
			streamed = p.TypedSpec().Current
		}

		require.Equalf(t, tc.want, streamed, "%s on %s, streamed", key, tc.host)

		require.Equalf(t, !tc.ownEndpoint, viaTalosEndpoint.Load() > viaTalos, "%s through talosEndpoints", tc.host)
		require.Equalf(t, tc.ownEndpoint, viaOwnEndpoint.Load() > viaOwn, "%s through its own endpoint", tc.host)
	}

	// unreachable talosEndpoints: the client falls back to the node's address
	closed, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	require.NoError(t, closed.Close())

	env.base["talosEndpoints"] = []any{closed.Addr().String()}

	const host = "controlplane-2"

	rt := env.FilteredRuntime(t, env.CurrentVersion, "^"+host+"$", patch)
	require.Equal(t, []string{fmt.Sprint(nodes[host]["ip"])}, nodeClient(t, rt, host).GetEndpoints(), "no fallback to the node's address")
	require.Equal(t, "25000001", sysctl(t, rt, host, key))
}

// TestStaticPodRollout changes a static pod's manifest on one node: apply
// must return only after kubelet restarted the pod with it. kubelet picks up
// the change tens of seconds later, while the node still reports ready.
func TestStaticPodRollout(t *testing.T) {
	env := newEnv(t)
	env.Ensure(t, State{Running, env.CurrentVersion})

	const host = "controlplane-3"

	rt := env.FilteredRuntime(t, env.CurrentVersion, "^"+host+"$", Patch{Path: "all/50-scheduler.yaml", Content: `apiVersion: v1alpha1
kind: KubeSchedulerConfig
extraArgs:
    v: "2"
`})

	before := staticPodStatus(t, rt, host, "kube-scheduler")
	applyClean(t, rt)
	after := staticPodStatus(t, rt, host, "kube-scheduler")

	require.NotEqual(t, containerIDs(before), containerIDs(after), "apply returned before kubelet restarted kube-scheduler")
	require.True(t, podReady(after), "kube-scheduler not ready after apply")
}

// TestLabelPatch applies a new patch and asserts its label reaches the
// Kubernetes nodes.
func TestLabelPatch(t *testing.T) {
	env := newEnv(t)
	env.Ensure(t, State{Running, env.CurrentVersion})

	rt := env.Runtime(t, env.CurrentVersion, Patch{
		Path: "all/01-e2e-label.yaml",
		Content: `---
apiVersion: v1alpha1
kind: KubeNodeConfig
labels:
    topf.e2e: works
`,
	})

	err := apply.Execute(t.Context(), rt, apply.Options{DryRun: true, Mode: machine.ApplyConfigurationRequest_AUTO})
	require.ErrorIs(t, err, topf.ErrDryRunChangesDetected, "dry-run must detect the label patch")

	applyClean(t, rt)
	waitForNodeLabel(t, rt, "topf.e2e", "works", env.Nodes)
}

// TestNodeRejoin replaces a control plane: a graceful reset removes it from
// etcd and it boots the installed version into maintenance; an apply makes it
// rejoin.
func TestNodeRejoin(t *testing.T) {
	env := newEnv(t)
	env.Ensure(t, State{Running, env.CurrentVersion})

	const host = "controlplane-3"

	members := etcdMembers(t, env.Runtime(t, env.CurrentVersion))

	rt := env.FilteredRuntime(t, env.CurrentVersion, "^"+host+"$")
	err := reset.Execute(t.Context(), rt, reset.Options{
		WipeMode:           machine.ResetRequest_ALL,
		SystemLabelsToWipe: []string{"STATE", "EPHEMERAL"},
		Graceful:           true,
		Reboot:             true,
		WaitForMaintenance: true,
	})
	require.NoError(t, err, "reset failed")

	nodes, err := rt.FilteredNodes(t.Context())
	require.NoError(t, err)
	require.Len(t, nodes, 1)
	require.Equal(t, State{Maintenance, env.CurrentVersion}, stateOf(nodes[0]), "did not boot the installed version from disk")
	require.Equal(t, members-1, etcdMembers(t, env.Runtime(t, env.CurrentVersion)), "%s did not leave etcd", host)

	require.NoError(t, env.Install(t.Context(), t, env.CurrentVersion), "rejoin failed")
	require.Equal(t, members, etcdMembers(t, env.Runtime(t, env.CurrentVersion)), "%s did not rejoin etcd", host)
}

// TestKubernetesUpgrade upgrades Kubernetes as docs/kubernetes-upgrade.md
// describes: talosctl upgrade-k8s, then kubernetesVersion in topf.yaml. Then
// a dry-run must be clean, and with the old version it must detect the
// downgrade. The target is the Kubernetes version of the Talos machinery, the
// default of talosctl upgrade-k8s --to.
//
// It runs last: the setup of every other test wipes a cluster on another
// Kubernetes version than the base config.
func TestKubernetesUpgrade(t *testing.T) {
	env := newEnv(t)
	env.Ensure(t, State{Running, env.CurrentVersion})

	from := env.KubernetesVersion
	to := normalizeVersion(constants.DefaultKubernetesVersion)

	fromV, err := semver.ParseTolerant(from)
	require.NoError(t, err)
	toV, err := semver.ParseTolerant(to)
	require.NoError(t, err)
	require.Equalf(t, []uint64{fromV.Major, fromV.Minor + 1}, []uint64{toV.Major, toV.Minor},
		"kubernetesVersion %s in test/e2e/topf.yaml must be one minor before %s, the default of Talos %s", from, to, env.CurrentVersion)

	env.base["kubernetesVersion"] = to
	err = apply.Execute(t.Context(), env.Runtime(t, env.CurrentVersion), apply.Options{DryRun: true, Mode: machine.ApplyConfigurationRequest_AUTO})
	require.ErrorIs(t, err, topf.ErrDryRunChangesDetected, "dry-run must detect the new kubernetesVersion before the upgrade")

	upgradeKubernetes(t, env.Runtime(t, env.CurrentVersion), from, to)

	k8s, err := kubernetesVersion(t.Context(), env.Runtime(t, env.CurrentVersion))
	require.NoError(t, err)
	require.Equal(t, to, k8s, "kubelets not upgraded")

	// the static pods of the last node may still be starting
	require.NoError(t, WaitForReady(t.Context(), env.Runtime(t, env.CurrentVersion)))

	err = apply.Execute(t.Context(), env.Runtime(t, env.CurrentVersion), apply.Options{DryRun: true, Mode: machine.ApplyConfigurationRequest_AUTO})
	require.NoError(t, err, "dry-run after the upgrade and the new kubernetesVersion must be clean")

	env.base["kubernetesVersion"] = from
	err = apply.Execute(t.Context(), env.Runtime(t, env.CurrentVersion), apply.Options{DryRun: true, Mode: machine.ApplyConfigurationRequest_AUTO})
	require.ErrorIs(t, err, topf.ErrDryRunChangesDetected, "dry-run with the old kubernetesVersion must detect the downgrade")
}
