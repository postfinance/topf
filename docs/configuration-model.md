# Patches

The final machine configuration for each node is assembled from a series of configuration documents (patches) which are merged together. This is similar to how `talosctl` applies `--config-patch` flags — each patch is a partial Talos machine configuration that gets strategically merged into the result.

## Merge Order

Patches are applied in the following order:

1. **`all/`** — applied to all nodes
1. **`<role>/`** — applied to nodes matching the role (`control-plane` or `worker`)
1. **`class/<class>/`** — applied to nodes listing that class in their `classes`, in the order listed
1. **`node/<host>/`** — applied only to that specific node

!!! tip
    The per-host directory is `node/` (singular), not `nodes/` as each `<host>/` subfolder targets a single node at a time.

Classes group nodes that share traits beyond their role, e.g. a hardware type or the presence of a GPU. Unlike the other folders, a class folder must exist: a class without a matching `class/<class>/` folder is reported as an error, to catch typos.

Within each folder, patches are applied in **lexicographical order**. Later patches take precedence over earlier ones when the same field is set. This layering is useful for per-node overrides — for example, pinning a different [Talos version](talos-image.md#per-node-override) on a single host.

A typical cluster folder looks like this:

```text
.
├── all
│   └── 01-installation.yaml
├── control-plane
│   ├── 01-vip.yaml
│   ├── 02-disable-discovery.yaml
│   └── 03-allow-cp-scheduling.yaml
├── worker
│   └── 01-worker-taints.yaml
├── class
│   └── gpu
│       └── 01-nvidia-modules.yaml
├── node
│   └── node1
│       └── 01-some-nodespecific-patch.yaml
└── topf.yaml
```

!!! tip
    Prefix patch filenames with a number (e.g. `01-`, `02-`) to make the merge order explicit and predictable.

## Patch Formats

Patches can be provided in several formats:

| Extension            | Format                             |
| -------------------- | ---------------------------------- |
| `.yaml` / `.yml`     | Strategic merge patch              |
| `.yaml.tpl` / `.yml.tpl` | Strategic merge patch rendered as a [Go template](templates.md) |

!!! warning
    JSON patches (RFC 6902) are **not supported**. They have been deprecated in Talos starting from v1.12.

Empty patches (comments only, whitespace, `{}`, `[]`, `null`) are automatically skipped.

## Common Patches

### Install disk

For Talos >= 1.14, e.g. `all/00-installation.yaml`:

```yaml
apiVersion: v1alpha1
kind: UnattendedInstallConfig
provisioning:
  diskSelector:
    match: disk.dev_path == "/dev/vda"
  wipe: false
```

For Talos < 1.14:

```yaml
machine:
  install:
    disk: /dev/vda
```

The two forms are mutually exclusive: Talos >= 1.14 rejects a config containing both, and `.machine.install` is deprecated. While a cluster runs both versions, use a [template](templates.md) that branches on the node's **running** Talos version, e.g. `all/00-installation.yaml.tpl`:

```yaml
{{ if semverCompare ">= 1.14.0-0" .Node.RuntimeData.TalosVersion -}}
apiVersion: v1alpha1
kind: UnattendedInstallConfig
provisioning:
  diskSelector:
    match: disk.dev_path == "/dev/vda"
  wipe: false
{{ else -}}
machine:
  install:
    disk: /dev/vda
{{ end -}}
```

### Hostname

By default, Talos generates hostnames automatically (e.g. `talos-XXX-XXX`). The `host` value in `topf.yaml` is used by TOPF for display, logging, and node selection — it is **not** automatically applied as the Talos hostname.

To use the configured `host` value as the hostname, add a `HostnameConfig` patch. Create `all/01-hostname.yaml.tpl`:

```yaml
apiVersion: v1alpha1
kind: HostnameConfig
auto: "off"
hostname: {{ .Node.Host }}
```
