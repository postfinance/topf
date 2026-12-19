<!-- markdownlint-disable MD033 -->

# TOPF - Talos Orchestrator by PostFinance

<p align="center">
  <img src="assets/logo.svg" alt="TOPF logo" width="200">
</p>

TOPF manages [Talos](https://www.talos.dev/) clusters from a folder of small YAML files that you keep in Git. A single binary bootstraps, configures, upgrades and resets all nodes of a cluster. Tested with Talos 1.14 and 1.15. Older versions likely work, but are not tested.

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
topf apply --dry-run   # review the changes
topf apply             # apply them node by node
topf upgrade           # upgrade Talos
```

[Get Started](getting-started.md){ .md-button .md-button--primary }

## Why TOPF

- **Made for Git**: the folder describes the whole cluster, and [secrets](secrets.md) can be encrypted or kept in an external store. Review changes in pull requests, preview them with `topf apply --dry-run` and [apply them from CI](production-usage.md) or your machine.
- **Layered patches**: compose the machine config from [small files](configuration-model.md) per cluster, role, class or node. They are easy to share between clusters.
- **Safe changes**: see a diff and confirm it before anything is applied. TOPF waits until a node is healthy before it continues with the next one.
- **Close to Talos**: TOPF uses the Talos Go libraries and does what you would do with `talosctl`, with the same flags wherever possible.

## Non-goals

- **Multiple clusters**: TOPF manages one cluster at a time. For many clusters, [run it in CI](production-usage.md), once per cluster.
- **Continuous reconciliation**: TOPF is not an operator. Changes are applied when you run it.
- **Kubernetes upgrades**: use `talosctl upgrade-k8s`, see [Upgrade Kubernetes](kubernetes-upgrade.md).

## Alternatives

- **[talosctl](https://www.talos.dev/)**: the official CLI. Can do everything, but you manage the configs and each node yourself.
- **[Omni](https://www.siderolabs.com/omni/)**: the management platform by Sidero Labs with a UI, as SaaS or self-hosted (requires a commercial license for production use).

Feedback and contributions are welcome, see [Contributing](contributing.md) or open an [issue](https://github.com/postfinance/topf/issues).
