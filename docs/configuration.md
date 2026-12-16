# topf.yaml

The `topf.yaml` file describes your cluster: its name, its versions and its nodes. Everything else about the machine configuration goes into [patches](configuration-model.md), in subfolders next to `topf.yaml` such as `all/` or `control-plane/`.

A minimal example:

```yaml
clusterName: mycluster
clusterEndpoint: https://192.168.1.100:6443
kubernetesVersion: 1.37.1
talosVersion: 1.14.7

nodes:
  - host: node1
    ip: 192.168.1.100
    role: control-plane
```

Values can be encrypted with SOPS or reference an external secret store, see [Secrets](secrets.md).

## Cluster Fields

| Field               | Required | Default | Description                                                                              |
| ------------------- | -------- | ------- | ---------------------------------------------------------------------------------------- |
| `clusterName`       | Yes      | -       | Name of the Kubernetes cluster                                                           |
| `clusterEndpoint`   | Yes      | -       | Kubernetes API endpoint URL                                                              |
| `kubernetesVersion` | Yes      | -       | Kubernetes version to install                                                            |
| `talosEndpoints`    | No       | -       | Talos API endpoints (`host[:port]`) routing to the nodes, see [Talos API endpoints](#talos-api-endpoints) |
| `talosVersion`      | No       | bundled Talos version | Talos version to install, see [Talos Version & Image](talos-image.md). Can be overridden per node |
| `schematicId`       | No       | default (no extensions) | Talos image factory schematic ID. Can be a hash string or an `@`-prefixed path to a schematic file (see [Schematics](talos-image.md#schematics)). Can be overridden per node |
| `factory`           | No       | `factory.talos.dev` | Talos image factory address. Can be overridden per node |
| `platform`          | No       | `metal` | Talos platform identifier (e.g. `metal`, `aws`, `gcp`). Can be overridden per node |
| `secureboot`        | No       | `false` | Use the secure boot installer variant (`<platform>-installer-secureboot`). Can be overridden per node |
| `patchesDir`        | No       | directory of topf.yaml | Directory containing patch files and node-specific configurations. Relative paths are resolved against the directory containing topf.yaml |
| `secretsPath`       | No       | `<dir of topf.yaml>/secrets.yaml` | Path to secrets.yaml. Relative paths are resolved against the directory containing topf.yaml |
| `secretsProvider`   | No       | -       | Path to binary that manages secrets.yaml                                                 |
| `nodesProvider`     | No       | -       | Path to binary that provides additional nodes                                            |
| `healthcheckProvider` | No     | -       | Path to binary that checks health after each changed node, see [healthcheck provider](providers.md#healthcheck-provider) |
| `data`              | No       | -       | Arbitrary key-value data for use in [patch templates](templates.md) |
| `nodes`             | Yes      | -       | List of [nodes](#node-fields) in the cluster                                             |

## Node Fields

Each entry in the `nodes` list has the following fields:

| Field          | Required | Description                                                                                                     |
| -------------- | -------- | --------------------------------------------------------------------------------------------------------------- |
| `host`         | Yes      | Name of the node. Can be a FQDN or short name. Used for display, logging, `--nodes-filter`, `node/<host>` patches, and as address if `ip` is not set |
| `ip`           | No       | IP address of the node, used as its address instead of resolving `host` via DNS                                  |
| `endpoint`     | No       | Talos API endpoint (`host[:port]`) of the node, see [Talos API endpoints](#talos-api-endpoints). Overrides `talosEndpoints`. Defaults to `ip`, then `host` |
| `role`         | Yes      | Role of the node: `control-plane` or `worker`                                                                   |
| `classes`      | No       | List of classes; patches from `class/<class>/` are applied after role patches (see [merge order](configuration-model.md#merge-order)) |
| `talosVersion` | No       | Overrides the cluster-level `talosVersion` for this node                                                         |
| `schematicId`  | No       | Overrides the cluster-level `schematicId` for this node. Supports `@`-prefixed paths                         |
| `factory`      | No       | Overrides the cluster-level `factory` for this node                                                             |
| `platform`     | No       | Overrides the cluster-level `platform` for this node                                                             |
| `secureboot`   | No       | Overrides the cluster-level `secureboot` for this node                                                          |
| `data`         | No       | Arbitrary key-value data for use in [patch templates](templates.md) via `.Node.Data.<key>` |

## Talos API Endpoints

Topf connects to a node's `endpoint`. If `talosEndpoints` is set, it connects to those instead for nodes without an `endpoint` (like `talosctl --endpoints`), and falls back to the node's address (`ip`, then `host`) if the node isn't reachable through them. For running nodes, whenever topf doesn't connect to the node's address directly, the endpoint routes each request there (like `talosctl --nodes`).

- Nodes in maintenance mode can't be reached through other nodes: their `endpoint` must reach the node itself.
- Routed requests go to the node's `ip` (or `host`): it must be an address of the node itself, reachable from the other nodes.
- The endpoint's host must be in the Talos API certificate (`machine.certSANs`). Node IPs, hostnames and `127.0.0.1` are included by default.
- The port defaults to `50000`.

## Full Example

```yaml
# Required fields
clusterName: mycluster
clusterEndpoint: https://192.168.1.100:6443
kubernetesVersion: 1.37.1

# Optional: Talos version and schematic for installer image generation
talosVersion: 1.14.7
schematicId: 376567988ad370138ad8b2698212367b8edcb69b5fd68c80be1f2ec7d603b4ba

# Optional: Custom image factory and platform (defaults: factory.talos.dev, metal)
# factory: factory.talos.dev
# platform: metal
# secureboot: false

# Optional: Talos API endpoints routing to the nodes, e.g. a load balancer
# talosEndpoints:
#   - talos.example.com

# Optional: Directory containing patches (default: same directory as topf.yaml)
# patchesDir: .

# Optional: Path to secrets.yaml (default: <dir of topf.yaml>/secrets.yaml)
# Relative paths are resolved against the directory containing topf.yaml.
# secretsPath: secrets.yaml

# Optional: Provider binaries for dynamic configuration
secretsProvider: /path/to/secrets-provider
nodesProvider: /path/to/nodes-provider
healthcheckProvider: /path/to/healthcheck-provider

# Optional: Arbitrary data for use in patch templates
data:
  region: us-west-2
  environment: production

# Node definitions
nodes:
  - host: node1
    ip: 172.20.10.2
    role: control-plane
    data:
      uuid: "550e8400-e29b-41d4-a716-446655440000"
  - host: node2
    ip: 172.20.10.3
    endpoint: 127.0.0.1:50002  # per-node Talos API endpoint override
    role: worker
  - host: cloud-node1
    ip: 10.0.1.5
    role: worker
    platform: aws  # per-node platform override
```
