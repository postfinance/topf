# Upgrade Command

The `upgrade` command upgrades Talos on each node to its configured [version and image](../talos-image.md): the control-plane nodes one after the other, then the worker nodes. For a step-by-step guide, see [Upgrade Talos](../upgrading-talos.md).

## Flags

| Flag | Default | Description |
| ------ | --------- | ------------- |
| `--dry-run` | `false` | Only show which nodes would be upgraded |
| `--max-parallel` | `1` | Number of worker nodes to upgrade concurrently, as an integer (e.g. `5`) or a percentage of the worker nodes (e.g. `25%`). Control-plane nodes are always upgraded one at a time. Above `1` it requires `--confirm=false`. If a node fails, the nodes already being upgraded finish, but no new ones start |
| `--drain` | `true` | Cordon and drain the Kubernetes node before rebooting, and uncordon it afterwards. Only for Talos 1.13 and newer |
| `--drain-timeout` | `5m` | How long draining may take, including cordoning and evicting the pods. If it isn't done in time, the upgrade stops: the node stays cordoned, with the new version installed but not booted, so uncordon or reboot it yourself. Only for Talos 1.13 and newer |
| `--delete-if-eviction-fails` | `false` | If draining fails, retry by deleting the pods instead of evicting them, which ignores PodDisruptionBudgets. This gets another `--drain-timeout`. Useful when a PodDisruptionBudget would block the upgrade forever, e.g. for a single-replica deployment. Only for Talos 1.13 and newer |
| `--reboot-mode` | `default` | `default` reboots with kexec, `powercycle` does a full reboot. Useful when kexec causes problems on your hardware |
| `--stabilization-duration` | `30s` | How long a node must stay ready after rebooting before it is considered stable |
| `--skip-stabilization` | `false` | Don't wait for the node to stabilize after rebooting, and go on with the next node right away |
| `--skip-healthcheck-provider` | `false` | Skip the configured [healthcheck provider](../providers.md#healthcheck-provider) |
| `--allow-not-ready` | `false` | Also upgrade nodes that are not ready (have unmet conditions). Useful when the upgrade fixes the problem |
| `--stage` | `false` | Install the new version without rebooting, see [Staged upgrades](#staged-upgrades). Needs Talos 1.13 or newer |
| `--stage-label` | - | Kubernetes node label to set after staging (`key=value`). Can be repeated |
| `--stage-annotation` | - | Kubernetes node annotation to set after staging (`key=value`). Can be repeated |
| `--stage-taint` | - | Kubernetes node taint to set after staging (`key[=value]:Effect`). Can be repeated |
| `--force` | `false` | Skip the etcd health check before upgrading a control-plane node. It has no effect on Talos 1.13 and newer |
| `--progress` | `AUTO` | `AUTO` shows a progress display when stderr is a terminal and nodes are upgraded one at a time, `PLAIN` always logs |
| [`--nodes-filter`](global-flags.md) | - | Regex pattern to filter which nodes to operate on (global flag) |

Each flag can also be set as an environment variable: `TOPF_` and the name in uppercase, e.g. `--drain-timeout` → `TOPF_DRAIN_TIMEOUT`.

## Behavior

```mermaid
flowchart TD
    checks["Pre-flight checks<br/>all nodes"] --> compare["Compare<br/>all nodes"]
    compare -->|"--dry-run"| done(["Done"])
    compare -->|"nodes that differ"| confirm

    subgraph perNode ["One node: control planes first, then workers"]
        confirm["Confirm<br/>unless --confirm=false"] --> install["Install"]
        install --> drain["Cordon and drain<br/>unless --drain=false"]
        drain --> reboot["Reboot"]
        reboot --> stabilize["Stabilize<br/>unless --skip-stabilization"]
        stabilize --> stabilizationProvider[["Stabilization provider<br/>if configured, unless --skip-stabilization"]]
        stabilizationProvider --> uncordon["Uncordon<br/>if drained"]
        uncordon --> healthcheckProvider[["Healthcheck provider<br/>if configured, unless --skip-healthcheck-provider"]]
        install -->|"--stage"| mark["Label, annotate, taint<br/>if set"]
    end

    healthcheckProvider --> next{"More nodes?"}
    mark --> next
    next -->|"yes"| confirm
    next -->|"no"| done
```

- The boxes with double borders are your own [providers](../providers.md)
- If a step fails, the upgrade stops. A node that is already cordoned stays cordoned, e.g. when the stabilization provider fails
- Running the upgrade again skips nodes that already run the new version: their checks aren't repeated, and they aren't uncordoned. Check and uncordon such a node yourself first
- Nodes running Talos older than 1.13 install and reboot in one step, and are not drained

The steps in detail:

1. **Pre-flight checks**: every node must be reachable, ready (unless `--allow-not-ready` is set) and in the stage `running` or `booting`. A node in maintenance mode needs `topf apply` first
1. **Compare** the configured installer image with the running version and schematic, and only upgrade nodes where one of them differs (see [custom images](../talos-image.md#custom-images))
1. **Confirm** (unless `--confirm=false`, see [global flags](global-flags.md))
1. **Install**: pull the installer image and install the new version
1. **Drain** the Kubernetes node, if `--drain` is set. Skipped for nodes without a kubelet
1. **Reboot** into the new version
1. **Stabilize**: wait until the node's static pods run and it stays ready for `--stabilization-duration`
1. **Check stabilization** with the [stabilization provider](../providers.md#stabilization-provider), if configured
1. **Uncordon** the Kubernetes node, if it was drained
1. **Check health** with the [healthcheck provider](../providers.md#healthcheck-provider), if configured

Steps 3 to 10 are repeated for each node. With `--max-parallel`, several worker nodes go through them at the same time.

## Staged Upgrades

With `--stage`, TOPF only installs the new version (step 4) and leaves the node running. The node boots into the new version on its next reboot. Useful when something else should do the reboots, e.g. a reboot controller in the cluster or a maintenance window. With `--stage-label`, `--stage-annotation` and `--stage-taint`, TOPF marks the staged nodes so they can be found.

## Example Usage

```bash
# Upgrade with confirmation (default)
topf upgrade

# Show which nodes would be upgraded
topf upgrade --dry-run

# Upgrade 3 worker nodes at a time, e.g. in a pipeline
topf upgrade --confirm=false --max-parallel=3

# Upgrade a node that is not ready
topf upgrade --allow-not-ready --nodes-filter '^node1$'

# Stage the upgrade and label the nodes for a reboot controller
topf upgrade --stage --stage-label example.com/reboot-pending=true
```
