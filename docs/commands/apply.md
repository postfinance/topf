# Apply Command

The `apply` command applies the configuration to all nodes: the control-plane nodes one after the other, then the worker nodes. It is used for new clusters as well as for changes to running ones.

## Flags

| Flag                       | Default | Description                                                        |
| -------------------------- | ------- | ------------------------------------------------------------------ |
| `--dry-run`                | `false` | Only show changes without actually applying them                   |
| `--mode`                   | `auto`  | How to apply the changes, see [Modes](#modes)                      |
| `--auto-bootstrap`         | `false` | After applying, send the [bootstrap](https://docs.siderolabs.com/talos/v1.15/getting-started/getting-started#step-9-bootstrap-your-etcd-cluster) command to the first control-plane node, like `talosctl bootstrap`. It starts etcd on a new cluster. Has no effect on a cluster that is already bootstrapped |
| `--skip-problematic-nodes` | `false` | Leave out nodes that fail the pre-flight checks and apply to the rest. Useful when a node is down, e.g. for a hardware repair, and the others should still get the change |
| `--skip-stabilization` | `false` | Don't wait for the node to stabilize. Useful when the nodes only become ready again once all of them are changed, e.g. a change to the network |
| `--skip-healthcheck-provider` | `false` | Skip the configured [healthcheck provider](../providers.md#healthcheck-provider). Useful when it fails for a reason the change doesn't affect, or when the change is meant to fix it |
| `--stabilization-duration` | `30s` | How long a node must stay ready after applying before it is considered stable. Increase it if your nodes take a while to settle |
| `--allow-not-ready`        | `false` | Also apply to nodes that are not ready (have unmet conditions). Useful when the change fixes the problem, e.g. a wrong network setting. If the node stays not ready, combine it with `--skip-stabilization` |
| `--max-parallel`           | `1`     | Number of worker nodes to apply to concurrently, as an integer (e.g. `5`) or a percentage of the worker nodes (e.g. `25%`). Control-plane nodes are always applied to one at a time. Above `1` it requires `--confirm=false` |
| `--colored`                | `auto`  | Colorize the reported diff: `auto` (color when stdout is a terminal, honoring `NO_COLOR`), `always`, `never` |
| [`--nodes-filter`](global-flags.md) | - | Regex pattern to filter which nodes to operate on (global flag)    |
| [`--redact`](../secrets.md#redaction) | `true` | Redact secrets in the diff (global flag) |

Each flag can also be set as an environment variable: `TOPF_` and the name in uppercase, e.g. `--dry-run` → `TOPF_DRY_RUN`.

## Behavior

1. **Generate** the configuration of all nodes from `topf.yaml` and the patches
1. **Pre-flight checks**: every node must be reachable, ready (no unmet conditions, unless `--allow-not-ready` is set) and in the stage `running`, `booting` or `maintenance`. If a node fails, `apply` aborts. With `--skip-problematic-nodes` it continues with the remaining nodes
1. **Diff** against the running configuration. Unchanged nodes are skipped. With `--dry-run`, `apply` only prints the diff and **exits with code 2** if there are changes. Secrets in the diff are [redacted](../secrets.md#redaction)
1. **Confirm** (unless `--confirm=false`, see [global flags](global-flags.md)) and apply
1. **Stabilize**: wait until the node is stable, see [below](#stabilization). Only for nodes that changed
1. **Check stabilization** with the [stabilization provider](../providers.md#stabilization-provider), if configured. Only for nodes that changed
1. **Check health** with the [healthcheck provider](../providers.md#healthcheck-provider), if configured. Only for nodes that changed
1. **Bootstrap** etcd, if `--auto-bootstrap` is set: calls the bootstrap API of the first control-plane node and retries for up to 10 minutes. This has no effect on a cluster that is already bootstrapped

Steps 3 to 7 are repeated for each node, starting with the control-plane nodes. With `--max-parallel`, several worker nodes go through them at the same time.

### Stabilization

After applying configuration to a control-plane node, the command waits until its static pods (e.g. the control-plane components) run their updated manifests: kubelet restarts a changed static pod only on its next poll, tens of seconds after the apply, while the node still reports ready. The static pods of worker nodes are not checked, as Talos doesn't report their status. Then every node must stay ready, without unmet conditions, for `--stabilization-duration`.

Stabilization and the healthcheck provider are skipped if all nodes are in maintenance mode (fresh install). `--skip-stabilization` skips only the stabilization and the stabilization provider, `--skip-healthcheck-provider` only the healthcheck provider.

## Modes

The modes are those of Talos, see [Edit Machine Configuration](https://docs.siderolabs.com/talos/v1.15/configure-your-talos-cluster/system-configuration/editing-machine-configuration):

- `auto`: apply without a reboot, and reboot only if a change requires it
- `no-reboot`: apply without a reboot, fail if a change requires one
- `staged`: apply on the next reboot, the node isn't rebooted
- `try`: apply, and revert after 1 minute
- `reboot`: apply and reboot. Only Talos 1.13 and older, Talos 1.14 rejects it

## Example Usage

```bash
# Apply with confirmation (default)
topf apply

# Apply without confirmation, e.g. in a pipeline
topf apply --confirm=false

# Show the changes only (exits with code 2 if there are changes)
topf apply --dry-run

# Install a new cluster and bootstrap etcd
topf apply --auto-bootstrap

# Apply to a quarter of the worker nodes at a time
topf apply --confirm=false --max-parallel=25%
```
