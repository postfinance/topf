# Upgrade Talos

Upgrade one minor version at a time, check that TOPF [supports](talos-image.md#supported-versions) the new version, and read the [Talos release notes](https://github.com/siderolabs/talos/releases) first.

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

## Try it on one node first

```bash
topf upgrade --nodes-filter '^node1$'
```

## Wait for your workloads

TOPF waits until each node is stable, but doesn't know about your workloads. If you use replicated storage such as Longhorn or Ceph, configure a [healthcheck provider](providers.md#healthcheck-provider) so that the next node is only upgraded once the storage has recovered.

## Reboot later

With `--stage`, TOPF installs the new version without rebooting. You can label, annotate or taint the node so that a controller reboots it later.

All flags and the exact steps are described in the [upgrade command](commands/upgrade.md).
