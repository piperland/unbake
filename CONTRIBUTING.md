# Contributing to Unbake

Contributions that improve encoding repair accuracy, reduce false positives, strengthen adversarial test coverage, or improve performance without sacrificing correctness are welcome.

## Development Requirements

- Go 1.26 or later (pure Go, `CGO_ENABLED=0` compatible).
- Consistent LF line endings (`.gitattributes`).
- Format code with `go fmt ./...` and verify with `go vet ./...`.

## Quality Gates

Before opening a pull request, run:

```bash
go fmt ./...
go vet ./...
go test -race -shuffle=on ./...
```

## Guidelines

- **Correctness first**: Never introduce a heuristic change that damages clean multilingual text. Every bug fix should include a permanent regression test.
- **No silent normalization**: Default repair behavior must remain strictly encoding repair. Do not add silent NFC/NFKC normalization, quote uncurling, or entity decoding to default paths.
- **Small, atomic commits**: Use clear, imperative commit messages describing the actual change.
- **Licensing**: Do not copy copyrighted code or tables without verifying compatible licensing and preserving required attribution.
