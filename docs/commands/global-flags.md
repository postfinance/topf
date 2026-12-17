# Global Flags

These flags work with every command:

| Flag                   | Environment Variable     | Default     | Description                                               |
| ---------------------- | ------------------------ | ----------- | --------------------------------------------------------- |
| `--topfconfig`         | `TOPFCONFIG`             | `topf.yaml` | Path to the topf.yaml configuration file                  |
| `--nodes-filter` | `TOPF_NODES_FILTER` | - | Go regular expression for the `host` of the nodes to work on. It matches any part of the name: `node1` also matches `node10`. Examples: `^node1$` for one node, `^node[1-3]$` for node1 to node3, `^cp-` for all names starting with `cp-`. Only for `apply`, `upgrade`, `reset`, `render`, `nodes` and `schematic-ids` |
| `--log-level`          | `LOG_LEVEL`              | `info`      | Logging level (debug, info, warn, error)                  |
| `--json-log`           | `TOPF_JSON_LOG`          | `false`     | Emit JSON logs instead of human-readable text             |
| `--confirm`            | `TOPF_CONFIRM`           | `true`      | Confirm any changes before applying them. Set it to `false` in [pipelines](../production-usage.md) |
| `--redact`             | `TOPF_REDACT`            | `true`      | Redact [secrets and private keys](../secrets.md#redaction) from output               |
| `--submit-to-factory`  | `TOPF_SUBMIT_TO_FACTORY` | `false`     | Submit [schematics](../talos-image.md#schematics) to the image factory API (default: compute IDs locally) |
