# Global Flags

TOPF supports the following global flags that can be used with any command:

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

The `--nodes-filter` flag accepts a **Go regular expression** and applies to all commands. Only nodes whose `host` matches the pattern will be targeted. The pattern can match any part of the name: `node1` also matches `node10`, use `^node1$` for an exact match. This is useful for operating on a subset of your cluster.

```bash
# Target a single node
topf apply --nodes-filter "^node1$"

# Target nodes 1 through 3
topf apply --nodes-filter "node[1-3]"

# Target all control plane nodes by naming convention
topf reset --nodes-filter "cp-.*"

# Target a specific FQDN
topf upgrade --nodes-filter "^node1.company.tld$"
```

The filter can also be set via the `TOPF_NODES_FILTER` environment variable:

```bash
export TOPF_NODES_FILTER="node[1-3]"
topf apply
```
