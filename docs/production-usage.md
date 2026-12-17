# Run in CI

Keep the folder of your cluster in Git, and let a pipeline apply changes instead of running TOPF on your machine. Changes are then reviewed in merge requests, and the job log shows what was applied.

## Pipeline

In merge requests, show the diff:

```bash
topf apply --dry-run
```

On the main branch, apply it:

```bash
topf apply --confirm=false
```

`--dry-run` exits with code `2` if there are changes, `0` if there are none, and `1` on errors. Use it e.g. to mark merge requests with changes, or to detect drift in a scheduled job. The same works for `topf upgrade`.

## What the runner needs

- **No prompts**: `--confirm=false`, or the environment variable `TOPF_CONFIRM=false`.
- **Access to the Talos API** of the nodes, port `50000`, see [Talos API endpoints](configuration.md#talos-api-endpoints). `topf upgrade` also needs the Kubernetes API at `clusterEndpoint`, to drain the nodes.
- **The secrets**: for [SOPS](secrets.md) with age, the key in a secret variable, e.g. `SOPS_AGE_KEY`. Or a [secrets provider](providers.md#secrets-provider) with its own credentials.
- **TOPF**: e.g. the container image `ghcr.io/postfinance/topf`. It only contains `topf`, so for SOPS or vals, build your own image.

Secrets are [redacted](secrets.md#redaction) in the output by default, so they don't end up in the job log.

## Example: Shared patches

Several clusters can share their patches from another Git repository. The pipeline clones it into `patchesDir` before running TOPF, at a version that you set per cluster in `data`:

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

To roll out a change of the shared patches, update `ref` cluster by cluster.

## Example: PostFinance

At PostFinance, TOPF runs in a GitLab CI pipeline with:

- A **nodes provider** binary that fetches the node list from an internal inventory system
- A **secrets provider** binary that retrieves the secrets bundle from the corporate secrets management tool
- A **shared config repository** referenced via `data.configSource`, pulled by the pipeline before apply
- Per-cluster `topf.yaml` files that only contain cluster identity, node definitions, and the config version to use
