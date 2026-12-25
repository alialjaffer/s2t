---
name: s2t-set
description: Upsert plaintext keys into a live Kubernetes Secret or ConfigMap with s2t set, including appsettings.json files. Use when asked to update, add, rotate, or change a secret or configmap value.
---

# s2t set

Run `s2t set <name> [key=value ...] -n <ns>`. Without `--apply`, it prints the patch and writes nothing.

1. Build the patch without `--apply`. Check keys and namespace.
2. Run again with `--apply --dry-run`.
3. Run with `--apply` only after the user confirms the target namespace.

Rules:
- A bare name means a Secret. For a ConfigMap, use `cm/<name>`.
- Commas separate pairs. For a value with a comma, use JSON or YAML input.
- Never echo secret values back to the user.
- Use `s2t-edit` to delete keys or change several values in one patch.
