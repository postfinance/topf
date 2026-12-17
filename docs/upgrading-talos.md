# Upgrade Talos

Upgrade one minor version at a time, and read the [Talos release notes](https://github.com/siderolabs/talos/releases) first.

## Supported versions

Each TOPF release is built for one Talos minor version, currently 1.14. It's tested with nodes running that version or the one before, including the upgrade between them. To upgrade to a new minor version, first update TOPF to a release built for it.

## Steps

1. Set the new version in `topf.yaml`:

    ```yaml
    talosVersion: 1.14.7
    ```

1. Check which nodes will be upgraded:

    ```bash
    topf upgrade --dry-run
    ```

1. Upgrade. Nodes are upgraded one after the other, control-plane nodes first. Each one is drained, rebooted and uncordoned:

    ```bash
    topf upgrade
    ```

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

## Try it on one node first

```bash
topf upgrade --nodes-filter '^node1$'
```

## Wait for your workloads

TOPF waits until each node is stable, but doesn't know about your workloads. If you use replicated storage such as Longhorn or Ceph, configure a [healthcheck provider](providers.md#healthcheck-provider) so that the next node is only upgraded once the storage has recovered.

## Reboot later

With `--stage`, TOPF installs the new version without rebooting. You can label, annotate or taint the node so that a controller reboots it later.

All flags and the exact steps are described in the [upgrade command](commands/upgrade.md).
