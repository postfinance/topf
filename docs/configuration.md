# topf.yaml

The `topf.yaml` file describes your cluster: its name, its versions and its nodes. Everything else about the machine configuration goes into [patches](configuration-model.md), in subfolders next to `topf.yaml` such as `all/` or `control-plane/`.

A minimal example:

```yaml
clusterName: mycluster
clusterEndpoint: https://192.168.1.100:6443
kubernetesVersion: 1.38.0
talosVersion: 1.15.0

nodes:
  - host: node1
    ip: 192.168.1.100
    role: control-plane
```

Values can be encrypted with SOPS or reference an external secret store, see [Secrets](secrets.md).

## Cluster Fields

| Field | Default | Description |
| ----- | ------- | ----------- |
| `clusterName` | **required** | Name of the cluster. Also used in the names of the contexts in the generated kubeconfig and talosconfig |
| `clusterEndpoint` | **required** | URL of the Kubernetes API, e.g. `https://192.168.1.100:6443`. With a single control-plane node, this is the address of that node. With several, use a [virtual IP](https://docs.siderolabs.com/talos/v1.15/networking/advanced/vip), a load balancer or a DNS name that points to all of them |
| `kubernetesVersion` | **required** | Kubernetes version in the machine config, i.e. the image versions of the kubelet, API server, scheduler etc. **Changing it and running `topf apply` is not the recommended way to upgrade**, see [Upgrade Kubernetes](kubernetes-upgrade.md) |
| `talosVersion` | bundled version | Talos version of the nodes, e.g. `1.15.0`. `topf upgrade` rolls out a change, `topf apply` does not. See [Upgrade Talos](upgrading-talos.md). Should always be set, as the default changes with TOPF updates |
| `configVersion` | version the node is running | Talos version whose machine config format TOPF generates, e.g. `1.14`. Set it to [keep the old format](upgrading-talos.md#keep-the-old-config-format) after an upgrade, or before a [downgrade](upgrading-talos.md#downgrade). Must not be a newer minor version than the node is running |
| `schematicId` | no extensions | System extensions and kernel arguments of the Talos image: a schematic ID of the image factory, or a file such as `"@schematic.yaml"`. Changes are also rolled out by `topf upgrade`. See [Schematics](talos-image.md#schematics) |
| `platform` | `metal` | Platform the nodes run on, e.g. `metal`, `aws` or `gcp`. See [platforms](https://docs.siderolabs.com/talos/v1.15/learn-more/talos-platform-configuration) in the Talos docs |
| `secureboot` | `false` | Use the installer image for [Secure Boot](https://docs.siderolabs.com/talos/v1.15/platform-specific-installations/bare-metal-platforms/secureboot) |
| `factory` | `factory.talos.dev` | [Image factory](https://docs.siderolabs.com/talos/v1.15/learn-more/image-factory) to pull the installer image from, e.g. if you host your own |
| `nodes` | **required** | List of [nodes](#node-fields). Optional if a `nodesProvider` is set |
| `data` | - | Your own values for use in [templates](templates.md), as a map. Values can be anything, including lists and nested maps. E.g. `region: eu-west-1` is available as `.Data.region` |
| `patchesDir` | directory of topf.yaml | Directory with the [patches](configuration-model.md), i.e. the folders `all/`, `control-plane/` etc. Relative to the directory of `topf.yaml` |
| `secretsPath` | `secrets.yaml` | Path of the [secrets bundle](secrets.md#secrets-bundle). Relative to the directory of `topf.yaml` |
| `talosEndpoints` | - | Addresses to reach the Talos API of the nodes through, e.g. a load balancer, if you can't reach them directly. See [Talos API Endpoints](#talos-api-endpoints) |
| `nodesProvider` | - | Optional custom binary that returns a list of nodes. Use it instead of `nodes`, or to add more nodes to it. See [nodes provider](providers.md#nodes-provider) |
| `secretsProvider` | - | Optional custom binary that reads and stores the secrets bundle, e.g. in Vault. Without it, TOPF reads and writes the file at `secretsPath`. See [secrets provider](providers.md#secrets-provider) |
| `healthcheckProvider` | - | Optional custom binary that checks the health of the cluster after each changed node. See [healthcheck provider](providers.md#healthcheck-provider) |
| `stabilizationProvider` | - | Optional custom binary that waits until a changed node is stable. See [stabilization provider](providers.md#stabilization-provider) |

## Node Fields

Each entry in `nodes` has the following fields:

| Field | Default | Description |
| ----- | ------- | ----------- |
| `host` | **required** | Name of the node, short or fully qualified. Used in the output, for [`--nodes-filter`](commands/global-flags.md) and for patches in `node/<host>/`. Not set as hostname automatically, see [Hostname](configuration-model.md#hostname) |
| `role` | **required** | `control-plane` or `worker` |
| `ip` | `host` | IP address of the node. Without it, TOPF connects to `host` via DNS |
| `classes` | - | Groups the node belongs to, e.g. `[gpu]`. Adds the patches from `class/gpu/`, see [merge order](configuration-model.md#merge-order) |
| `data` | - | Like the cluster field `data`, but for this node. E.g. `rack: A3` is available as `.Node.Data.rack` |
| `endpoint` | `talosEndpoints`, then `ip` | Address (`host[:port]`) to reach the Talos API of this node, if it differs from `ip`, e.g. behind a port forwarding. See [Talos API Endpoints](#talos-api-endpoints) |
| `talosVersion`, `configVersion`, `schematicId`, `platform`, `secureboot`, `factory` | [cluster field](#cluster-fields) | Override the cluster field of the same name for this node. The cluster's `configVersion` also applies to nodes with their own `talosVersion`, so a node on an older Talos version may need its own `configVersion` too |

## Talos API Endpoints

By default, TOPF connects to each node directly, using its `ip` or `host`. You only need endpoints if that isn't possible, e.g. because the nodes are behind a load balancer.

TOPF uses the first of these that is set:

1. `endpoint` of the node
1. `talosEndpoints` of the cluster. If the node can't be reached through them, TOPF tries its `ip` or `host`
1. `ip` of the node
1. `host` of the node

Endpoints work like in `talosctl`: TOPF connects to the endpoint (`--endpoints`), which forwards the request to the `ip` or `host` of the node (`--nodes`).

- With an endpoint, the node that forwards the request must be able to resolve and reach the `ip` or `host`. Your machine doesn't need to.
- Nodes in maintenance mode can't be reached through other nodes. TOPF must reach them directly, at their own `endpoint`, `ip` or `host`.
- If the endpoint is a load balancer or another address that the nodes don't know about, add it to `machine.certSANs` with a [patch](configuration-model.md) on the nodes behind it. Otherwise the connection fails with a certificate error. The IPs and hostnames of the nodes work without this.
- The port defaults to `50000`.

## Full Example

```yaml
clusterName: mycluster
clusterEndpoint: https://192.168.1.100:6443
kubernetesVersion: 1.38.0

# Talos version and system extensions
talosVersion: 1.15.0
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
# secretsProvider: /path/to/secrets-provider
# nodesProvider: /path/to/nodes-provider
# healthcheckProvider: /path/to/healthcheck-provider
# stabilizationProvider: /path/to/stabilization-provider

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
