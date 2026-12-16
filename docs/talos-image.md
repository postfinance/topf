# Talos Version & Image

Talos is installed and upgraded with an installer image. It contains the Talos version and the system extensions of the node. TOPF builds the name of the image from `topf.yaml`:

```yaml
talosVersion: 1.14.7
schematicId: "@schematic.yaml"
```

Without a `schematicId`, nodes get Talos without any extensions. To roll out a change of the version or the schematic, see [Upgrade Talos](upgrading-talos.md).

## Schematics

A schematic lists what the [image factory](https://docs.siderolabs.com/talos/v1.14/learn-more/image-factory) adds to the Talos image, such as system extensions and kernel arguments. For example, `schematic.yaml` next to `topf.yaml`:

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

### Register new schematics

The image factory can only build images for schematics it knows. Register a schematic once after creating or changing it:

```bash
topf schematic-ids --submit-to-factory
```

You can also add `--submit-to-factory` to any other command, e.g. `topf apply`. Without it, TOPF only calculates the ID of the schematic and doesn't contact the factory.

To check if the factory knows a schematic, run `curl https://factory.talos.dev/schematics/<id>`.

### Different schematics per node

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

### Use a schematic ID

If you already have the ID of a schematic, e.g. from the [image factory website](https://factory.talos.dev), you can use it directly:

```yaml
schematicId: 376567988ad370138ad8b2698212367b8edcb69b5fd68c80be1f2ec7d603b4ba
```

## Per-node override

`talosVersion`, `schematicId`, `platform`, `secureboot` and `factory` can also be set on a single node, e.g. to try out a new version:

```yaml
nodes:
  - host: node1
    ip: 192.168.1.100
    role: control-plane
    talosVersion: 1.14.7
```

## Custom images

To use an image that isn't built by the image factory, e.g. with your own kernel, set it in a [patch](configuration-model.md). It takes precedence over the image from `topf.yaml`:

```yaml
apiVersion: v1alpha1
kind: UnattendedInstallConfig
installer:
  image: ghcr.io/acme/talos-installer:v1.14.7
```

The tag must be the Talos version. You can also pin the image by digest (`...:v1.14.7@sha256:...`).

!!! warning
    `topf upgrade` only compares the Talos version of custom images. If the node already runs that version, e.g. because you only rebuilt the image, install it with `talosctl`:

    ```bash
    talosctl upgrade -n <node> --image ghcr.io/acme/talos-installer:v1.14.7
    ```

## Supported versions

TOPF is built for Talos v1.14. Installing Talos v1.13 and v1.14, and upgrading from v1.13 to v1.14, is covered by end-to-end tests.
