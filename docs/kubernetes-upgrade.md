# Upgrade Kubernetes

Upgrade Kubernetes with `talosctl upgrade-k8s`, as described in the Talos guide [Upgrading Kubernetes](https://docs.siderolabs.com/kubernetes-guides/advanced-guides/upgrading-kubernetes). It checks the versions and removed APIs, and upgrades the control plane, kube-proxy and the kubelet of each node one after the other. Afterwards, update `topf.yaml`.

Before you start:

- Upgrade one minor version at a time, see the Kubernetes [version skew policy](https://kubernetes.io/releases/version-skew-policy/).
- Check in the [support matrix](https://docs.siderolabs.com/talos/v1.15/getting-started/support-matrix) that your Talos version supports the new Kubernetes version.
- Read the [release notes](https://kubernetes.io/releases/) and the [deprecated API migration guide](https://kubernetes.io/docs/reference/using-api/deprecation-guide/).

## Steps

1. Create a talosconfig for `talosctl`:

    ```bash
    topf talosconfig > talosconfig
    ```

1. Check what will be upgraded. `-n` takes the IP of one control-plane node, but all nodes are upgraded:

    ```bash
    talosctl --talosconfig talosconfig -n 192.168.1.100 upgrade-k8s --to 1.37.1 --dry-run
    ```

1. Upgrade:

    ```bash
    talosctl --talosconfig talosconfig -n 192.168.1.100 upgrade-k8s --to 1.37.1
    ```

1. Set the new version in `topf.yaml`:

    ```yaml
    kubernetesVersion: 1.37.1
    ```

    `talosctl upgrade-k8s` changes the machine config of the nodes. Without this step, the next `topf apply` sets the old version again and downgrades Kubernetes.

1. Check that the configuration matches. There should be no changes:

    ```bash
    topf apply --dry-run
    ```

## Without talosctl

Changing only `kubernetesVersion` and running `topf apply` isn't enough: it updates the kubelet and the control plane, but not kube-proxy and the other manifests in the cluster, and it checks nothing. Use `talosctl upgrade-k8s`, also for patch versions.
