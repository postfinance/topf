# Secrets

Which way you keep a secret out of Git in plain text depends on what it is:

| Secret | Options |
| ------ | ------- |
| [`secrets.yaml`](#secrets-bundle), the keys of the cluster | Encrypt it with [SOPS](https://github.com/getsops/sops), reference an external store such as Vault with [vals](https://github.com/helmfile/vals), or use a [secrets provider](providers.md#secrets-provider) |
| [Secrets in your configuration](#secrets-in-your-configuration), e.g. a registry password in a patch | Encrypt them with SOPS, or reference an external store with vals |

## Secrets Bundle

The Talos secrets bundle contains the private keys, tokens and certificates of the cluster. TOPF generates it the first time it is needed, or when you run [`topf secrets`](commands/secrets.md), and stores it in `secrets.yaml` next to `topf.yaml`. Use `secretsPath` to change the path, or a [secrets provider](providers.md#secrets-provider) to store it somewhere else.

New bundles get the key types of the Talos version TOPF is built with, whatever `talosVersion` says: since Talos 1.15, the CAs use ECDSA P-384. Existing bundles are not changed.

TOPF encrypts the file if SOPS is installed and a rule in `.sops.yaml` matches it. Otherwise it is stored in **plain text** and TOPF logs a warning. If the encryption fails, e.g. because of a wrong key, TOPF stops and doesn't write the file.

To take over an existing Talos cluster, create the bundle from the machine config of one of its control-plane nodes with [`talosctl gen secrets`](https://docs.siderolabs.com/talos/v1.14/reference/cli#talosctl-gen-secrets) instead, and encrypt it or store it with the secrets provider:

```bash
talosctl -n <control-plane-node> get machineconfig -o jsonpath='{.spec}' > controlplane.yaml
talosctl gen secrets --from-controlplane-config controlplane.yaml -o secrets.yaml
rm controlplane.yaml
```

### Encrypt the bundle

With SOPS, you can commit `secrets.yaml` to Git. For example with an [age](https://github.com/FiloSottile/age) key:

1. Create a key. It prints the public key:

    ```bash
    age-keygen -o ~/mycluster.agekey
    export SOPS_AGE_KEY_FILE=~/mycluster.agekey
    ```

1. Create a `.sops.yaml` next to `topf.yaml`:

    ```yaml
    creation_rules:
      - path_regex: secrets\.yaml$
        age: <your age public key>
    ```

From now on, topf encrypts `secrets.yaml` when it generates it. If the file already exists, encrypt it once:

```bash
sops encrypt --in-place secrets.yaml
```

Keep the key out of Git and make a backup: without it, you can't decrypt the secrets anymore.

### Store the bundle in an external store

With vals, `secrets.yaml` only contains a reference to the bundle. For example with Vault:

1. Generate the bundle with [`topf secrets`](commands/secrets.md) and store it in Vault:

    ```bash
    vault kv put -mount=secret mycluster bundle=@secrets.yaml
    ```

1. Replace the content of `secrets.yaml` with the reference:

    ```yaml
    ref+vault://secret/mycluster#/bundle
    ```

TOPF only reads the reference. To also let it store the generated bundle, use a [secrets provider](providers.md#secrets-provider).

## Secrets in Your Configuration

For example, a patch with the password of a registry, `all/10-registry-auth.yaml`:

```yaml
apiVersion: v1alpha1
kind: RegistryAuthConfig
name: registry.example.com
username: talos
password: my-password
```

### With SOPS

Add a rule to `.sops.yaml`, below the one for `secrets.yaml`. With `encrypted_regex`, only the listed fields are encrypted and the rest stays readable:

```yaml
creation_rules:
  - path_regex: secrets\.yaml$
    age: <your age public key>
  - encrypted_regex: ^(password|token)$
    age: <your age public key>
```

Then encrypt the file. TOPF decrypts it automatically:

```bash
sops encrypt --in-place all/10-registry-auth.yaml
```

This also works for `topf.yaml`, but not for [templates](templates.md) (`.tpl`). To use a secret in a template, add it to `data` in `topf.yaml` and encrypt it there.

### With vals

Replace the secret with a reference to where it is stored. The `vals` binary must be installed:

```yaml
password: ref+vault://secret/registry#/password
```

This works in `topf.yaml`, patches, templates and the output of a [nodes provider](providers.md#nodes-provider). See the [vals documentation](https://github.com/helmfile/vals#supported-backends) for all supported stores.

In a template, the reference can depend on the node, as templates are rendered first:

```yaml
password: ref+vault://secret/{{ .Node.Host }}#/password
```

## Redaction

When `--redact` is enabled (the default), topf replaces secrets and private keys with `<redacted>` in any command output. The following values are redacted:

- **Talos secrets bundle**: private keys, bootstrap tokens, encryption secrets, and trustd tokens from `secrets.yaml`
- **SOPS-encrypted values**: any value that was encrypted with SOPS in `topf.yaml` or in patch files is decrypted internally and its plaintext is redacted from output
- **vals-resolved values**: any value that was resolved from a [vals](https://github.com/helmfile/vals) reference (e.g. `ref+vault://`, `ref+file://`) has its plaintext redacted from output

Disable it only when you need to inspect the raw diff for debugging:

```bash
topf apply --dry-run --redact=false
```
