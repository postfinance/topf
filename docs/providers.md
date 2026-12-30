# Providers

Providers are your own binaries or scripts that TOPF runs: to get nodes, to store the secrets bundle, or to check the health of the cluster. They can be written in any language. For all of them:

- TOPF passes the cluster name and other values as arguments
- A non-zero exit code is an error and stops TOPF
- stderr is shown to the user

Set a provider in `topf.yaml` in one of three ways:

| Value | Example | Runs |
| ----- | ------- | ---- |
| Name | `my-provider` | `my-provider` from `PATH` |
| Relative path | `./my-provider`, `bin/my-provider` | The file relative to the directory of `topf.yaml` |
| Absolute path | `/opt/topf/my-provider` | The file at that path |

## Nodes Provider

Gets the nodes from somewhere else, e.g. a cloud API, Terraform state or a CMDB. Use it instead of `nodes` in `topf.yaml`, or to add more nodes to them. A host may only be listed once.

```bash
<binary> nodes <clusterName>
```

Prints a YAML list of nodes to stdout, with the same [fields](configuration.md#node-fields) as `nodes` in `topf.yaml`. Values may contain [vals](secrets.md#with-vals) references:

```yaml
- host: node2
  ip: 192.168.1.11
  role: worker
  data:
    rack: A3
```

```yaml
# topf.yaml
nodesProvider: ./nodes.sh
```

### Example: Terraform

Takes the nodes from Terraform or OpenTofu, e.g. if you create your servers there. Add an output with the list of nodes to the Terraform code, here for servers on Hetzner Cloud with the role as a label:

```hcl
output "nodes" {
  value = [
    for name, server in hcloud_server.nodes : {
      host = name
      ip   = server.ipv4_address
      role = server.labels.role
    }
  ]
}
```

The provider prints this output. JSON is valid YAML, so TOPF can read it directly:

```bash
#!/bin/sh
# called as: nodes.sh nodes <clusterName>
# prints the output "nodes" of the Terraform code in infra/ next to this script
cd "$(dirname "$0")/infra" && exec tofu output -json nodes
```

## Secrets Provider

Reads and stores the [secrets bundle](secrets.md#secrets-bundle) instead of the local `secrets.yaml`, e.g. in Vault or a secrets management platform of your company.

```bash
<binary> secrets get <clusterName>
<binary> secrets put <clusterName>
```

- `get` prints the bundle as YAML to stdout, or nothing if there is none yet
- `put` reads the bundle from stdin. TOPF calls it after generating a new bundle

!!! warning
    If `get` prints nothing, TOPF generates a new bundle and passes it to `put`. If the binary can't read the bundle, e.g. because the store isn't reachable, it must exit with an error. Otherwise it overwrites the secrets of your cluster.

```yaml
# topf.yaml
secretsProvider: ./vault-secrets.sh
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

Checks the health of the cluster after each changed node, e.g. that your storage has finished rebuilding its replicas or that no alerts are firing. `topf apply` and `topf upgrade` wait for each changed node to become stable, but that says nothing about the workloads.

```bash
<binary> healthcheck <clusterName> <nodeName>
```

- `<nodeName>` is the `host` of the node that was just changed
- Exit code `0` continues with the next node. Retries and timeouts are up to the binary

It runs once the node is stable and, for `topf upgrade`, uncordoned. It doesn't run for unchanged nodes, with `--dry-run`, `--stage` or `--skip-healthcheck-provider`, or when applying to a new cluster (all nodes in maintenance mode).

With `--max-parallel` greater than 1, other workers may be changing while the check runs. Keep the default of 1 if your check has to protect storage replicas.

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

### Example: Prometheus alerts

Waits up to 30 minutes until no alerts with the label `severity: critical` are firing. Your alert rules already know what healthy means for your workloads. Requires `curl` and `jq`, and Prometheus reachable at `PROMETHEUS_URL`.

```bash
#!/usr/bin/env bash
# called as: prometheus.sh healthcheck <clusterName> <nodeName>
# waits until no critical alerts are firing
set -euo pipefail

: "${PROMETHEUS_URL:?set PROMETHEUS_URL, e.g. https://prometheus.example.com}"

firing() {
  curl -fsS --max-time 10 "$PROMETHEUS_URL/api/v1/alerts" | jq -r '
    .data.alerts[]
    | select(.state == "firing" and .labels.severity == "critical")
    | .labels.alertname'
}

# errors when querying Prometheus count as unhealthy
deadline=$((SECONDS + ${TIMEOUT:-1800}))
until alerts=$(firing) && [[ -z $alerts ]]; do
  if ((SECONDS >= deadline)); then
    echo "critical alerts still firing: ${alerts:-unknown, query failed}" >&2
    exit 1
  fi
  sleep "${INTERVAL:-15}"
done
```

Many alerts only fire after some minutes, set with `for` in the rule. To catch them, wait before the first check, e.g. with a `sleep` at the start of the script.

## Stabilization Provider

Extends the built-in stabilization of `topf apply` and `topf upgrade` with your own checks of the changed node, e.g. that the Pods of a DaemonSet are ready on it.

```mermaid
flowchart LR
    change["topf apply<br/>topf upgrade"] --> stabilize["Built-in<br/>stabilization"]
    stabilize --> provider[["Stabilization<br/>provider"]]
    provider --> uncordon["Uncordon<br/>(upgrade only)"]
    uncordon --> healthcheck[["Healthcheck<br/>provider"]]
```

The stabilization provider decides if the changed node is stable, the [healthcheck provider](#healthcheck-provider) if it's safe to continue with the next node.

```bash
<binary> stabilization <clusterName> <nodeName>
```

- `<nodeName>` is the `host` of the node that was just changed
- Exit code `0` continues. Any other exit code stops, and a node that was drained stays cordoned until you run `topf upgrade` again and the check passes. Retries and timeouts are up to the binary

It runs after the built-in stabilization and, for `topf upgrade`, before the node is uncordoned. It doesn't run for unchanged nodes, with `--dry-run`, `--stage` or `--skip-stabilization`, or when applying to a new cluster (all nodes in maintenance mode).

```yaml
# topf.yaml
stabilizationProvider: ./daemonsets.sh
```

### Example: DaemonSet pods

Waits up to 5 minutes until all DaemonSet pods on the node are ready, e.g. the CNI and CSI plugins that other pods need to start there. Requires `kubectl` and `jq`, and a `host` that matches the Kubernetes node name.

```bash
#!/usr/bin/env bash
# called as: daemonsets.sh stabilization <clusterName> <nodeName>
set -euo pipefail

KUBECONFIG=$(mktemp)
export KUBECONFIG
trap 'rm -f "$KUBECONFIG"' EXIT
# uses topf.yaml in the current folder, pass --topfconfig if it is elsewhere
topf kubeconfig > "$KUBECONFIG"

not_ready() {
  # ensure the node exists: its Kubernetes name can differ from the host in
  # topf.yaml, and the query below finds no pods for an unknown node
  kubectl get node "$1" --request-timeout=10s > /dev/null || return

  kubectl get pods -A --field-selector "spec.nodeName=$1" -o json --request-timeout=10s | jq -r '
    .items[]
    | select(any(.metadata.ownerReferences[]?; .kind == "DaemonSet"))
    | select(any(.status.conditions[]?; .type == "Ready" and .status == "True") | not)
    | "\(.metadata.namespace)/\(.metadata.name)"'
}

# errors when querying Kubernetes count as not ready
deadline=$((SECONDS + ${TIMEOUT:-300}))
until pods=$(not_ready "$3") && [[ -z $pods ]]; do
  if ((SECONDS >= deadline)); then
    echo "DaemonSet pods still not ready: ${pods:-unknown, see the errors above}" >&2
    exit 1
  fi
  sleep "${INTERVAL:-5}"
done
```

A single broken DaemonSet pod stops the upgrade. To only wait for the important ones, replace `-A` with `-n <namespace>`, or add a label selector with `-l`.
