# Upgrade Command

The `upgrade` command upgrades Talos on each node to its configured [version and image](../talos-image.md): the control-plane nodes one after the other, then the worker nodes. For a step-by-step guide, see [Upgrade Talos](../upgrading-talos.md).

The nodes must run Talos 1.13 or newer. Upgrade older nodes to 1.13 with TOPF 0.7.0 first.

## Flags

| Flag | Default | Description |
| ------ | --------- | ------------- |
| `--dry-run` | `false` | Only show which nodes would be upgraded |
| `--max-parallel` | `1` | Number of worker nodes to upgrade concurrently, as an integer (e.g. `5`) or a percentage of the worker nodes (e.g. `25%`). Control-plane nodes are always upgraded one at a time. Above `1` it requires `--confirm=false`. If a node fails, the nodes already being upgraded finish, but no new ones start |
| `--drain` | `true` | Cordon and drain the Kubernetes node before rebooting, and uncordon it afterwards |
| `--drain-timeout` | `5m` | How long draining may take. If it isn't done in time, the upgrade stops: the node stays cordoned, with the new version installed but not booted, so uncordon or reboot it yourself |
| `--delete-if-eviction-fails` | `false` | If draining fails, retry by deleting the pods instead of evicting them, which ignores PodDisruptionBudgets. This gets another `--drain-timeout`. Useful when a PodDisruptionBudget would block the upgrade forever, e.g. for a single-replica deployment |
| `--taint-pending` | `false` | Let drained pods prefer nodes that are already upgraded, see [Fewer pod evictions](#fewer-pod-evictions). Requires `--drain` |
| `--reboot-mode` | `default` | `default` reboots with kexec, `powercycle` does a full reboot. Useful when kexec causes problems on your hardware |
| `--stabilization-duration` | `30s` | How long a node must stay ready after rebooting before it is considered stable |
| `--skip-stabilization` | `false` | Don't wait for the node to stabilize after rebooting, and go on with the next node right away |
| `--skip-healthcheck-provider` | `false` | Skip the configured [healthcheck provider](../providers.md#healthcheck-provider) |
| `--allow-not-ready` | `false` | Also upgrade nodes that are not ready (have unmet conditions). Useful when the upgrade fixes the problem |
| `--stage` | `false` | Install the new version without rebooting, see [Staged upgrades](#staged-upgrades) |
| `--stage-label` | - | Kubernetes node label to set after staging (`key=value`). Can be repeated |
| `--stage-annotation` | - | Kubernetes node annotation to set after staging (`key=value`). Can be repeated |
| `--stage-taint` | - | Kubernetes node taint to set after staging (`key[=value]:Effect`). Can be repeated |
| `--progress` | `AUTO` | `AUTO` shows a progress display when stderr is a terminal and nodes are upgraded one at a time, `PLAIN` always logs |
| [`--nodes-filter`](global-flags.md) | - | Regex pattern to filter which nodes to operate on (global flag) |

Each flag can also be set as an environment variable: `TOPF_` and the name in uppercase, e.g. `--drain-timeout` → `TOPF_DRAIN_TIMEOUT`.

## Behavior

1. **Pre-flight checks**: every node must be reachable, ready (unless `--allow-not-ready` is set) and in the stage `running` or `booting`. A node in maintenance mode needs `topf apply` first
1. **Compare** the configured installer image with the running version and schematic, and only upgrade nodes where one of them differs (see [custom images](../talos-image.md#custom-images))
1. **Confirm** (unless `--confirm=false`, see [global flags](global-flags.md))
1. **Install**: pull the installer image and install the new version
1. **Drain** the Kubernetes node, if `--drain` is set. Skipped for [nodes without Kubernetes](../nodes-without-kubernetes.md)
1. **Reboot** into the new version
1. **Stabilize**: wait until the static pods run (only checked on control-plane nodes) and the node stays ready for `--stabilization-duration`
1. **Check stabilization** with the [stabilization provider](../providers.md#stabilization-provider), if configured
1. **Uncordon** the Kubernetes node, if it was drained
1. **Check health** with the [healthcheck provider](../providers.md#healthcheck-provider), if configured

Steps 3 to 10 are repeated for each node. With `--max-parallel`, several worker nodes go through them at the same time.

- If a step fails, the upgrade stops. A node that is already cordoned stays cordoned, e.g. when the stabilization provider fails
- Running the upgrade again continues with a node that already runs the new version but that TOPF hasn't uncordoned yet: it isn't rebooted again, only steps 7 to 10 are repeated
- Other nodes that already run the new version are skipped without any checks, e.g. if only the healthcheck provider failed. Check the cluster yourself before you run the upgrade again
- A node that you cordoned yourself stays cordoned. TOPF recognizes its own cordon by the annotation `talos.dev/client-cordoned`, which `kubectl uncordon` doesn't remove. If you uncordon a node yourself after a failed upgrade, also run `kubectl annotate node <node> talos.dev/client-cordoned-`

## Fewer Pod Evictions

A drained pod can end up on a node that is upgraded later, where it is evicted again. With `--taint-pending`, TOPF first taints all nodes to upgrade with `topf/upgrade-pending:PreferNoSchedule`, and removes the taint when it uncordons a node. The scheduler then prefers the upgraded nodes.

- TOPF asks before it taints the nodes, unless `--confirm=false` is set. If you answer no, it upgrades them without the taint
- Pods of the first node are usually still evicted twice, as there is no upgraded node yet. With `--max-parallel`, this applies to the first group of nodes
- Pods are spread less evenly, as the taint has more weight for the scheduler. Replicas of the same app can end up on the same node, unless a required anti-affinity or a topology spread constraint with `DoNotSchedule` prevents it
- TOPF also removes the taint if the upgrade fails or you skip a node. If you interrupt it with Ctrl+C, the taint stays until the next `topf upgrade`, or until you run `kubectl taint nodes --all topf/upgrade-pending-`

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
