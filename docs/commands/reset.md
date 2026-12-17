# Reset Command

The `reset` command resets Talos nodes by wiping system partitions and/or user disks, followed by a reboot (or shutdown). Its wipe flags mirror `talosctl reset`, see [Resetting a Machine](https://docs.siderolabs.com/talos/v1.14/configure-your-talos-cluster/lifecycle-management/resetting-a-machine).

By default, the whole system disk is wiped, including the Talos installation: the node only comes back in maintenance mode if it boots from an ISO or PXE. With `--system-labels-to-wipe STATE,EPHEMERAL`, Talos stays installed and the node boots from its disk into maintenance mode.

TOPF asks for each node separately and resets it right after you confirm, before asking about the next one. Nodes already in maintenance mode are skipped.

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--wipe-mode` | `all` | Which disks to wipe: `all`, `system-disk` or `user-disks` |
| `--system-labels-to-wipe` | - | Only wipe the system partitions with these labels (e.g. `STATE,EPHEMERAL`) and keep the others intact. If unset, all system partitions are wiped |
| `--user-disks-to-wipe` | - | User disk devices to wipe (e.g. `/dev/sdb`) |
| `--graceful` | `true` | Attempt to cordon/drain the node and leave etcd before resetting |
| `--reboot` | `true` | Reboot the machine after reset. If `false`, shut it down instead. The default will change to `false` in a future release (matching `talosctl`); set it explicitly to keep the current behavior |
| `--wait-for-maintenance` | `false` | Wait for all reset nodes to reach maintenance mode before returning. Requires `--reboot` |
| [`--nodes-filter`](global-flags.md) | - | Regex pattern to filter which nodes to operate on (global flag) |

Each flag can also be set as an environment variable: `TOPF_` and the name in uppercase, e.g. `--wipe-mode` → `TOPF_WIPE_MODE`.

### Removed flags

These flags (and their environment variables) have been removed and now fail with an error:

| Flag | Replacement |
|------|-------------|
| `--full` | Omit `--full` / `--full=true` (wiping all system partitions is the default). Replace `--full=false` with `--system-labels-to-wipe STATE,EPHEMERAL` |
| `--shutdown` | Replace `--shutdown` with `--reboot=false` and `--shutdown=false` with `--reboot` |

## Example Usage

```bash
# Wipe all system partitions (default)
topf reset

# Only wipe STATE and EPHEMERAL
topf reset --system-labels-to-wipe STATE,EPHEMERAL

# Additionally wipe user disks
topf reset --user-disks-to-wipe /dev/sdb,/dev/sdc

# Only wipe user disks, leave the system disk untouched
topf reset --wipe-mode user-disks --user-disks-to-wipe /dev/sdb

# Reset and shut down instead of rebooting
topf reset --reboot=false

# Reset specific nodes
topf reset --nodes-filter "node[1-2]"

# Reset and wait for nodes to enter maintenance mode (useful for chaining with apply)
topf reset --wait-for-maintenance
```
