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
| Stage | [Machine stage](https://docs.siderolabs.com/talos/v1.14/reference/api#runtimemachinestage), e.g. `maintenance` or `running`. `unknown` if the node can't be reached |
| Ready | `✓` or `✗` |
| Unmet Conditions | Why the node is not ready |
| Schematic | Running schematic ID, first 8 characters |
| Talos | Running Talos version |
| Error | Why the node couldn't be queried, e.g. because it's unreachable |

## Example Usage

`worker-1` waits in maintenance mode, `worker-2` can't be reached:

```console
$ topf nodes
+----------+----------+--------+-------------+-------+------------------+-------------+---------+--------------------------------+
| HOST     | IP       | ROLE   | STAGE       | READY | UNMET CONDITIONS | SCHEMATIC   | TALOS   | ERROR                          |
+----------+----------+--------+-------------+-------+------------------+-------------+---------+--------------------------------+
| worker-1 | 10.5.0.4 | worker | maintenance | ✓     |                  | 37656798... | 1.13.13 |                                |
| worker-2 | 10.5.0.9 | worker | unknown     | ✗     |                  |             |         | failed to create client: conne |
|          |          |        |             |       |                  |             |         | ction failed: dial tcp 10.5.0. |
|          |          |        |             |       |                  |             |         | 9:50000: i/o timeout           |
+----------+----------+--------+-------------+-------+------------------+-------------+---------+--------------------------------+
```

The YAML output has the same data, but with the full schematic ID, the full error and all [node fields](../configuration.md#node-fields) from `topf.yaml` or the nodes provider:

```console
$ topf nodes -o yaml
- node:
    host: worker-1
    ip: 10.5.0.4
    endpoint: 10.5.0.4
    role: worker
    classes:
        - gpu
    data:
        rack: r12
    talosVersion: 1.14.7
    schematicId: 376567988ad370138ad8b2698212367b8edcb69b5fd68c80be1f2ec7d603b4ba
    factory: factory.talos.dev
    platform: metal
    secureboot: true
  machinestatus:
    stage: maintenance
    status:
        ready: true
        unmetConditions: []
  schematic: 376567988ad370138ad8b2698212367b8edcb69b5fd68c80be1f2ec7d603b4ba
  talosversion: 1.13.13
- node:
    host: worker-2
    ip: 10.5.0.9
    role: worker
  machinestatus:
    stage: unknown
    status:
        ready: false
        unmetConditions: []
  schematic: ""
  talosversion: ""
  error: 'failed to create client: connection failed: dial tcp 10.5.0.9:50000: i/o timeout'
```
