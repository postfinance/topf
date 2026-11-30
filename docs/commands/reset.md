# Reset Command

The `reset` command resets Talos node(s) by wiping system partitions and/or user disks, followed by a reboot (or shutdown). Its wipe flags mirror `talosctl reset`.

Nodes already in maintenance mode are automatically skipped.

## Flags

All flags can also be set via environment variables using the `TOPF_` prefix and uppercasing the flag name (e.g. `--wait-for-maintenance` → `TOPF_WAIT_FOR_MAINTENANCE`).

| Flag | Default | Description |
|------|---------|-------------|
| `--wipe-mode` | `all` | Which disks to wipe: `all`, `system-disk` or `user-disks` |
| `--system-labels-to-wipe` | - | Only wipe the system partitions with these labels (e.g. `STATE,EPHEMERAL`) and keep the others intact. If unset, all system partitions are wiped |
| `--user-disks-to-wipe` | - | User disk devices to wipe (e.g. `/dev/sdb`) |
| `--graceful` | `true` | Attempt to cordon/drain the node and leave etcd before resetting |
| `--reboot` | `true` | Reboot the machine after reset. If `false`, shut it down instead. The default will change to `false` in a future release (matching `talosctl`); set it explicitly to keep the current behavior |
| `--wait-for-maintenance` | `false` | Wait for all reset nodes to reach maintenance mode before returning. Requires `--reboot` |
| [`--nodes-filter`](../configuration.md#filtering-nodes) | - | Regex pattern to filter which nodes to operate on (global flag) |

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
