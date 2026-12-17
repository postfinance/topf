# Providers

Providers are your own binaries or scripts that TOPF runs: to get nodes, to store the secrets bundle, or to check the health of the cluster. They can be written in any language.

Set a provider in `topf.yaml` in one of three ways:

| Value | Example | Runs |
| ----- | ------- | ---- |
| Name | `my-provider` | `my-provider` from `PATH` |
| Relative path | `./my-provider`, `bin/my-provider` | The file relative to the directory of `topf.yaml` |
| Absolute path | `/opt/topf/my-provider` | The file at that path |

## Nodes Provider

Gets the nodes from somewhere else, e.g. a cloud API, Terraform state or a CMDB. Use it instead of `nodes` in `topf.yaml`, or to add more nodes to them. A host may only be listed once.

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
- The `data` field is optional and can carry arbitrary key-value pairs for use in [patch templates](templates.md) via `.Node.Data.<key>`
- Values may contain [vals](https://github.com/helmfile/vals) references (e.g. `ref+vault://…`), resolved like in `topf.yaml`

`--nodes-filter` applies to all nodes, from `topf.yaml` and from the provider.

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

Reads and stores the [secrets bundle](secrets.md#secrets-bundle) instead of the local `secrets.yaml`, e.g. in OpenBao or a secrets management platform of your company.

### Binary Contract

When `secretsProvider` is set, the binary is invoked with two subcommands:

**Get secrets:**

```bash
<binary> secrets get <clusterName>
```

- Output the secrets bundle as YAML to **stdout**
- Empty output means secrets don't exist yet (not an error)

!!! warning
    On empty output, TOPF generates a new bundle and passes it to `put`. If the binary can't read the bundle, e.g. because the store isn't reachable, it must exit with an error instead of printing nothing. Otherwise it overwrites the secrets of your cluster.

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

### Example: Vault

Stores the bundle in Vault, in the KV secrets engine `secret` at `topf/<clusterName>`. Requires the `vault` CLI, logged in to Vault.

```bash
#!/usr/bin/env bash
# called as: vault-secrets.sh secrets get|put <clusterName>
# stores the bundle in the KV engine "secret" of Vault, at topf/<clusterName>
set -euo pipefail

path="topf/$3"

case "$2" in
  get)
    err=$(mktemp)
    trap 'rm -f "$err"' EXIT

    if vault kv get -mount=secret -field=bundle "$path" 2>"$err"; then
      exit 0
    fi

    # no bundle yet: print nothing, so that topf generates one
    if grep -q '^No value found at ' "$err"; then
      exit 0
    fi

    # any other error must fail, or topf would overwrite the bundle
    cat "$err" >&2
    exit 1
    ;;
  put)
    vault kv put -mount=secret "$path" bundle=- > /dev/null
    ;;
esac
```

## Healthcheck Provider

Checks the health of the cluster after each changed node, e.g. that your storage has finished rebuilding its replicas or that no alerts are firing. `topf apply` and `topf upgrade` wait for each changed node to become stable, but that says nothing about the workloads. TOPF only continues with the next node if the binary succeeds.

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
# uses topf.yaml in the current folder, pass --topfconfig if it is elsewhere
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
