# Upgrade Talos

Upgrade one minor version at a time, and read the [Talos release notes](https://github.com/siderolabs/talos/releases) first. Before upgrading to a new minor version, update TOPF to a release that is [tested](index.md) with it.

Upgrading Talos doesn't upgrade Kubernetes. Check in the [support matrix](https://docs.siderolabs.com/talos/v1.14/getting-started/support-matrix) that the new Talos version supports your Kubernetes version, and [upgrade Kubernetes](kubernetes-upgrade.md) first if needed.

1. Set the new version in `topf.yaml`:

    ```yaml
    talosVersion: 1.14.7
    ```

1. Check which nodes will be upgraded:

    ```bash
    topf upgrade --dry-run
    ```

1. Upgrade. TOPF first checks that the nodes are reachable, running and ready, and stops otherwise. Then it upgrades the control-plane nodes one after the other, and then the workers, with `--max-parallel` several at a time. Each node is drained, rebooted and uncordoned:

    ```bash
    topf upgrade
    ```

    To try it on one node first, add `--nodes-filter '^node1$'`.

1. Apply the configuration. TOPF generates it for the version a node is running, so it can change after an upgrade:

    ```bash
    topf apply
    ```

Changing the [schematic](talos-image.md#schematics), e.g. to add a system extension, works the same way.

## If the config format changes

Some Talos versions move settings to a new place. During the upgrade, some nodes still need the old format while others already need the new one. Use a [template](templates.md) that checks which version the node is running. For example, Talos 1.14 introduced `UnattendedInstallConfig` for the install disk:

```yaml
{{ if semverCompare ">= 1.14.0-0" (.Node.RuntimeData.TalosVersion | default .TalosVersion) -}}
apiVersion: v1alpha1
kind: UnattendedInstallConfig
provisioning:
  diskSelector:
    match: disk.dev_path == "/dev/vda"
  wipe: false
{{- else -}}
machine:
  install:
    disk: /dev/vda
{{- end }}
```

Don't check `.TalosVersion` alone: that's the new version from `topf.yaml`, even for nodes that aren't upgraded yet. It's only the fallback for `topf render`, which doesn't connect to the nodes.

Once all nodes are upgraded, you can remove the old format.

### etcd settings on Talos 1.15

Talos 1.15 generates `EtcdCAConfig` and `EtcdMemberConfig` documents for control-plane nodes, and rejects a config that also sets `cluster.etcd`:

```text
etcd config is already set in v1alpha1 config (.cluster.etcd)
```

Move the settings to `EtcdMemberConfig`, which has the same fields. Talos 1.14 rejects that document, so check the version while upgrading:

```yaml
{{ if semverCompare ">= 1.15.0-0" (.Node.RuntimeData.TalosVersion | default .TalosVersion) -}}
apiVersion: v1alpha1
kind: EtcdMemberConfig
advertisedSubnets:
  - 10.0.0.0/24
{{- else -}}
cluster:
  etcd:
    advertisedSubnets:
      - 10.0.0.0/24
{{- end }}
```

## Wait for your workloads

TOPF waits until each node has been ready for 30 seconds after rebooting ([`--stabilization-duration`](commands/upgrade.md)). That doesn't tell anything about your workloads, though. If you use replicated storage such as Longhorn or Ceph, configure a [healthcheck provider](providers.md#healthcheck-provider) so that the next node is only upgraded once the storage has recovered.

## Reboot later

With `--stage`, TOPF installs the new version without rebooting. You can label, annotate or taint the node so that a controller reboots it later.

All flags and the exact steps are described in the [upgrade command](commands/upgrade.md).
