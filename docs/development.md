# Development

```bash
make build   # go vet + go test + build to bin/
make test    # go test ./...
make vet     # go vet ./...
make clean   # remove bin/
```

The code is split by layer:

| Path | Contents |
| --- | --- |
| `main.go` | Version variable and entry point. It calls `cli.Execute`. |
| `internal/cli` | Cobra commands, flags, and shell completion wiring. |
| `internal/manifest` | Secret and ConfigMap parsing (`yaml`, `json`, `kv`, `sops`, `sealed-secret`) and output formatting. |
| `internal/kube` | `kubectl` calls: fetch, patch, namespace lookup. |
| `internal/upgrade` | Release check, download, checksum, and binary replacement. |
| `internal/paths` | Home-relative path expansion, shared by the layers above. |

See [CONTRIBUTING.md](../CONTRIBUTING.md) for details on contributing. Release
notes are in [CHANGELOG.md](../CHANGELOG.md).

## Releases

Releases are cut automatically: pushing a `v*` tag (e.g. `v0.1.0`) triggers [.github/workflows/release.yml](../.github/workflows/release.yml), which builds and attaches the binaries to a GitHub Release, then rewrites `Formula/s2t.rb`'s `url` and `sha256` for that tag and pushes it to the tap. The tap push needs a `HOMEBREW_TAP_TOKEN` secret in this repo holding a token with `contents: write` on `alialjaffer/homebrew-tap`.
