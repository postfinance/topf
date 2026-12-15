# Talosconfig Command

The `talosconfig` command generates a Talos client configuration from the cluster's secrets bundle.

## Behavior

The generated talosconfig:

- Uses a client certificate valid for **1 year** (configurable via `--validity`)
- Grants the `os:admin` role (configurable via `--roles`)
- Is signed by the cluster's Talos CA
- Uses `talosEndpoints` as endpoints, or the [endpoints](../configuration.md#talos-api-endpoints) of all control-plane nodes if not set
- Lists all nodes by `ip`, or `host` if not set

## Example Usage

```bash
# Output talosconfig to stdout
topf talosconfig

# Save and use with talosctl
topf talosconfig > talosconfig
export TALOSCONFIG=$(pwd)/talosconfig
talosctl version

# Short-lived, read-only talosconfig
topf talosconfig --validity 1h --roles os:reader > talosconfig
```
