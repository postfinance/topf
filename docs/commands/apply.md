# Apply Command

The `apply` command is the primary way to apply configuration changes to a running Talos cluster. It handles the full lifecycle of updating nodes, from pre-flight checks to post-apply validation.

## Flow

1. **Gather Nodes**: Read `topf.yaml` and generate configurations for all nodes

1. **Pre-flight Checks**: Validate each node's health
   - Nodes with errors → unhealthy
   - Nodes not ready (unmet conditions) → unhealthy (unless `--allow-not-ready` is set)
   - Nodes not in Running/Maintenance/Booting stage → unhealthy
   - **If any unhealthy nodes found**:
     - Without `--skip-problematic-nodes`: **ABORT**
     - With `--skip-problematic-nodes`: Continue with healthy nodes only (warn and filter)

1. **Determine Post-Apply Behavior**: If all remaining nodes are in maintenance mode, automatically skip stabilization and the healthcheck provider

1. **Apply Configurations** (for each healthy node):
   - Dry-run apply to check for changes
   - If changes detected in `--dry-run` mode: print diff and **exit with code 2**
   - If changes detected in normal mode:
     - Show diff (if `--confirm` enabled, see [global flags](../configuration.md#global-flags))
     - Ask for confirmation (if `--confirm` enabled)
     - Apply configuration
   - If config applied: Stabilize (unless `--skip-stabilization`) (wait for static pods to roll out, then `--stabilization-duration`, default 30s, for node to stay ready), then run the [healthcheck provider](../providers.md#healthcheck-provider) if configured

1. **Bootstrap** (if `--auto-bootstrap` enabled):
   - Select first control plane node
   - Call ETCD bootstrap API
   - Retry for up to 10 minutes

## Flags

All flags can also be set via environment variables using the `TOPF_` prefix and uppercasing the flag name (e.g. `--dry-run` → `TOPF_DRY_RUN`).

| Flag                       | Default | Description                                                        |
| -------------------------- | ------- | ------------------------------------------------------------------ |
| `--dry-run`                | `false` | Only show changes without actually applying them                   |
| `--mode`                   | `auto`  | Apply mode: `auto`, `reboot`, `no-reboot`, `staged`, `try`        |
| `--auto-bootstrap`         | `false` | Automatically bootstrap ETCD after applying configurations         |
| `--skip-problematic-nodes` | `false` | Continue with healthy nodes if some fail pre-flight checks         |
| `--skip-stabilization` | `false` | Don't wait for the node to stabilize after applying. The healthcheck provider still runs, unless `--skip-healthcheck-provider` is set |
| `--skip-healthcheck-provider` | `false` | Skip the configured [healthcheck provider](../providers.md#healthcheck-provider) |
| `--stabilization-duration` | `30s` | How long a node must stay ready after applying before it is considered stable |
| `--allow-not-ready`        | `false` | Allow applying to nodes that are not ready (have unmet conditions) |
| `--max-parallel`           | `1`     | Number of worker nodes to apply to concurrently, as an integer (e.g. `5`) or a percentage of the total node count (e.g. `25%`); control-plane nodes are always applied to one at a time |
| `--colored`                | `auto`  | Colorize the reported diff: `auto` (color when stdout is a terminal, honoring `NO_COLOR`), `always`, `never` |
| [`--nodes-filter`](../configuration.md#filtering-nodes) | - | Regex pattern to filter which nodes to operate on (global flag)    |
| [`--redact`](../configuration.md#redacting-sensitive-output) | `true` | Redact Talos secrets, private keys, SOPS-encrypted values, and vals-resolved values from output (global flag) |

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
topf apply --skip-stabilization

# Apply with a custom stabilization duration
topf apply --stabilization-duration=1m

# Apply to nodes even if they have unmet conditions
topf apply --allow-not-ready
```

## Pre-flight Checks

The apply command validates each node before attempting to apply configuration:

- **Node errors**: Skip nodes that failed to initialize or communicate
- **Ready status**: Skip nodes with unmet conditions (e.g., missing network, disk issues) unless `--allow-not-ready` is set
- **Machine stage**: Only process nodes in Running, Maintenance, or Booting stages

## Post-apply Stabilization

After applying configuration to a node, the command waits until its static
pods (e.g. the control-plane components) run their updated manifests: kubelet
restarts a changed static pod only on its next poll, tens of seconds after the
apply, while the node still reports ready. Then the node must stay ready for
`--stabilization-duration` (default: 30 seconds) with:

- Report as ready
- Have no unmet conditions
- Reach a stable state

This check is automatically skipped if:

- All nodes are in maintenance mode (fresh install)
- The `--skip-stabilization` flag is set
- No configuration changes were applied

## Bootstrap

When `--auto-bootstrap` is enabled, after all configurations are applied, the command will:

1. Select the first control plane node
1. Call the ETCD bootstrap API
1. Retry for up to 10 minutes if the call fails

This is typically used when bringing up a new cluster for the first time, and has no influence if the cluster is already bootstrapped.
