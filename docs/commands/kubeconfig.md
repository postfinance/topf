# Kubeconfig Command

The `kubeconfig` command generates a kubeconfig with a new [client certificate](https://kubernetes.io/docs/reference/access-authn-authz/authentication/), signed by the cluster's Kubernetes CA. It doesn't connect to the cluster: the kubeconfig points to `clusterEndpoint`, and its context is called `<user>@<clusterName>`.

Kubernetes can't revoke client certificates: one stays valid until it expires or the CA changes. By default, it's in the group `system:masters`, which has full admin access and [bypasses RBAC](https://kubernetes.io/docs/concepts/security/rbac-good-practices/). So keep the validity short.

## Flags

| Flag | Default | Description |
| ---- | ------- | ----------- |
| `--validity` | `12h` | How long the certificate is valid |
| `--user` | `topf` | User of the certificate (CN) |
| `--groups` | `system:masters` | Groups of the certificate (O). Can be repeated |

## Example Usage

```bash
topf kubeconfig > kubeconfig
export KUBECONFIG=$(pwd)/kubeconfig
kubectl get nodes
```

## Limited Access

TOPF doesn't create any RBAC objects. For a kubeconfig with less access, bind a group to a role in the cluster, e.g. to the [built-in](https://kubernetes.io/docs/reference/access-authn-authz/rbac/) `view` ClusterRole:

```yaml
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: viewers
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: view
subjects:
  - apiGroup: rbac.authorization.k8s.io
    kind: Group
    name: viewers
```

Then generate a kubeconfig for that group:

```bash
topf kubeconfig --validity 1h --user alice --groups viewers > kubeconfig
```
