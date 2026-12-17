# Talos Version & Image

Talos is installed and upgraded with an installer image. TOPF builds its name from `topf.yaml`. With only the version set:

```yaml
talosVersion: 1.14.7
```

nodes get this image:

```text
factory.talos.dev/metal-installer/376567988ad370138ad8b2698212367b8edcb69b5fd68c80be1f2ec7d603b4ba:v1.14.7
```

Each part of the name comes from a field. Change it to get another image:

| Part | Field | Default |
| ---- | ----- | ------- |
| `factory.talos.dev` | [`factory`](#factory) | `factory.talos.dev` |
| `metal` | [`platform`](#platform) | `metal` |
| `-installer` or `-installer-secureboot` | [`secureboot`](#secure-boot) | `false` |
| `376567…` | [`schematicId`](#schematics) | Talos without extensions |
| `v1.14.7` | `talosVersion` | bundled version |

All of them can also be set [per node](#per-node-override). To roll out a change, see [Upgrade Talos](upgrading-talos.md).

## Platform

The [platform](https://docs.siderolabs.com/talos/v1.14/learn-more/talos-platform-configuration) tells Talos where it runs. It decides where Talos gets its configuration and network settings from, e.g. from the cloud's metadata service with `aws`. Use `metal` for physical servers and virtual machines without such a service, e.g. Proxmox or KVM.

```yaml
platform: aws
```

Set it to the platform of the image you booted the nodes from.

## Secure Boot

For nodes that boot with [Secure Boot](https://docs.siderolabs.com/talos/v1.14/platform-specific-installations/bare-metal-platforms/secureboot), set:

```yaml
secureboot: true
```

## Factory

To use your own image factory, e.g. in an air-gapped environment, set its address:

```yaml
factory: factory.example.com
```

## Schematics

A schematic lists what the [image factory](https://docs.siderolabs.com/talos/v1.14/learn-more/image-factory) adds to the Talos image, such as system extensions and kernel arguments.

### Use a schematic ID

Select the extensions on the [image factory website](https://factory.talos.dev). It shows the ID of the schematic, which you can use directly:

```yaml
schematicId: 376567988ad370138ad8b2698212367b8edcb69b5fd68c80be1f2ec7d603b4ba
```

### Use a schematic file

To see in Git what the image contains, or to use different schematics per node, write the schematic into a file instead, e.g. `schematic.yaml` next to `topf.yaml`:

```yaml
customization:
  extraKernelArgs:
    - net.ifnames=0
  systemExtensions:
    officialExtensions:
      - siderolabs/iscsi-tools
      - siderolabs/qemu-guest-agent
```

Reference it in `topf.yaml` with an `@`:

```yaml
schematicId: "@schematic.yaml"
```

#### Register new schematics

The image factory can only build images for schematics it knows. Register a schematic once after creating or changing it:

```bash
topf schematic-ids --submit-to-factory
```

You can also add `--submit-to-factory` to any other command, e.g. `topf apply`. Without it, TOPF only calculates the ID of the schematic and doesn't contact the factory.

To check if the factory knows a schematic, run `curl https://factory.talos.dev/schematics/<id>`.

#### Different schematics per node

Either set another `schematicId` on the [node](#per-node-override), or use a [template](templates.md), e.g. `schematic.yaml.tpl`:

```yaml
customization:
  systemExtensions:
    officialExtensions:
      - siderolabs/qemu-guest-agent
      {{- if has "storage" .Node.Classes }}
      - siderolabs/iscsi-tools
      {{- end }}
```

The [example cluster](https://github.com/postfinance/topf/tree/main/example) uses this to install the NVIDIA drivers only on nodes with a GPU.

## Per-node override

`talosVersion`, `schematicId`, `platform`, `secureboot` and `factory` can also be set on a single node. The node's value wins over the cluster's. For example, to try out a new Talos version on one node, and to give another one a different schematic:

```yaml
talosVersion: 1.14.7
schematicId: "@schematic.yaml"

nodes:
  - host: node1
    ip: 192.168.1.100
    role: control-plane
    talosVersion: 1.14.8
  - host: node2
    ip: 192.168.1.101
    role: worker
    schematicId: "@schematic-gpu.yaml"
  - host: node3
    ip: 192.168.1.102
    role: worker
```

Here, `node1` gets Talos 1.14.8, `node2` its own schematic, and `node3` everything from the cluster.

## Custom images

To use an image that isn't built by the image factory, e.g. with your own kernel, set it in a [patch](configuration-model.md). It takes precedence over the image from `topf.yaml`:

```yaml
apiVersion: v1alpha1
kind: UnattendedInstallConfig
installer:
  image: ghcr.io/acme/talos-installer:v1.14.7
```

`topf upgrade` decides from the name of the image whether a node needs an upgrade. It takes the Talos version from the tag, and the schematic ID from the last part of the path, as in `factory.talos.dev/metal-installer/<schematic ID>:v1.14.7`. Both are compared with what the node runs.

Custom images usually have no schematic ID in their path, so only the version is compared. The tag must therefore be the Talos version, and a new image with the same version isn't rolled out by `topf upgrade`.

## Supported versions

TOPF is built for Talos v1.14. Installing Talos v1.13 and v1.14, and upgrading from v1.13 to v1.14, is covered by end-to-end tests.
