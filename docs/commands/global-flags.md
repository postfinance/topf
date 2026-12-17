# Global Flags

These flags work with every command:

| Flag                   | Environment Variable     | Default     | Description                                               |
| ---------------------- | ------------------------ | ----------- | --------------------------------------------------------- |
| `--topfconfig`         | `TOPFCONFIG`             | `topf.yaml` | Path to the topf.yaml configuration file                  |
| `--nodes-filter` | `TOPF_NODES_FILTER` | - | Go regular expression for the `host` of the nodes to work on. Matches any part of the name, so use e.g. `^node1$` for one node. Only for `apply`, `upgrade`, `reset`, `render` and `nodes` |
| `--log-level`          | `LOG_LEVEL`              | `info`      | Logging level (debug, info, warn, error)                  |
| `--json-log`           | `TOPF_JSON_LOG`          | `false`     | Emit JSON logs instead of human-readable text             |
| `--confirm`            | `TOPF_CONFIRM`           | `true`      | Confirm any changes before applying them                  |
| `--redact`             | `TOPF_REDACT`            | `true`      | Redact [secrets and private keys](../secrets.md#redaction) from output               |
| `--submit-to-factory`  | `TOPF_SUBMIT_TO_FACTORY` | `false`     | Submit [schematics](../talos-image.md#schematics) to the image factory API (default: compute IDs locally) |
