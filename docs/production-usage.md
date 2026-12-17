# Run in CI

Keep the folder of your cluster in Git, and let a pipeline apply changes instead of running TOPF on your machine. Changes are then reviewed in merge requests, and the job log shows what was applied.

## Pipeline

In merge requests, show the diff. On the main branch, apply it:

```bash
topf apply --dry-run        # merge requests
topf apply --confirm=false  # main branch
```

`--dry-run` exits with code `2` if there are changes, `0` if there are none, and `1` on errors, e.g. to detect drift in a scheduled job.

Run only one job per cluster at a time, e.g. with `resource_group` in GitLab or `concurrency` in GitHub Actions.

## Runner

The runner needs:

- **TOPF**: download it from [GitHub Releases](https://github.com/postfinance/topf/releases/latest), or copy it into your runner image. The image `ghcr.io/postfinance/topf` has no shell, so it can't run CI scripts itself:

    ```dockerfile
    COPY --from=ghcr.io/postfinance/topf:v0.6.2 /usr/local/bin/topf /usr/local/bin/topf
    ```

- **Access to the nodes**: the [Talos API](configuration.md#talos-api-endpoints) on port `50000`. `topf upgrade` also needs the Kubernetes API at `clusterEndpoint` to drain nodes.
- **The secrets**: for [SOPS](secrets.md) with age the key in a secret variable, e.g. `SOPS_AGE_KEY`, or a [secrets provider](providers.md#secrets-provider).

Secrets are [redacted](secrets.md#redaction) in the job log. For `talosctl` or `kubectl` in a job, create short-lived configs with `topf talosconfig --validity 1h` and `topf kubeconfig --validity 1h`, and don't keep them as artifacts.

## Example: PostFinance

At PostFinance, TOPF runs in GitLab CI with:

- A [nodes provider](providers.md#nodes-provider) that reads the nodes from Terraform
- A [secrets provider](providers.md#secrets-provider) that keeps the secrets bundle in HashiCorp Vault
- Per-cluster `topf.yaml` files without any nodes, but with a lot of `data` for cluster-specific settings, which the shared patches use as [templates](templates.md)
- Shared patches in their own repository. The pipeline clones them into `patchesDir`, at the version set in `data`, so a change is rolled out cluster by cluster:

```yaml
# topf.yaml
clusterName: prod-cluster-01
clusterEndpoint: https://10.0.0.100:6443
kubernetesVersion: 1.37.1
patchesDir: config

data:
  configSource:
    repo: git.example.com/kubernetes/talos-config
    ref: v1.4.0
```

```bash
git clone --branch "$(yq '.data.configSource.ref' topf.yaml)" \
  "https://$(yq '.data.configSource.repo' topf.yaml)" config
topf apply --confirm=false
```
