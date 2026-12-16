# Talos Version & Image

Each node is installed and upgraded with an installer image. It determines the Talos version and the system extensions of the node.

## Version and schematic

Set `talosVersion` and optionally `schematicId` in `topf.yaml`:

```yaml
talosVersion: 1.14.7
schematicId: 376567988ad370138ad8b2698212367b8edcb69b5fd68c80be1f2ec7d603b4ba
```

This generates `factory.talos.dev/metal-installer/<schematicId>:v<talosVersion>` as the base installer image. Since this patch is applied first, any subsequent installer image patch (shared or node-level) will override it. The factory and platform can be customized via `factory` and `platform` in `topf.yaml` (or per node).

> **Talos >= 1.14**: the installer image is injected as an
> `UnattendedInstallConfig` document (`.machine.install` is deprecated and
> mutually exclusive with it). For older nodes it is still injected as
> `machine.install.image`. Override patches must use the matching form for
> the node's version.

To roll out a new version, see [Upgrade Talos](upgrading-talos.md).

## Schematics

Instead of hard-coding a schematic ID hash, you can reference a schematic definition file using the `@` prefix:

```yaml
schematicId: "@schematic.yaml"
```

Topf will:

1. Read the file (relative to the directory containing topf.yaml) with secrets resolved like patches (see [Secrets](secrets.md#sops-and-vals))
1. If the path ends in `.tpl`, render it through Go templates with the same data available as [patch templates](templates.md)
1. Compute the schematic ID locally from the canonical YAML representation
1. Use the schematic ID for config generation and installer image URLs

This allows you to define your extensions declaratively:

`schematic.yaml`:

```yaml
customization:
  systemExtensions:
    officialExtensions:
      - siderolabs/qemu-guest-agent
      - siderolabs/nvidia-container-toolkit
```

For templated schematics (`.yaml.tpl`), the full [patch context](templates.md) is available:

`schematic.yaml.tpl`:

```yaml
customization:
  systemExtensions:
    officialExtensions:
      - siderolabs/qemu-guest-agent
      {{- if eq .Node.Role "worker" }}
      - siderolabs/nvidia-container-toolkit
      {{- end }}
```

By default, schematic IDs are computed locally without network calls. This works for any schematic that has already been registered with the image factory, since the ID is a deterministic hash of the canonical YAML.

For **new** schematics that the factory has never seen, you must use the global flag `--submit-to-factory` to register them — the factory cannot build images for an ID it doesn't know about. After the initial submission, local computation works for subsequent runs.

!!! tip
    You can check whether a schematic is already known to the factory:

    ```bash
    curl https://factory.talos.dev/schematics/<id>
    ```

    Returns the schematic YAML if found, or `schematic not found` if unknown.

## Per-node override

Every field can also be set on a single node, e.g. to try out a new version:

```yaml
nodes:
  - host: node1
    ip: 192.168.1.100
    role: control-plane
    talosVersion: 1.14.7
```

## Installer image patch

Alternatively, manage the installer image explicitly via a patch. The target image for each node comes from the installer image field in the assembled node configuration (i.e. the last patch takes precedence). For Talos >= 1.14 the patch looks like:

`all/00-install.yaml`:

```yaml
apiVersion: v1alpha1
kind: UnattendedInstallConfig
installer:
  image: factory.talos.dev/metal-installer/376567988ad370138ad8b2698212367b8edcb69b5fd68c80be1f2ec7d603b4ba:v1.14.0
```

For Talos < 1.14, use the legacy form:

```yaml
machine:
  install:
    image: factory.talos.dev/metal-installer/376567988ad370138ad8b2698212367b8edcb69b5fd68c80be1f2ec7d603b4ba:v1.12.0
```

As [patches](configuration-model.md) of a single node are merged last, a patch in `node/<host>/` overrides the image only for that host.

## Custom images

Images that are not built by the image factory work as well, e.g. `ghcr.io/acme/talos-installer:v1.14.0` with a custom kernel or your own extensions. Their tag must be the Talos version. As they have no schematic ID, only the version is compared: `topf upgrade` doesn't install the image if the node already runs that Talos version, e.g. after switching to a custom image or rebuilding it. Install it with `talosctl` instead:

```bash
talosctl upgrade -n <node> --image ghcr.io/acme/talos-installer:v1.14.0
```

An image can be pinned by digest in addition to the tag (`...:v1.14.0@sha256:...`). The digest is not used to decide whether a node needs an upgrade.
