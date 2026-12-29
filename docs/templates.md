# Templates

Files ending in `.tpl` are rendered as Go templates, separately for each node. This works for:

- [Patches](configuration-model.md), e.g. `all/01-hostname.yaml.tpl`
- [Schematic files](talos-image.md#schematics), e.g. `schematic.yaml.tpl`

For example, to label each node with its region and rack, add them as `data` in `topf.yaml`:

```yaml
data:
  region: eu-west-1

nodes:
  - host: node1
    ip: 192.168.1.100
    role: control-plane
    data:
      rack: A3
```

Then use them in a patch, e.g. `all/01-node-labels.yaml.tpl`:

```yaml
apiVersion: v1alpha1
kind: KubeNodeConfig
labels:
  topology.kubernetes.io/region: {{ .Data.region }}
  topology.kubernetes.io/zone: {{ .Node.Data.rack }}
```

To check the result, run [`topf render`](commands/render.md). It writes the machine config of each node to `output/` without changing anything on the nodes.

## More Examples

Set a kubelet argument per node:

```yaml
apiVersion: v1alpha1
kind: KubeletConfig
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

## Fields

Templates can use all values from `topf.yaml` and the node they are rendered for. The names are those of the Go fields, not the YAML keys, e.g. `.Node.SchematicID` instead of `.Node.schematicId`.

| Field | Description |
| ----- | ----------- |
| `.ClusterName` | Cluster name |
| `.ClusterEndpoint` | Cluster endpoint URL. Prints as a string; use `.ClusterEndpoint.String` with string functions or `eq`, `.ClusterEndpoint.Host` for `host:port` |
| `.KubernetesVersion` | Kubernetes version (if set) |
| `.TalosVersion`, `.ConfigVersion` | Cluster Talos version and config version (if set) |
| `.SchematicID` | Cluster schematic ID as written in `topf.yaml` (may be an `@file` reference or empty) |
| `.Factory`, `.Platform`, `.SecureBoot` | Cluster-level settings (if set) |
| `.Data.<key>` | Global data |
| `.Nodes` | All configured nodes, including provider nodes; not limited by `--nodes-filter`. Each has the configuration fields of `.Node` |
| `.Node.Host`, `.Node.Role`, `.Node.IP`, `.Node.Classes`, `.Node.Data.<key>` | Node configuration |
| `.Node.TalosVersion`, `.Node.ConfigVersion`, `.Node.SchematicID`, `.Node.Factory`, `.Node.Platform`, `.Node.SecureBoot` | Per-node overrides as written in `topf.yaml` (empty if not set) |
| `.Node.ResolvedSchematicID` | Effective schematic ID (node → cluster → default, `@file` resolved). Empty in schematic templates |
| `.Node.ResolvedConfigVersion` | Talos version whose config format is generated for the node, without `v` prefix: `configVersion` (node → cluster), then the running version, then `talosVersion` (node → cluster → default). Check it when the config format changes, see [the example](upgrading-talos.md#if-the-config-format-changes) |

### Live Node Data

These fields contain what the running node reports. They are set by `apply`, `upgrade`, `reset` and `render --online`, and empty if the node can't be reached or with a plain `render`.

| Field | Description |
| ----- | ----------- |
| `.Node.RuntimeData.TalosVersion` | Talos version the node is running, without `v` prefix. To check the config format, use `.Node.ResolvedConfigVersion` instead |
| `.Node.RuntimeData.SchematicID` | Schematic ID the node is running |
| `.Node.RuntimeData.Stage` | Stage the node is in (`booting`, `installing`, `maintenance`, `running`, `rebooting`, `shutting down`, `resetting`, `upgrading`) |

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
| `semverCompare "<constraint>" <version>` | [Semver constraint comparison](https://docs.atom.codes/sprout/registries/semver); use a prerelease floor like `">= 1.15.0-0"` to also match RCs |
