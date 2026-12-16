# Secrets Command

The `secrets` command prints the [secrets bundle](../secrets.md#secrets-bundle) of the cluster to stdout. If there is none yet, it generates a new one and stores it in `secrets.yaml` or with the [secrets provider](../providers.md#secrets-provider), so there is no need to redirect the output to a file.

!!! warning
    The printed bundle is **not redacted**, even when `--redact` is enabled: it contains the actual secrets, so take care when piping or copying the output.

Before generating a new bundle, topf prompts for confirmation. In CI/CD pipelines, use `--confirm=false` to skip the prompt.

## Example Usage

```bash
# Load existing secrets, or generate and store a new bundle (prompts first)
topf secrets

# Generate secrets without confirmation (e.g. in CI)
topf secrets --confirm=false
```
