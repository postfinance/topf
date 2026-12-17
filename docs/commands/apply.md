# Apply Command

The `apply` command applies the configuration to all nodes, one after the other. It is used for new clusters as well as for changes to running ones.

## Flags

| Flag                       | Default | Description                                                        |
| -------------------------- | ------- | ------------------------------------------------------------------ |
| `--dry-run`                | `false` | Only show changes without actually applying them                   |
| `--mode`                   | `auto`  | Apply mode: `auto`, `reboot`, `no-reboot`, `staged`, `try`        |
| `--auto-bootstrap`         | `false` | Automatically bootstrap ETCD after applying configurations         |
| `--skip-problematic-nodes` | `false` | Continue with healthy nodes if some fail pre-flight checks         |
| `--skip-post-apply-checks` | `false` | Skip the post-apply stabilization check and the healthcheck provider after applying configs |
| `--skip-healthcheck-provider` | `false` | Skip the configured [healthcheck provider](../providers.md#healthcheck-provider) |
| `--stabilization-duration` | `5s` | How long a node must stay ready after applying before it is considered stable |
| `--allow-not-ready`        | `false` | Allow applying to nodes that are not ready (have unmet conditions) |
| `--max-parallel`           | `1`     | Number of worker nodes to apply to concurrently, as an integer (e.g. `5`) or a percentage of the total node count (e.g. `25%`); control-plane nodes are always applied to one at a time |
| `--colored`                | `auto`  | Colorize the reported diff: `auto` (color when stdout is a terminal, honoring `NO_COLOR`), `always`, `never` |
| [`--nodes-filter`](global-flags.md#filtering-nodes) | - | Regex pattern to filter which nodes to operate on (global flag)    |
| [`--redact`](../secrets.md#redaction) | `true` | Redact Talos secrets, private keys, SOPS-encrypted values, and vals-resolved values from output (global flag) |

Each flag can also be set as an environment variable: `TOPF_` and the name in uppercase, e.g. `--dry-run` → `TOPF_DRY_RUN`.

## Behavior

1. **Generate** the configuration of all nodes from `topf.yaml` and the patches
1. **Pre-flight checks**: every node must be reachable, ready (no unmet conditions, unless `--allow-not-ready` is set) and in the stage `running`, `booting` or `maintenance`. If a node fails, `apply` aborts. With `--skip-problematic-nodes` it continues with the remaining nodes
1. **Diff** against the running configuration. Unchanged nodes are skipped. With `--dry-run`, `apply` only prints the diff and **exits with code 2** if there are changes
1. **Confirm** (unless `--confirm=false`, see [global flags](global-flags.md)) and apply
1. **Stabilize**: wait until the node is stable, see [below](#stabilization)
1. **Check health** with the [healthcheck provider](../providers.md#healthcheck-provider), if configured
1. **Bootstrap** etcd, if `--auto-bootstrap` is set: calls the bootstrap API of the first control-plane node and retries for up to 10 minutes. This has no effect on a cluster that is already bootstrapped

Steps 3 to 6 are repeated for each node, starting with the control-plane nodes.

### Stabilization

After applying configuration to a node, the command waits until its static pods (e.g. the control-plane components) run their updated manifests: kubelet restarts a changed static pod only on its next poll, tens of seconds after the apply, while the node still reports ready. Then the node must stay ready, without unmet conditions, for `--stabilization-duration`.

Stabilization and the healthcheck provider are skipped if all nodes are in maintenance mode (fresh install) or with `--skip-post-apply-checks`.

## Example Usage

```bash
# Apply with confirmation (default)
topf apply

# Apply without confirmation
topf apply --confirm=false

# Preview what would be changed (exits with code 2 if changes are detected)
topf apply --dry-run

# Preview without redacting secrets (e.g. for debugging)
topf apply --dry-run --redact=false

# Apply using a specific mode
topf apply --mode=staged
topf apply --mode=no-reboot

# Apply and bootstrap a new cluster
topf apply --auto-bootstrap

# Apply only to healthy nodes, skip problematic ones
topf apply --skip-problematic-nodes

# Apply without waiting for nodes to stabilize
topf apply --skip-post-apply-checks

# Apply with a custom stabilization duration
topf apply --stabilization-duration=1m

# Apply to nodes even if they have unmet conditions
topf apply --allow-not-ready
```
