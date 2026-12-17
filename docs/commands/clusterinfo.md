# Clusterinfo Command

The `clusterinfo` command prints the public information about the cluster as YAML, without private keys or tokens. Useful for other tooling that needs to know the cluster, e.g. to trust its CAs or to list its nodes. Go programs can parse it with [`clusterinfo.ClusterInfo`](https://pkg.go.dev/github.com/postfinance/topf/pkg/clusterinfo#ClusterInfo).

| Field | Description |
| ----- | ----------- |
| `clusterName`, `clusterEndpoint`, `kubernetesVersion` | The [cluster fields](../configuration.md#cluster-fields) of the same name |
| `clusterCA` | Kubernetes CA certificate, PEM and base64-encoded |
| `etcdCA` | etcd CA certificate, PEM and base64-encoded |
| `talosCA` | Talos API CA certificate, PEM and base64-encoded |
| `nodes` | All [node fields](../configuration.md#node-fields) of the nodes. Secrets in `data` are [redacted](../secrets.md#redaction) |

## Flags

| Flag | Default | Description |
| ---- | ------- | ----------- |
| [`--nodes-filter`](global-flags.md) | - | Regex pattern to filter which nodes to list (global flag) |

## Example Usage

```console
$ topf clusterinfo
clusterName: topf-e2e
clusterEndpoint: https://10.5.0.2:6443
clusterCA: LS0tLS1CRUdJTiBDRVJU...
etcdCA: LS0tLS1CRUdJTiBDRVJU...
talosCA: LS0tLS1CRUdJTiBDRVJU...
kubernetesVersion: 1.37.3
nodes:
    - host: controlplane-1
      ip: 10.5.0.2
      role: control-plane
      classes:
        - special
    - host: controlplane-2
      ip: 10.5.0.3
      role: control-plane
      data:
        backlog: "1005"
    - host: worker-1
      ip: 10.5.0.4
      role: worker
```
