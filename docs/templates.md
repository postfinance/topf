# Templates

Files ending in `.yaml.tpl` ([patches](configuration-model.md)) or `.tpl` ([schematics](talos-image.md#schematics)) are rendered as Go templates. They receive the complete `topf.yaml` configuration plus the node being rendered. Use Go field names, not YAML keys (e.g. `.Node.SchematicID`, not `.Node.schematicId`).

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

## Functions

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

## Examples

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

To use different documents depending on the node's running Talos version, see [install disk](configuration-model.md#install-disk).
