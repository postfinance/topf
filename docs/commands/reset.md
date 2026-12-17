# Reset Command

The `reset` command resets Talos nodes by wiping system partitions and/or user disks, then shuts them down (or reboots them). Its wipe flags mirror `talosctl reset`, see [Resetting a Machine](https://docs.siderolabs.com/talos/v1.14/configure-your-talos-cluster/lifecycle-management/resetting-a-machine).

By default, the whole system disk is wiped, including the Talos installation: the node only comes back in maintenance mode if it boots from an ISO or PXE. With `--system-labels-to-wipe STATE,EPHEMERAL`, Talos stays installed and the node boots from its disk into maintenance mode.

All selected nodes are reset, one after the other without waiting in between: without [`--nodes-filter`](global-flags.md), the whole cluster. TOPF asks for each node separately and resets it right after you confirm, before asking about the next one. Nodes already in maintenance mode are skipped.

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--wipe-mode` | `all` | Which disks to wipe: `all`, `system-disk` or `user-disks` |
| `--system-labels-to-wipe` | - | Only wipe the system partitions with these labels (e.g. `STATE,EPHEMERAL`) and keep the others intact. If unset, all system partitions are wiped |
| `--user-disks-to-wipe` | - | User disk devices to wipe (e.g. `/dev/sdb`) |
| `--graceful` | `true` | Cordon and drain the node and leave etcd before resetting. Set it to `false` when that can't work, e.g. on a broken cluster or for the last control-plane node |
| `--reboot` | `false` | Reboot the node after the reset instead of shutting it down. Implied by `--wait-for-maintenance` |
| `--wait-for-maintenance` | `false` | Reboot the nodes and wait until all of them are in maintenance mode |
| [`--nodes-filter`](global-flags.md) | - | Regex pattern to filter which nodes to operate on (global flag) |

Each flag can also be set as an environment variable: `TOPF_` and the name in uppercase, e.g. `--wipe-mode` → `TOPF_WIPE_MODE`.

## Example Usage

```bash
# Wipe the whole system disk and shut down (default)
topf reset

# Keep Talos installed, reboot into maintenance mode and wait for it
topf reset --system-labels-to-wipe STATE,EPHEMERAL --wait-for-maintenance

# Only wipe user disks, leave the system disk untouched
topf reset --wipe-mode user-disks --user-disks-to-wipe /dev/sdb

# Reinstall a single node
topf reset --nodes-filter '^node1$' --wait-for-maintenance && topf apply --nodes-filter '^node1$'
```
