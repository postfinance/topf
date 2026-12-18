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

## Tips

### Keep generated files out of Git

Commit `secrets.yaml` only [encrypted](secrets.md), and never commit generated configs. A `.gitignore` like the one of the [example cluster](https://github.com/postfinance/topf/tree/main/example):

```gitignore
output/
kubeconfig
talosconfig
```

### Share patches between clusters

Keep shared patches in their own repository, and let the pipeline clone them into `patchesDir`, at a version set per cluster in `data`. A change of the shared patches is then rolled out cluster by cluster:

```yaml
# topf.yaml
clusterName: prod-cluster-01
clusterEndpoint: https://10.0.0.100:6443
kubernetesVersion: 1.38.0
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

Add `config/` to the `.gitignore` as well.
