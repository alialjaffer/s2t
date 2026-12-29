<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/logo/dark.png">
    <img src="docs/logo/light.png" alt="s2t" width="660">
  </picture>
</h1>

[![CI](https://github.com/aliAljaffer/s2t/actions/workflows/ci.yml/badge.svg?branch=main&event=push)](https://github.com/aliAljaffer/s2t/actions/workflows/ci.yml)

[![ko-fi](https://ko-fi.com/img/githubbutton_sm.svg)](https://ko-fi.com/B7I726HWQJ)

A small CLI that decodes Kubernetes Secrets into readable key/value pairs.
Reads a raw manifest (YAML or JSON), a custom `key: value` blob, or fetches a
live secret via `kubectl`, base64-decodes every value, and prints the result
in a few different shapes. It can also diff secrets (`s2t diff`) and update
live ones (`s2t set`, `s2t edit`).

`kubectl` is only required for live-fetching a resource by name. Decoding a
file (`-f`) or piped stdin doesn't need it installed at all. `sops` is only
required for `--format sops`.

**Documentation:** [docs.alialjaffer.com/projects/s2t](https://docs.alialjaffer.com/projects/s2t/), including the full [command reference](https://docs.alialjaffer.com/projects/s2t/reference/).


![Read Kubernetes secrets in plain text](docs/screenshots/overview.webp)

*The picture uses made-up data.*

## Install

```bash
brew install alialjaffer/tap/s2t
# or
go install github.com/alialjaffer/s2t@latest
```

Prebuilt binaries and source builds: [docs/install.md](docs/install.md).

## Usage

```bash
s2t db-creds -n prod                       # decode a live secret
s2t db-creds -n prod --context sce         # pick a kubeconfig context
s2t -f secret.yaml -o env                  # print as KEY=value pairs
cat secret.json | s2t                      # decode piped stdin
s2t cm/app-config -n prod                  # fetch a ConfigMap
s2t -f secret.yaml --mask                  # hide values for sharing
s2t diff a.yaml b.yaml                     # compare two secrets key by key
s2t diff db-creds db-creds -n stg -B prod  # compare a live secret across namespaces
s2t set db-creds -n prod password=s3cret   # upsert keys into a live secret
s2t edit db-creds -n prod                  # edit values in $EDITOR
```

Run `s2t -h` for all flags.

## Docs

| Page | Contents |
| --- | --- |
| [Command reference](reference/index.md) | Every command, flag, and example. |
| [Encrypted formats](docs/encrypted-formats.md) | Sealed Secrets and SOPS input. |
| [Install](docs/install.md) | All install methods and upgrades. |
| [Development](docs/development.md) | Build, code layout, releases. |
| [Contributing](CONTRIBUTING.md) | How to contribute. |
| [Changelog](CHANGELOG.md) | Release notes. |

Hosted docs: [docs.alialjaffer.com/projects/s2t](https://docs.alialjaffer.com/projects/s2t/).

## License

[MIT](LICENSE)
