# Getting Started

## Supported Versions

TOPF is built against the Talos v1.15 machinery libraries. Installing Talos v1.14 and v1.15, and upgrading from v1.14 to v1.15, is covered by end-to-end tests.

Upgrade Talos one minor version at a time. If your patches contain `cluster.etcd`, see [etcd settings on Talos 1.15](configuration-model.md#etcd-settings-on-talos-115) before upgrading.

## Installation

### Homebrew

```bash
brew install postfinance/tap/topf
```

### Go Install

```bash
go install github.com/postfinance/topf/cmd/topf@latest
```

### Binary Download

Download the latest binary from [GitHub Releases](https://github.com/postfinance/topf/releases/latest).

### Container Image

```bash
docker pull ghcr.io/postfinance/topf
```

## Optional Dependencies

| Tool   | Purpose |
| ------ | ------- |
| [SOPS](https://github.com/getsops/sops) + [age](https://github.com/FiloSottile/age) | Decrypt SOPS-encrypted config and patch files |
| [vals](https://github.com/helmfile/vals) | Resolve vals references (`ref+<provider>://`) in config and patches |

These are only needed if your configuration uses SOPS encryption or vals references. Without them, plaintext configs work normally.

## Quickstart

Boot at least one Talos machine to maintenance mode.

Create a new folder for your cluster with a `topf.yaml` file:

```yaml
kubernetesVersion: 1.35.5
talosVersion: 1.13.4
clusterEndpoint: https://192.168.1.100:6443
clusterName: mycluster

nodes:
  - host: node1
    ip: 192.168.1.100
    role: control-plane
```

Create a new patch to specify the install disk.

For Talos >= 1.14, `all/00-installation.yaml`:

```yaml
apiVersion: v1alpha1
kind: UnattendedInstallConfig
provisioning:
  diskSelector:
    match: disk.dev_path == "/dev/vda"
  wipe: false
```

For Talos < 1.14:

```yaml
machine:
  install:
    disk: /dev/vda
```

> Talos v1.14 deprecated `.machine.install` in favor of the
> `UnattendedInstallConfig` multi-document config; the two are mutually
> exclusive — a node rejects a config containing both.

### Set the node hostname

By default, Talos generates hostnames automatically (e.g. `talos-XXX-XXX`). The `host` value in `topf.yaml` is used by TOPF for display, logging, and node selection — it is **not** automatically applied as the Talos hostname.

To use the configured `host` value as the hostname, add a `HostnameConfig` patch. Create `all/01-hostname.yaml.tpl`:

```yaml
apiVersion: v1alpha1
kind: HostnameConfig
auto: "off"
hostname: {{ .Node.Host }}
```

This patch is applied to every node and sets the hostname from `nodes[].host`. For details on how patches are layered, see [Configuration Model](configuration-model.md).

Then run `topf apply --auto-bootstrap` to provision the cluster.

Once finished use `topf kubeconfig` to create an admin kubeconfig for the cluster and use `topf talosconfig` to create a valid talosconfig.

## Next Steps

Learn how to structure and layer your cluster configuration in the [Configuration Model](configuration-model.md).
