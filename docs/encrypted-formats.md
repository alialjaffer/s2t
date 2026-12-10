# Encrypted input formats

These formats are never auto-detected by `-t any`. Request them with `-t`.

## Sealed Secrets

`s2t -f sealed.yaml -t sealed-secret` decrypts a [Sealed Secrets](https://github.com/bitnami-labs/sealed-secrets) manifest client-side (`spec.encryptedData`), given the sealed-secrets controller's private key. Set the `S2T_SEALED_SECRETS_KEY_FILE` env var to a path to that key's PEM file:

```bash
export S2T_SEALED_SECRETS_KEY_FILE=~/.config/s2t/sealed-secrets-key.pem
s2t -f sealed.yaml -t sealed-secret
```

The key is read from a file path, not the env var's value directly, so the key material never touches argv or the environment itself.

> [!NOTE]
> This isn't auto-detected by `-t any`. It must be requested explicitly, since it depends on external key material that no other format needs.

## SOPS

`s2t -f secret.enc.yaml -t sops` decrypts a manifest encrypted with [SOPS](https://github.com/getsops/sops) and shows the plaintext values. `s2t` runs the `sops` CLI, so every key setup works unchanged: age, PGP, cloud KMS, and HashiCorp Vault. Keep using `SOPS_AGE_KEY_FILE`, `SOPS_PGP_FP`, or your cloud credentials exactly as you do with `sops` itself:

```bash
s2t -f secret.enc.yaml -t sops
s2t diff -t sops secret.enc.yaml secret.old.enc.yaml
sops decrypt secret.enc.yaml | s2t
```

`-t sops` applies to both `diff` arguments, so compare two encrypted files. To compare an encrypted file with a plaintext one, decrypt it first with `sops decrypt` and diff the two plaintext files.

The `sops` binary must be on `PATH`. If it is missing, `s2t` stops with a clear error instead of a decode failure.

Secret manifests can use `data` (base64) or `stringData` (plaintext). YAML and JSON input support both, and `stringData` wins over `data` for the same key, matching the API server.

> [!NOTE]
> This isn't auto-detected by `-t any`. It must be requested explicitly, since it depends on an external binary.

Encryption at rest on the cluster (EncryptionConfiguration, KMS v2) needs nothing from `s2t`: the API server decrypts before `kubectl` returns the Secret, so live fetches already show plaintext.
