# Nodes Command

The `nodes` command lists the nodes and what they report through the Talos API. Useful before an `apply` or `upgrade`, e.g. to see which nodes are not ready or still in maintenance mode.

## Flags

| Flag | Default | Description |
| ---- | ------- | ----------- |
| `--output`, `-o` | `table` | Output format: `table`, or `yaml` with the full schematic ID and all node fields |
| [`--nodes-filter`](global-flags.md) | - | Regex pattern to filter which nodes to list (global flag) |

## Table Output

| Column | Description |
| ------ | ----------- |
| Host | Node hostname |
| IP | Node IP address |
| Role | `control-plane` or `worker` |
| Stage | Machine stage, e.g. `maintenance` or `running` |
| Ready | `✓` or `✗` |
| Unmet Conditions | Why the node is not ready |
| Schematic | Running schematic ID, first 8 characters |
| Talos | Running Talos version |
| Error | Why the node couldn't be queried, e.g. because it's unreachable |

## Example Usage

```bash
topf nodes
topf nodes -o yaml
```
