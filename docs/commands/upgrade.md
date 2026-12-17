# Upgrade Command

The `upgrade` command upgrades Talos OS on each node to its configured [version and image](../talos-image.md). For a step-by-step guide, see [Upgrade Talos](../upgrading-talos.md).

## Flags

| Flag | Default | Description |
| ------ | --------- | ------------- |
| `--dry-run` | `false` | Only show what upgrades would be performed without actually upgrading |
| `--max-parallel` | `1` | Number of worker nodes to upgrade concurrently, as an integer (e.g. `5`) or a percentage of the total node count (e.g. `25%`); control-plane nodes are always upgraded one at a time |
| `--reboot-mode` | `default` | Reboot mode during upgrade: `default` uses kexec, `powercycle` does a full reboot |
| `--drain` | `true` | Cordon and drain the Kubernetes node before rebooting, then uncordon after stabilization *(modern flow only; ignored on legacy nodes, where Talos drains and uncordons server-side)* |
| `--drain-timeout` | `5m` | Maximum time to wait for pod evictions (and, with `--delete-if-eviction-fails`, deletions) to complete during drain *(modern flow only)* |
| `--stabilization-duration` | `30s` | How long a node must stay ready after rebooting before it is considered stable |
| `--skip-stabilization` | `false` | Don't wait for the node to stabilize after rebooting, and go on with the next node right away. Several control-plane nodes can then be down at the same time and etcd can lose quorum: only for lab clusters, or to bring a broken cluster to a version before repairing it |
| `--skip-healthcheck-provider` | `false` | Skip the configured [healthcheck provider](../providers.md#healthcheck-provider) |
| `--delete-if-eviction-fails` | `false` | If graceful drain fails (e.g. a PodDisruptionBudget blocks eviction), retry by deleting pods directly (DELETE instead of EVICT, bypassing PDBs); reuses `--drain-timeout` for the delete fallback *(modern flow only)* |
| `--force` | `false` | Skip etcd health checks; only applies to nodes running Talos < 1.13 (legacy `MachineService.Upgrade` RPC); has no effect on Talos >= 1.13, where the `LifecycleService.Upgrade` RPC validates etcd health server-side |
| `--allow-not-ready` | `false` | Allow upgrading nodes that are not ready (have unmet conditions) |
| `--stage` | `false` | Install upgrade artifacts without rebooting; the node is left running and can be labeled/annotated/tainted (see `--stage-label`/`--stage-annotation`/`--stage-taint`) so an external controller or human reboots it later |
| `--stage-label` | - | Kubernetes node label to apply after staging (`key=value`); can be repeated; requires `--stage` |
| `--stage-annotation` | - | Kubernetes node annotation to apply after staging (`key=value`); can be repeated; requires `--stage` |
| `--stage-taint` | - | Kubernetes node taint to apply after staging (`key=value:Effect`); can be repeated; requires `--stage` |
| `--progress` | `AUTO` | Per-node progress rendering: `AUTO` uses the Talos console reporter when stderr is a terminal and upgrades run sequentially, `PLAIN` always logs via slog |
| [`--nodes-filter`](global-flags.md) | - | Regex pattern to filter which nodes to operate on (global flag) |

Each flag can also be set as an environment variable: `TOPF_` and the name in uppercase, e.g. `--drain-timeout` → `TOPF_DRAIN_TIMEOUT`.

## Behavior

1. **Pre-flight checks**: Ensures all nodes are reachable, in a processable stage (`running` or `booting`; a node in `maintenance` needs its config applied first — see `topf apply`), and ready (readiness check skipped with `--allow-not-ready`)
1. **Version comparison**: Extracts schematic and version from the installer image and only upgrades nodes where either differs from the current state (see [custom images](../talos-image.md#custom-images) for images without a schematic)
1. **Per-node confirmation**: Before each upgrade (unless `--confirm=false`, see [global flags](global-flags.md))
1. **API selection**: Per node, if the running Talos version is >= 1.13.0, the modern flow (a) is used; otherwise the legacy flow (b) is used

**Modern flow** *(Talos >= 1.13)*:

1. Resolve the Kubernetes node name (if `--drain` is enabled or for staged upgrades with `--stage-label` and/or `--stage-taint` and/or `--stage-annotation`)
1. Pre-pull the installer image via `ImageService.Pull`
1. Install the upgrade artifacts via `LifecycleService.Upgrade`
1. **If `--stage` is set**: apply labels/annotations/taints (if any) and stop here — the node is not rebooted
1. Cordon and drain the Kubernetes node if `--drain` is enabled. **If the drain fails** (e.g. a pod cannot be evicted within `--drain-timeout`), the upgrade aborts unless `--delete-if-eviction-fails` is set: in that case, the drain retries with pod deletion (DELETE instead of EVICT, bypassing PodDisruptionBudgets, reusing `--drain-timeout`). If the forced drain also fails, the node is left cordoned with the new artifacts installed but not rebooted, and no further nodes are upgraded. In-flight upgrades on other nodes (when `--max-parallel > 1`) are allowed to complete, but no new ones are started. The node must be uncordoned and rebooted manually to recover.
1. Issue a `Reboot` with the selected reboot mode (default: kexec)
1. Wait for the node's static pods to roll out, then `--stabilization-duration` (default: 30 seconds) for the node to stabilize (unless `--skip-stabilization`)
1. Uncordon the Kubernetes node

**Legacy flow** *(Talos < 1.13)*:

1. Issue `MachineService.Upgrade`, which installs the upgrade artifacts, cordons and drains the node, and reboots — all in a single server-side sequence. `--drain` and `--drain-timeout` are ignored (Talos drains and uncordons the node itself); `--force` skips etcd health checks. `--stage` is not supported on legacy nodes.
1. Wait for the node's static pods to roll out, then `--stabilization-duration` (default: 30 seconds) for the node to stabilize (unless `--skip-stabilization`)

After either flow, the [healthcheck provider](../providers.md#healthcheck-provider) runs if configured (not with `--stage`). The next node is only upgraded if it succeeds.

## Example Usage

```bash
# Upgrade with confirmation (default)
topf upgrade

# Upgrade without confirmation
topf upgrade --confirm=false

# Preview what would be upgraded
topf upgrade --dry-run

# Upgrade without draining the Kubernetes node
topf upgrade --drain=false

# Upgrade up to 3 worker nodes concurrently
topf upgrade --max-parallel=3

# Upgrade with a custom drain timeout
topf upgrade --drain-timeout=10m

# Force upgrade on legacy (Talos < 1.13) nodes, skipping etcd health checks
topf upgrade --force

# Upgrade, falling back to pod deletion if graceful drain fails
topf upgrade --delete-if-eviction-fails

# Upgrade with a longer drain timeout (shared by graceful and fallback)
topf upgrade --delete-if-eviction-fails --drain-timeout=10m

# Upgrade a node that is not ready (e.g. stuck with unmet conditions)
topf upgrade --allow-not-ready --nodes-filter '^node1$'

# Stage an upgrade without rebooting (reboot manually later to complete it)
topf upgrade --stage

# Stage an upgrade and label the node so a controller can find it
topf upgrade --stage --stage-label topf.postfinance.ch/staged-upgrade=true

# Stage an upgrade and taint the node to discourage new pods from scheduling
topf upgrade --stage --stage-taint topf.postfinance.ch/staged-upgrade=true:PreferNoSchedule

# Stage an upgrade and annotate the node so a controller can find it
topf upgrade --stage --stage-annotation topf.postfinance.ch/staged-at=2026-08-07
```
