# Talosconfig Command

The `talosconfig` command generates a talosconfig for `talosctl` with a new client certificate, signed by the cluster's Talos CA. It doesn't connect to the cluster.

- **Endpoints**, how `talosctl` reaches the cluster: `talosEndpoints`, or the [endpoints](../configuration.md#talos-api-endpoints) of all control-plane nodes
- **Nodes**, what `talosctl` acts on without `-n`: the `ip` or `host` of the nodes

Like in Kubernetes, the certificate can't be revoked: it stays valid until it expires or the CA changes. The default is a full admin for a year, the same as `talosctl gen config`, so use a shorter validity or fewer roles for anything but your own use.

## Flags

| Flag | Default | Description |
| ---- | ------- | ----------- |
| `--validity` | `8760h` (1 year) | How long the certificate is valid |
| `--roles` | `os:admin` | [Talos roles](https://docs.siderolabs.com/talos/v1.14/security/rbac) of the certificate, e.g. `os:operator` or `os:reader`. Can be repeated |
| [`--nodes-filter`](global-flags.md) | - | Only list the matching nodes. The endpoints stay the same (global flag) |

## Example Usage

```bash
topf talosconfig > talosconfig
export TALOSCONFIG=$(pwd)/talosconfig
talosctl version

# Short-lived and read-only, e.g. for a pipeline
topf talosconfig --validity 1h --roles os:reader > talosconfig

# talosctl without -n only acts on the workers
topf talosconfig --nodes-filter '^worker-' > talosconfig
```
