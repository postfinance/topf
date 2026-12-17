# Global Flags

These flags work with every command, before or after its name (`topf --nodes-filter x apply` or `topf apply --nodes-filter x`):

| Flag                   | Environment Variable     | Default     | Description                                               |
| ---------------------- | ------------------------ | ----------- | --------------------------------------------------------- |
| `--topfconfig`         | `TOPFCONFIG`             | `topf.yaml` | Path to the topf.yaml configuration file                  |
| `--nodes-filter`       | `TOPF_NODES_FILTER`      | -           | Regex pattern to filter which nodes to operate on        |
| `--log-level`          | `LOG_LEVEL`              | `info`      | Logging level (debug, info, warn, error)                  |
| `--json-log`           | `TOPF_JSON_LOG`          | `false`     | Emit JSON logs instead of human-readable text             |
| `--confirm`            | `TOPF_CONFIRM`           | `true`      | Confirm any changes before applying them                  |
| `--redact`             | `TOPF_REDACT`            | `true`      | Redact [secrets and private keys](../secrets.md#redaction) from output               |
| `--submit-to-factory`  | `TOPF_SUBMIT_TO_FACTORY` | `false`     | Submit [schematics](../talos-image.md#schematics) to the image factory API (default: compute IDs locally) |

The flags of `apply`, `upgrade` and `reset` can also be set via environment variables, using the `TOPF_` prefix and the flag name in uppercase (e.g. `--dry-run` → `TOPF_DRY_RUN`).

## Filtering Nodes

`--nodes-filter` takes a Go regular expression and selects the nodes whose `host` matches. It matches any part of the name: `node1` also matches `node10`, use `^node1$` for an exact match.

```bash
# A single node
topf apply --nodes-filter "^node1$"

# Nodes 1 to 3
topf upgrade --nodes-filter "^node[1-3]$"
```

It applies to `apply`, `upgrade`, `reset`, `render` and `nodes`. The other commands always use all nodes.
