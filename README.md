# TOPF - Talos Orchestrator by PostFinance

<img src="docs/assets/logo.svg" alt="TOPF logo" width="200">

[![Latest Release](https://img.shields.io/github/v/release/postfinance/topf)](https://github.com/postfinance/topf/releases/latest)
[![License](https://img.shields.io/github/license/postfinance/topf)](LICENSE)

TOPF manages [Talos](https://www.talos.dev/) clusters from a folder of small
YAML files that you keep in Git. A single binary bootstraps, configures,
upgrades and resets all nodes of a cluster. Tested with Talos 1.14 and 1.15.
Older versions likely work, but are not tested.

**[Documentation](https://postfinance.github.io/topf/latest/)**

```text
mycluster
├── topf.yaml          # cluster, versions, nodes
├── all/               # patches for all nodes
├── control-plane/     # patches by role
├── worker/
├── class/gpu/         # patches for a group of nodes
└── node/node1/        # patches for a single node
```

```bash
brew install postfinance/tap/topf
```

For other installation options and your first cluster, see
[Getting Started](https://postfinance.github.io/topf/latest/getting-started/).

[Example](example/) · [Contributing](CONTRIBUTING.md) · [License](LICENSE)
