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
| Schematic | Running schematic ID |
| Talos | Running Talos version |
| Error | Errors while querying the node |

## Example Usage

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

The YAML output has one entry per node with these fields:

| Field | Description |
| ----- | ----------- |
| `node` | All [node fields](../configuration.md#node-fields) from `topf.yaml` or the nodes provider. Secrets in `data` are [redacted](../secrets.md#redaction) |
| `machineStatus` | What Talos reports: `stage` and `status` with `ready` and `unmetConditions` (`name` and `reason` each), see [MachineStatusSpec](https://pkg.go.dev/github.com/siderolabs/talos/pkg/machinery/resources/runtime#MachineStatusSpec) |
| `runningSchematicId` | Schematic ID the node runs, unlike `node.schematicId`, which is the configured one |
| `runningTalosVersion` | Talos version the node runs, unlike `node.talosVersion`, which is the configured one |
| `error` | Errors while querying the node. Omitted if there were none |

```console
$ topf nodes --nodes-filter '^(controlplane-2|worker-1)$' -o yaml
- node:
    host: controlplane-2
    ip: 10.5.0.3
    role: control-plane
    data:
        rack: r12
  machineStatus:
    stage: maintenance
    status:
        ready: true
        unmetConditions: []
  runningSchematicId: 376567988ad370138ad8b2698212367b8edcb69b5fd68c80be1f2ec7d603b4ba
  runningTalosVersion: 1.13.13
- node:
    host: worker-1
    ip: 10.5.0.4
    endpoint: 10.5.0.4
    role: worker
    classes:
        - gpu
    data:
        rack: r14
    talosVersion: 1.14.7
    schematicId: 376567988ad370138ad8b2698212367b8edcb69b5fd68c80be1f2ec7d603b4ba
    factory: factory.talos.dev
    platform: metal
    secureboot: true
  machineStatus:
    stage: maintenance
    status:
        ready: true
        unmetConditions: []
  runningSchematicId: 376567988ad370138ad8b2698212367b8edcb69b5fd68c80be1f2ec7d603b4ba
  runningTalosVersion: 1.13.13
```
