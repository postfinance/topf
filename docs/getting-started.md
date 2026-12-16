# Getting Started

## Installation

=== "Homebrew"

    ```bash
    brew install postfinance/tap/topf
    ```

=== "Go"

    ```bash
    go install github.com/postfinance/topf/cmd/topf@latest
    ```

=== "Binary"

    Download the archive for your platform from [GitHub Releases](https://github.com/postfinance/topf/releases/latest), unpack it and move `topf` to a directory in your `PATH`.

=== "Container"

    Run it in the folder of your cluster:

    ```bash
    docker run --rm -it -u "$(id -u)" -v "$PWD:/cluster" -w /cluster \
      ghcr.io/postfinance/topf apply
    ```

    The image contains only `topf`, without `sops` and `vals`.

To encrypt [secrets](secrets.md) or load them from an external store, you also need [SOPS](https://github.com/getsops/sops) or [vals](https://github.com/helmfile/vals).

## Quickstart

### 1. Describe the cluster

[Boot at least one machine](https://docs.siderolabs.com/talos/v1.14/getting-started/getting-started) with the Talos ISO, so that it waits in maintenance mode. Create a new folder for your cluster with a [`topf.yaml`](configuration.md) file:

```yaml
clusterName: mycluster
clusterEndpoint: https://192.168.1.100:6443
kubernetesVersion: 1.37.1
talosVersion: 1.14.7

nodes:
  - host: node1
    ip: 192.168.1.100
    role: control-plane
```

See [Talos Version & Image](talos-image.md) to add system extensions.

### 2. Add a patch

[Patches](configuration-model.md) are small pieces of Talos machine configuration. Those in `all/` apply to every node.

Set the [install disk](configuration-model.md#install-disk) in `all/00-installation.yaml`:

```yaml
apiVersion: v1alpha1
kind: UnattendedInstallConfig
provisioning:
  diskSelector:
    match: disk.dev_path == "/dev/vda"
  wipe: false
```

### 3. Create the cluster

```bash
topf apply --auto-bootstrap
```

[`topf apply`](commands/apply.md) installs Talos on the node and bootstraps etcd. It also generates the [secrets bundle](secrets.md#secrets-bundle) `secrets.yaml`. Keep it safe and don't commit it unencrypted.

### 4. Access the cluster

```bash
topf kubeconfig > kubeconfig
kubectl --kubeconfig kubeconfig get nodes

topf talosconfig > talosconfig
talosctl --talosconfig talosconfig version
```

The [kubeconfig](commands/kubeconfig.md) is valid for 12 hours and the [talosconfig](commands/talosconfig.md) for 1 year. Both give full admin access by default.

## Next Steps

- Add more nodes to [`topf.yaml`](configuration.md) and structure your [patches](configuration-model.md)
- Change a patch and review the effect with [`topf apply --dry-run`](commands/apply.md)
- [Upgrade Talos](upgrading-talos.md)
- See the [example cluster](https://github.com/postfinance/topf/tree/main/example) for a larger configuration
