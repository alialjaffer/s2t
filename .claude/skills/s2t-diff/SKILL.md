---
name: s2t-diff
description: Compare two secrets or configmaps key by key with s2t diff, for files or live cluster resources. Use when asked what differs between environments, namespaces, or manifests.
---

# s2t diff

Run `s2t diff <A> <B>`. Each side is a file or a live name. Run `s2t diff --help` for flags.

A bare name means a Secret. For a ConfigMap, use `cm/<name>`.

Output: `+` added, `-` removed, `~` changed. Values are hidden.

Add `--show-values` only if the user asks for values. Then do not paste them into commits, tickets, or chat.
