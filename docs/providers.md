# Dynamic Providers

TOPF supports external provider binaries to dynamically supply nodes and secrets instead of relying solely on static configuration, and to check health between nodes.

A provider is either a name that is looked up in `PATH` (`my-provider`) or a path. Relative paths (`./my-provider`) are resolved against the directory of `topf.yaml`.

## Nodes Provider

By default, nodes are defined statically in `topf.yaml`. When `nodesProvider` is set, TOPF executes the binary to fetch additional nodes which are **merged** with the static ones.

### Binary Contract

The binary is invoked as:

```bash
<binary> nodes <clusterName>
```

It must output a YAML list of nodes to **stdout**:

```yaml
- host: dynamic-node-01
  ip: 192.168.1.10
  role: worker
  data:
    uuid: "550e8400-e29b-41d4-a716-446655440000"
    rack: "A3"
- host: dynamic-node-02
  ip: 192.168.1.11
  role: worker
  data:
    uuid: "6ba7b810-9dad-11d1-80b4-00c04fd430c8"
    rack: "B1"
```

- Exit code `0` on success, non-zero on failure
- **stderr** is passed through to the user for diagnostics
- The `data` field is optional and can carry arbitrary key-value pairs for use in [patch templates](configuration-model.md#templating) via `.Node.Data.<key>`
- Values may contain [vals](https://github.com/helmfile/vals) references (e.g. `ref+vault://…`), resolved like in `topf.yaml`

### Merging

Nodes from the binary are appended to nodes defined in `topf.yaml`. All nodes (static + dynamic) are then subject to `--nodes-filter`.

### Configuration

```yaml
# topf.yaml
nodesProvider: /path/to/nodes-provider
nodes:
  - host: static-node-01
    ip: 192.168.1.1
    role: control-plane
```

## Secrets Provider

The secrets provider manages the Talos secrets bundle (`secrets.yaml`) which contains cluster certificates, keys, and tokens.

### Default Behavior (no provider)

Without a `secretsProvider`, TOPF reads from and writes to a local `secrets.yaml` file. The location defaults to `secrets.yaml` next to the config file and can be overridden with `secretsPath`. It automatically attempts SOPS decryption on read and SOPS encryption on write. If SOPS is not installed, or no `.sops.yaml` creation rule matches the file, it falls back to plaintext and logs a warning. Any other SOPS error (for example an unavailable key) aborts the write, so the secrets are never silently stored unencrypted. [vals](https://github.com/helmfile/vals) references in the secrets file are also resolved if present.

### Binary Contract

When `secretsProvider` is set, the binary is invoked with two subcommands:

**Get secrets:**

```bash
<binary> secrets get <clusterName>
```

- Output the secrets bundle as YAML to **stdout**
- Empty output means secrets don't exist yet (not an error)

**Put secrets:**

```bash
<binary> secrets put <clusterName>
```

- The secrets bundle is passed as YAML via **stdin**
- Called when TOPF generates a new secrets bundle

For both commands:

- Exit code `0` on success, non-zero on failure
- **stderr** is passed through to the user

### Configuration

```yaml
# topf.yaml
secretsProvider: /path/to/secrets-provider
```

## Healthcheck Provider

`topf apply` and `topf upgrade` wait for each changed node to become stable, but that says nothing about the workloads, e.g. whether your storage has finished rebuilding its replicas. When `healthcheckProvider` is set, TOPF runs the binary after each changed node and only continues with the next one if it succeeds.

### Binary Contract

```bash
<binary> healthcheck <clusterName> <nodeName>
```

- `<nodeName>` is the `host` of the node that was just changed
- Exit code `0` continues with the next node, non-zero stops the run
- Retries and timeouts are up to the binary, TOPF waits until it exits
- **stderr** is passed through to the user, stdout is ignored

It runs once the node is stable and, for `topf upgrade`, uncordoned. It doesn't run for unchanged nodes, with `--dry-run`, `--stage`, `--skip-post-apply-checks` or `--skip-healthcheck-provider`, or when applying to a new cluster (all nodes in maintenance mode).

If the health check failed, make sure the cluster is healthy before running TOPF again.

With `--max-parallel` greater than 1, other workers may be changing while the check runs. Keep the default of 1 if your check has to protect storage replicas.

### Configuration

```yaml
# topf.yaml
healthcheckProvider: ./longhorn.sh
```

### Example: Longhorn

Waits up to 30 minutes until all Longhorn volumes in use are healthy. Requires `kubectl` and `jq`.

```bash
#!/usr/bin/env bash
# called as: longhorn.sh healthcheck <clusterName> <nodeName>
set -euo pipefail

KUBECONFIG=$(mktemp)
export KUBECONFIG
trap 'rm -f "$KUBECONFIG"' EXIT
topf kubeconfig > "$KUBECONFIG"

# detached volumes are unused and always report "unknown"
healthy() {
  kubectl get volumes.longhorn.io -A -o json --request-timeout=10s | jq -e '
    [.items[] | select(.status.state != "detached" and .status.robustness != "healthy")]
    | length == 0' > /dev/null
}

deadline=$((SECONDS + ${TIMEOUT:-1800}))
until healthy; do
  if ((SECONDS >= deadline)); then
    echo "Longhorn volumes still not healthy" >&2
    exit 1
  fi
  sleep "${INTERVAL:-15}"
done
```

## Use Cases

The provider interface is intentionally simple (a binary with arguments and stdin/stdout) so it can be implemented in any language or as a wrapper around existing tools.

**Nodes provider ideas:**

- Query a cloud API (AWS, GCP, Azure) to discover instances by tag
- Read Terraform state to extract node IPs and metadata
- Query a CMDB or inventory system

**Healthcheck provider ideas:**

- Wait for Longhorn or Rook/Ceph to finish rebuilding
- Query Prometheus for firing alerts
- Probe an application endpoint

**Secrets provider ideas:**

- Store and retrieve the secrets bundle from OpenBao
- Use a database or key-value store as backend
- Integrate with a corporate secrets management platform
