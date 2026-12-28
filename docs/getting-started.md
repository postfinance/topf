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

=== "Nix"

    Try it in a temporary shell:

    ```bash
    nix-shell -p topf
    ```

    Install it into your profile:

    ```bash
    nix profile install nixpkgs#topf
    ```

    On NixOS, add it to your configuration:

    ```nix
    environment.systemPackages = [
      pkgs.topf
    ];
    ```

    See [NixOS Search](https://search.nixos.org/) for the available versions.

To encrypt [secrets](secrets.md) or load them from an external store, you also need [SOPS](https://github.com/getsops/sops) or [vals](https://github.com/helmfile/vals).

## Quickstart

### 1. Describe the cluster

[Boot at least one machine](https://docs.siderolabs.com/talos/v1.15/getting-started/getting-started) with the Talos ISO, so that it waits in maintenance mode. Create a new folder for your cluster with a [`topf.yaml`](configuration.md) file:

```yaml
clusterName: mycluster
clusterEndpoint: https://192.168.1.100:6443
kubernetesVersion: 1.38.0
talosVersion: 1.15.0

nodes:
  - host: node1
    ip: 192.168.1.100
    role: control-plane
```

With a single control-plane node, `clusterEndpoint` is the address of that node. With several, use a virtual IP or a load balancer in front of them, as it is tedious to change later.

See [Talos Version & Image](talos-image.md) to add system extensions.

### 2. Add a patch

[Patches](configuration-model.md) are small pieces of Talos machine configuration. Those in `all/` apply to every node. The Talos documentation lists [everything you can configure](https://docs.siderolabs.com/talos/v1.15/reference/configuration/overview).

Set the [install disk](configuration-model.md#install-disk) in `all/00-installation.yaml`:

```yaml
apiVersion: v1alpha1
kind: UnattendedInstallConfig
provisioning:
  diskSelector:
    match: disk.dev_path == "/dev/vda"
  wipe: false
```

Replace `/dev/vda` with the disk of your machine, e.g. `/dev/sda` or `/dev/nvme0n1`. To list the disks:

```bash
talosctl get disks --insecure --nodes 192.168.1.100
```

### 3. Create the cluster

```bash
topf apply --auto-bootstrap
```

[`topf apply`](commands/apply.md) generates the [secrets bundle](secrets.md#secrets-bundle) `secrets.yaml`, installs Talos on the node and bootstraps etcd. It asks for confirmation before generating the secrets and before applying the configuration.

It takes a few minutes until the cluster is up. Check the state of the node with [`topf nodes`](commands/nodes.md).

!!! warning
    `secrets.yaml` gives full access to the cluster. Don't commit it unencrypted. To commit it safely, [encrypt it with SOPS](secrets.md#encrypt-the-bundle).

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
- See the [example cluster](https://github.com/postfinance/topf/tree/main/example) for a larger configuration with several nodes, templates and encrypted secrets
