# Secrets

A cluster has two kinds of secrets: the [secrets bundle](#secrets-bundle) with the keys of the cluster, and your own secrets in `topf.yaml` and patches, e.g. a registry password. There are three ways to keep them out of Git in plain text:

| Option | What is in Git | Use it for |
| ------ | -------------- | ---------- |
| [SOPS](https://github.com/getsops/sops) | The encrypted secret | Secrets bundle, `topf.yaml`, patches |
| [vals](https://github.com/helmfile/vals) | A reference to an external store, e.g. Vault | `topf.yaml`, patches, templates |
| [Secrets provider](providers.md#secrets-provider) | Nothing, your own binary reads and stores it | Secrets bundle |

You can combine them, e.g. a secrets provider for the bundle and vals for your patches.

## SOPS and vals

TOPF reads all non-template files (including `topf.yaml` itself) through a two-stage pipeline:

1. **SOPS decryption** — if a file is SOPS-encrypted, it is decrypted automatically. If SOPS is not installed, unencrypted files are read as-is.
1. **vals evaluation** — after decryption, any [vals](https://github.com/helmfile/vals) references (e.g. `ref+vault://`, `ref+file://`) are resolved. If no vals references are present, this step is skipped. The `vals` binary must be on `PATH` when vals references are used.

Nodes provider output is passed through vals as well; SOPS does not apply.

Templates (`.tpl`) are not SOPS-decrypted; SOPS-encrypted templates are rejected. They are rendered first, then the output is passed through vals, so references can be built dynamically (e.g. `ref+sops://secrets.yaml#/{{ .Node.Host }}/token`). To use secrets in templates, use data in a SOPS-encrypted `topf.yaml` or vals references.

## Secrets Bundle

The Talos secrets bundle contains the private keys, tokens and certificates of the cluster. It is generated the first time it is needed, or explicitly with [`topf secrets`](commands/secrets.md).

By default it is stored in `secrets.yaml` next to `topf.yaml`, or in the path set via `secretsPath`. It is SOPS-encrypted on write and decrypted on read. If SOPS is not installed, or no `.sops.yaml` creation rule matches the file, it is stored as **plaintext** and a warning is logged. Any other SOPS error (for example an unavailable key) aborts the write, so the secrets are never silently stored unencrypted. vals references in the file are resolved as well.

To store the bundle somewhere else, use a [secrets provider](providers.md#secrets-provider).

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

## Redaction

When `--redact` is enabled (the default), topf replaces secrets and private keys with `*** redacted ***` in any command output. The following values are redacted:

- **Talos secrets bundle**: private keys, bootstrap tokens, encryption secrets, and trustd tokens from `secrets.yaml`
- **SOPS-encrypted values**: any value that was encrypted with SOPS in `topf.yaml` or in patch files is decrypted internally and its plaintext is redacted from output
- **vals-resolved values**: any value that was resolved from a [vals](https://github.com/helmfile/vals) reference (e.g. `ref+vault://`, `ref+file://`) has its plaintext redacted from output

Disable it only when you need to inspect the raw diff for debugging:

```bash
topf apply --dry-run --redact=false
```
