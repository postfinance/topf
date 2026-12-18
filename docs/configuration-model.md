# Patches

The final machine configuration for each node is assembled from a series of configuration documents (patches) which are merged together. This is similar to how `talosctl` applies `--config-patch` flags — each patch is a partial Talos machine configuration that gets strategically merged into the result. See the Talos documentation on [patches](https://docs.siderolabs.com/talos/v1.15/configure-your-talos-cluster/system-configuration/patching) and the [configuration reference](https://docs.siderolabs.com/talos/v1.15/reference/configuration/overview).

## Merge Order

Patches are applied in the following order:

1. **`all/`** — applied to all nodes
1. **`<role>/`** — applied to nodes matching the role (`control-plane` or `worker`)
1. **`class/<class>/`** — applied to nodes listing that class in their `classes`, in the order listed
1. **`node/<host>/`** — applied only to that specific node

Classes group nodes that share traits beyond their role, e.g. a hardware type or the presence of a GPU.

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

## Patch Files

Patches are files ending in `.yaml` or `.yml`. Add `.tpl` (e.g. `01-hostname.yaml.tpl`) to use them as [templates](templates.md). A file can contain several documents, separated by `---`.

All other files are ignored. To disable a patch, rename it, e.g. to `01-vip.yaml.bak`. Empty patches are skipped, e.g. if a template renders to nothing.

## Deleting Configuration

Patches can also remove something from the configuration with `$patch: delete`, either a whole document or a single field. For example, to use another CNI than Flannel:

```yaml
apiVersion: v1alpha1
kind: KubeFlannelCNIConfig
$patch: delete
```

Or to remove a label that Talos sets on control-plane nodes by default:

```yaml
apiVersion: v1alpha1
kind: KubeNodeConfig
labels:
  node.kubernetes.io/exclude-from-external-load-balancers:
    $patch: delete
```

See the [Talos documentation](https://docs.siderolabs.com/talos/v1.15/configure-your-talos-cluster/system-configuration/patching#patch-machine-configuration-using-strategic-merge-patches) for details.

## Common Patches

### Install disk

For example `all/00-installation.yaml`:

```yaml
apiVersion: v1alpha1
kind: UnattendedInstallConfig
provisioning:
  diskSelector:
    match: disk.dev_path == "/dev/vda"
  wipe: false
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
