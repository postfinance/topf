# Render Command

The `render` command generates the machine config of each node from `topf.yaml` and the patches and writes it to `<output>/<hostname>.yaml`. Useful to check the final merged config, or to apply it with other tooling instead of TOPF. To see what would change on the running nodes instead, use [`topf apply --dry-run`](apply.md).

The files contain secrets in plaintext: the cluster PKI, tokens and every decrypted [SOPS or vals value](../secrets.md#secrets-in-your-configuration). Keep them [out of Git](../production-usage.md#keep-generated-files-out-of-git).

## Flags

| Flag             | Default    | Description                                      |
| ---------------- | ---------- | ------------------------------------------------ |
| `--output`, `-o` | `./output` | Directory to write the generated config files    |
| `--online`       | `false`    | Connect to the nodes and fill the [live node data](../templates.md#live-node-data), e.g. the running Talos version. Needed when templates use `.Node.RuntimeData` |
| [`--nodes-filter`](global-flags.md) | - | Regex pattern to filter which nodes to render (global flag) |

## Behavior

For each node, `render` assembles the config from:

1. The Talos version: the running one with `--online`, else the node's `talosVersion`, the cluster's `talosVersion` or the bundled version
1. The `schematicId` of the node or cluster (falls back to the default schematic without extensions)
1. The patches from `all/`, `<role>/`, `class/<class>/` and `node/<host>/`

If a node fails, e.g. because of a template error or because it can't be reached with `--online`, the other nodes are still written, and `render` exits with an error.

## Example Usage

```bash
# Render all node configs to ./output
topf render

# Render with the live node data
topf render --online

# Render only the control-plane nodes to another directory
topf render --nodes-filter '^cp-' -o /tmp/configs
```
