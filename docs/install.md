# Install s2t

Choose one of four options.

## Homebrew

For macOS and Linux:

```bash
brew install alialjaffer/tap/s2t
```

The formula is [`Formula/s2t.rb`](../Formula/s2t.rb) in this repo, and the
[`alialjaffer/homebrew-tap`](https://github.com/alialjaffer/homebrew-tap) tap
tracks it. It builds from source, so it needs a Go toolchain of at least the
version in `go.mod` (a dependency, `sealed-secrets`, sets that floor).

## go install

Needs Go 1.26+:

```bash
go install github.com/alialjaffer/s2t@latest
```

## Prebuilt binary

Download a binary from [Releases](https://github.com/alialjaffer/s2t/releases), for Windows, macOS, and Linux (amd64 and arm64). Verify with `checksums.txt` if you like:

```bash
# macOS (Apple Silicon) example
curl -fLO https://github.com/alialjaffer/s2t/releases/latest/download/s2t-darwin-arm64
chmod +x s2t-darwin-arm64 && mv s2t-darwin-arm64 ~/.local/bin/s2t
```

## From source

```bash
git clone https://github.com/alialjaffer/s2t.git
cd s2t
make install
```

`make install` runs `go vet` and the tests, builds the binary, and copies it to `~/.local/bin/s2t`. Make sure that directory is on your `PATH`.

## Upgrade

| Install method | Upgrade with |
|---|---|
| Homebrew | `s2t upgrade` (uses `brew upgrade`) |
| Other installs | `s2t upgrade` (downloads the latest release binary) |
| Source clone | `make upgrade` (git pull, then rebuild and install) |
