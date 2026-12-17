# Nodes Command

The `nodes` command lists the nodes and what they report through the Talos API. Useful before an `apply` or `upgrade`, e.g. to see which nodes are not ready or still in maintenance mode.

## Flags

| Flag | Default | Description |
| ---- | ------- | ----------- |
| `--output`, `-o` | `table` | Output format: `table` or `yaml` |
| [`--nodes-filter`](global-flags.md) | - | Regex pattern to filter which nodes to list (global flag) |

## Table Output

| Column | Description |
| ------ | ----------- |
| Host | The node's [`host`](../configuration.md#node-fields) |
| IP | The node's [`ip`](../configuration.md#node-fields), empty if unset |
| Role | The node's [`role`](../configuration.md#node-fields) |
| Stage | Machine stage, e.g. `maintenance` or `running` |
| Ready | `✓` or `✗` |
| Unmet Conditions | Why the node is not ready |
| Schematic | Running schematic ID, first 8 characters |
| Talos | Running Talos version |
| Error | Why the node couldn't be queried, e.g. because it's unreachable |

## Example Usage

Nodes that booted from the ISO and wait in maintenance mode:

```console
$ topf nodes
+----------------+----------+---------------+-------------+-------+------------------+-------------+---------+-------+
| HOST           | IP       | ROLE          | STAGE       | READY | UNMET CONDITIONS | SCHEMATIC   | TALOS   | ERROR |
+----------------+----------+---------------+-------------+-------+------------------+-------------+---------+-------+
| controlplane-1 | 10.5.0.2 | control-plane | maintenance | ✓     |                  | 37656798... | 1.13.13 |       |
| controlplane-2 | 10.5.0.3 | control-plane | maintenance | ✓     |                  | 37656798... | 1.13.13 |       |
| worker-1       | 10.5.0.4 | worker        | maintenance | ✓     |                  | 37656798... | 1.13.13 |       |
+----------------+----------+---------------+-------------+-------+------------------+-------------+---------+-------+
```

The YAML output has the same data, but with the full schematic ID and all fields of the node from `topf.yaml` or the nodes provider (e.g. `class`, `data` or overrides like `talosVersion`):

```console
$ topf nodes --nodes-filter '^worker-1$' -o yaml
- node:
    host: worker-1
    ip: 10.5.0.4
    role: worker
  machinestatus:
    stage: maintenance
    status:
        ready: true
        unmetConditions: []
  schematic: 376567988ad370138ad8b2698212367b8edcb69b5fd68c80be1f2ec7d603b4ba
  talosversion: 1.13.13
```
