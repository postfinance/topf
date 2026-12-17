# Secrets Command

The `secrets` command prints the [secrets bundle](../secrets.md#secrets-bundle) of the cluster. Useful to back it up, to move it to another [secrets provider](../providers.md#secrets-provider), or to use it with `talosctl gen config --with-secrets`.

If there is no bundle yet, it asks, generates a new one and stores it in `secrets.yaml`, [encrypted with SOPS](../secrets.md#encrypt-the-bundle) if configured, or with the secrets provider. So you don't need to redirect the output to a file. Set [`--confirm=false`](global-flags.md) to generate it without asking, e.g. in a pipeline.

!!! warning
    The output is **not redacted**, even with `--redact`: it contains the private keys and tokens of the cluster.

## Example Usage

```bash
# Print the bundle, or generate and store a new one
topf secrets

# Generate a new bundle without asking and without printing it
topf secrets --confirm=false > /dev/null
```
