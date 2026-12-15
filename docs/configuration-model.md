# Configuration Model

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

Within each folder, patches are applied in **lexicographical order**. Later patches take precedence over earlier ones when the same field is set. This layering is useful for per-node overrides — for example, pinning a different [installer image](commands/upgrade.md#installer-image) on a single host.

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
| `.yaml.tpl` / `.yml.tpl` | Go-templated strategic merge patch |

!!! warning
    JSON patches (RFC 6902) are **not supported**. They have been deprecated in Talos starting from v1.12.

Empty patches (comments only, whitespace, `{}`, `[]`, `null`) are automatically skipped.

## Secret Resolution

TOPF reads all non-template files (including `topf.yaml` itself) through a two-stage pipeline:

1. **SOPS decryption** — if a file is SOPS-encrypted, it is decrypted automatically. If SOPS is not installed, unencrypted files are read as-is.
1. **vals evaluation** — after decryption, any [vals](https://github.com/helmfile/vals) references (e.g. `ref+vault://`, `ref+file://`) are resolved. If no vals references are present, this step is skipped. The `vals` binary must be on `PATH` when vals references are used.

Nodes provider output is passed through vals as well; SOPS does not apply.

Templates (`.tpl`) are not SOPS-decrypted; SOPS-encrypted templates are rejected. They are rendered first, then the output is passed through vals, so references can be built dynamically (e.g. `ref+sops://secrets.yaml#/{{ .Node.Host }}/token`). To use secrets in templates, use data in a SOPS-encrypted `topf.yaml` or vals references.

This is useful for keeping sensitive values (e.g. private keys, credentials, tokens) out of version control — either by encrypting the entire file with SOPS, or by referencing secrets from an external store via [vals](https://github.com/helmfile/vals).

## Templating

Templates (`.yaml.tpl` patches and `.tpl` schematics) receive the complete `topf.yaml` configuration plus the node being rendered. Use Go field names, not YAML keys (e.g. `.Node.SchematicID`, not `.Node.schematicId`).

| Field | Description |
| ------- | ------------- |
| `.ClusterName` | Cluster name |
| `.ClusterEndpoint` | Cluster endpoint URL. Prints as a string; use `.ClusterEndpoint.String` with string functions or `eq`, `.ClusterEndpoint.Host` for `host:port` |
| `.KubernetesVersion` | Kubernetes version (if set) |
| `.TalosVersion` | Cluster Talos version (if set) |
| `.SchematicID` | Cluster schematic ID as written in `topf.yaml` (may be an `@file` reference or empty) |
| `.Factory`, `.Platform`, `.SecureBoot` | Cluster-level settings (if set) |
| `.Data.<key>` | Global data |
| `.Nodes` | All configured nodes, including provider nodes; not limited by `--nodes-filter`. Each has the configuration fields of `.Node` |
| `.Node.Host`, `.Node.Role`, `.Node.IP`, `.Node.Classes`, `.Node.Data.<key>` | Node configuration |
| `.Node.TalosVersion`, `.Node.SchematicID`, `.Node.Factory`, `.Node.Platform`, `.Node.SecureBoot` | Per-node overrides as written in `topf.yaml` (empty if not set) |
| `.Node.ResolvedSchematicID` | Effective schematic ID (node → cluster → default, `@file` resolved). Empty in schematic templates |
| `.Node.RuntimeData.TalosVersion` | Talos version reported by the **live node** (no `v` prefix; empty when rendering offline or before the node was contacted) |
| `.Node.RuntimeData.SchematicID` | Schematic ID reported by the live node |
| `.Node.RuntimeData.Stage` | Machine stage reported by the live node (`booting`, `installing`, `maintenance`, `running`, `rebooting`, `shutting down`, `resetting`, `upgrading`) |

Runtime data is collected from live nodes by `apply`, `upgrade`, `reset`, and `render --online`. When rendering offline (`render` without `--online`), all runtime fields are empty.

### Template Functions

In addition to the [built-in Go template functions](https://pkg.go.dev/text/template#hdr-Functions), the functions of sprout's [`all` registry group](https://docs.atom.codes/sprout/groups/all) are available, with the [`regex`](https://docs.atom.codes/sprout/registries/regex) registry in place of `regexp`.

A few commonly used functions:

| Function | Description |
| ---------- | ------------- |
| `env "VAR"` | Value of the environment variable `VAR`, or an empty string if unset |
| `default "x" .Val` | `.Val`, or `"x"` if `.Val` is empty |
| `toYAML`, `toJSON` | Serialize a value |
| `indent N`, `nindent N` | Indent every line by `N` spaces; `nindent` adds a leading newline |
| `base64Encode`, `base64Decode` | Base64 encode / decode |
| `semverCompare "<constraint>" <version>` | [Semver constraint comparison](https://docs.atom.codes/sprout/registries/semver); use a prerelease floor like `">= 1.14.0-0"` to also match RCs |

### Examples

Use per-node data in a patch:

```yaml
machine:
  kubelet:
    extraArgs:
      provider-id: {{ .Node.Data.uuid }}
```

Render a map from `data:` as node labels:

```yaml
apiVersion: v1alpha1
kind: KubeNodeConfig
labels: {{ get "labels" .Node.Data | default dict | toYAML | nindent 2 }}
```

Add all control-plane hosts as certificate SANs:

```yaml
machine:
  certSANs:
{{- range .Nodes }}
{{- if eq .Role "control-plane" }}
    - {{ .Host }}
{{- end }}
{{- end }}
```

Use the `env` function in a multi-document template to conditionally configure a registry mirror:

```yaml
{{ if env "REGISTRY_MIRROR" -}}
apiVersion: v1alpha1
kind: RegistryMirrorConfig
name: ghcr.io
endpoints:
  - url: {{ env "REGISTRY_MIRROR" }}
{{- end }}
```

Branch on the node's **running** Talos version — useful for mixed-version clusters during the Talos 1.13 → 1.14 transition, where the install disk is configured via `UnattendedInstallConfig` on >= 1.14 and via the deprecated `.machine.install` on older nodes:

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

> **Note:** `UnattendedInstallConfig` and `.machine.install` are mutually exclusive — Talos >= 1.14 rejects a config containing both, and `.machine.install` is deprecated. Branching templates like the one above are the recommended way to express the install disk while a cluster straddles versions.

#### etcd settings on Talos 1.15

For Talos >= 1.15, the generated control-plane config contains `EtcdCAConfig` and `EtcdMemberConfig` documents. They are mutually exclusive with `cluster.etcd`, so a patch that sets `cluster.etcd` results in an invalid config:

```text
etcd config is already set in v1alpha1 config (.cluster.etcd)
```

Move the settings to `EtcdMemberConfig`. Talos 1.14 rejects that document next to its generated `cluster.etcd`, so branch on the version while upgrading from 1.14 to 1.15. For example, `control-plane/10-etcd.yaml.tpl`:

```yaml
{{ if semverCompare ">= 1.15.0-0" .Node.RuntimeData.TalosVersion -}}
apiVersion: v1alpha1
kind: EtcdMemberConfig
advertisedSubnets:
  - 10.0.0.0/24
extraArgs:
  quota-backend-bytes: "8589934592"
{{ else -}}
cluster:
  etcd:
    advertisedSubnets:
      - 10.0.0.0/24
    extraArgs:
      quota-backend-bytes: "8589934592"
{{ end -}}
```

Once all nodes run Talos 1.15, only the `EtcdMemberConfig` document is needed.
