# Unbake

Automatically detect and repair corrupted Unicode text (mojibake) in Go.

Unbake is a pure-Go library that identifies and reverses character-encoding corruption in Unicode strings—such as UTF-8 bytes misdecoded as Windows-1252, Latin-1, Windows-1251, MacRoman, or CP437—while preserving clean multilingual text and never fabricating missing characters.

## What Mojibake Is

Mojibake occurs when text encoded in UTF-8 is decoded using a different legacy single-byte encoding and then re-saved as Unicode. Standard encoding converters require knowing the wrong encoding up front; Unbake detects whether valid Unicode text exhibits mojibake patterns and reverses only justified, valid UTF-8 transformations.

## Installation

```bash
go get github.com/piperland/unbake@v0.1.0
```

Requires Go 1.26 or later (`CGO_ENABLED=0` compatible).

## Minimal Usage

```go
package main

import (
	"fmt"

	"github.com/piperland/unbake"
)

func main() {
	fmt.Println(unbake.Fix("cafÃ©"))
	// café
}
```

## Before-and-After Examples

| Corrupted input | Repaired output | Category |
|---|---|---|
| `cafÃ©` | `café` | Single-layer Latin-1 / Windows-1252 |
| `FranÃ§ais` | `Français` | Single-layer Latin-1 / Windows-1252 |
| `MÃ¼nchen` | `München` | Single-layer Latin-1 / Windows-1252 |
| `Itâ€™s working` | `It’s working` | Windows-1252 typographic apostrophe |
| `Price: â‚¬100` | `Price: €100` | Windows-1252 currency symbol |
| `âœ” Done` | `✔ Done` | Windows-1252 symbol |
| `cafÃƒÂ©` | `café` | Multi-layer (double-encoded) |
| `東京 — Welcome to the cafÃ©` | `東京 — Welcome to the café` | Mixed clean and corrupted text |
| `РџСЂРёРІРµС‚` | `Привет` | Windows-1251 Cyrillic |
| `‚Äúhello‚Äù` | `“hello”` | MacRoman typographic quotes |

## Supported Encoding Corruption Patterns

Unbake reverses UTF-8 (including CESU-8 surrogate pairs and Java Modified UTF-8 NUL) misdecoded through:

- ISO-8859-1 (`latin-1`)
- Windows-1252 (`windows-1252` and WHATWG/HTML5 `sloppy-windows-1252`)
- Windows-1251 (`sloppy-windows-1251`, Cyrillic)
- Windows-1250 (`sloppy-windows-1250`, Central European)
- Windows-1253 (`sloppy-windows-1253`, Greek)
- Windows-1254 (`sloppy-windows-1254`, Turkish)
- Windows-1257 (`sloppy-windows-1257`, Baltic)
- ISO-8859-2 (`iso-8859-2`, Latin-2)
- MacRoman (`macroman`)
- CP437 (`cp437`)
- Latin-1 C1 control characters (`U+0080..U+009F`) mapped to Windows-1252 printable equivalents

See [docs/SPEC.md](docs/SPEC.md) for the complete encoding matrix and byte-mapping provenance.

## Conservative Default Behavior

Mojibake is valid Unicode text, so automatic repair can never be universally certain. Unbake prioritizes preserving legitimate data:

- Clean ASCII takes an allocation-free fast path; clean multilingual text is preserved when it does not trigger the repair heuristics. Heuristics cannot distinguish every legitimate string from mojibake.
- No silent Unicode normalization (NFC/NFKC), quote uncurling, HTML entity decoding, or BOM stripping runs by default.
- Ambiguous inputs and unrecoverable damage (`U+FFFD`, `?`, truncated sequences) are preserved rather than speculated on; missing characters are never fabricated.
- `Fix` returns the original input unchanged if the input is invalid UTF-8 or exceeds default resource limits. Use `Repair` for typed errors and metadata.

## Configuration and Detailed API

```go
opts := unbake.DefaultOptions()
opts.CollectDiagnostics = true

res, err := unbake.Repair("cafÃƒÂ©", opts)
if err != nil {
	// Typed errors: ErrInvalidUTF8, ErrInputTooLarge, ErrOutputTooLarge,
	// ErrWorkLimitExceeded, ErrInvalidOptions
}
fmt.Println(res.Text, res.Changed, res.Passes, res.Converged)
```

Optional non-mojibake transformations (`RemoveBOM`, `NormalizeLineEndings`, `RemoveControlChars`, `RemoveTerminalEscapes`, `DecodeHTMLEntities`, `Normalization`) are disabled by default and must be explicitly enabled in `Options`.

Use `unbake.Detect(text)` or `unbake.DetectWithOptions(text, opts)` for non-mutating inspection. See [docs/API.md](docs/API.md) for full API documentation.

## CLI

A thin CLI wrapper using only the public library API is available under `cmd/unbake`:

```bash
echo 'cafÃ©' | go run ./cmd/unbake
# café
```

Supported flags: `-file`, `-detect`, `-explain`, `-policy conservative|permissive`, `-max-bytes`, `-version`. Repaired text is written to stdout; diagnostics are written to stderr. Input files are never modified in place.

## Security Considerations

Unbake repairs character-encoding corruption only. It is **not** an HTML sanitizer, XSS filter, SQL injection defense, malware detector, or Unicode homoglyph/confusable defense. Encoding repair can produce characters absent from the corrupted input (including markup characters); apply appropriate downstream escaping and validation. See [SECURITY.md](SECURITY.md).

## Benchmarks

Measured on Linux `amd64` (`Intel Xeon Platinum 8481C`, Go `1.27.4`); these are medians of three runs on the specified inputs, not guarantees for other workloads or machines. The comparison uses Python `ftfy.fix_encoding`, excluding process startup:

| Workload (1 KiB) | Unbake (`Repair`) | Throughput | Allocations | `ftfy 6.3.1` (`fix_encoding`) |
|---|---:|---:|---:|---:|
| Clean ASCII | `282.5 ns/op` | `3,625 MB/s` | `0 B/op, 0 allocs` | `5,488 ns/op` (`193.9 MB/s`) |
| Clean multilingual | `19.2 µs/op` | `53.4 MB/s` | `0 B/op, 0 allocs` | `144.1 µs/op` (`7.6 MB/s`) |
| Single-layer mojibake | `109.6 µs/op` | `9.3 MB/s` | `3,008 B/op, 11 allocs` | `211.9 µs/op` (`4.9 MB/s`) |
| Multi-layer mojibake | `227.6 µs/op` | `4.5 MB/s` | `6,144 B/op, 23 allocs` | `273.5 µs/op` (`3.9 MB/s`) |
| Mixed clean + mojibake | `206.8 µs/op` | `5.0 MB/s` | `7,064 B/op, 328 allocs` | `510.1 µs/op` (`2.0 MB/s`) |

See [docs/BENCHMARKS.md](docs/BENCHMARKS.md) for methodology, other results, and reproduction commands. See [docs/QUALIFICATION.md](docs/QUALIFICATION.md) for corpus results and their limits.

## Platform Support and Requirements

- Minimum Go version: `1.26`
- Pure Go (`CGO_ENABLED=0`), no external executables, no network access, no OS locale dependencies.
- Runtime dependency: `golang.org/x/text` (BSD-3-Clause, official Go sub-repository) for opt-in Unicode normalization and authoritative encoding-table generation/verification.
- Cross-compilation verified for Linux (`amd64`, `arm64`), Windows (`amd64`, `arm64`), macOS (`amd64`, `arm64`), and WebAssembly (`js/wasm`); CI verifies native execution on Linux, macOS, and Windows.

## Documentation

- [docs/API.md](docs/API.md) — Public API reference and option semantics
- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) — Pipeline design and invariants
- [docs/SPEC.md](docs/SPEC.md) — Supported encoding matrix, policies, and resource limits
- [docs/COMPATIBILITY.md](docs/COMPATIBILITY.md) — Reference comparison against `python-ftfy 6.3.1`
- [docs/BENCHMARKS.md](docs/BENCHMARKS.md) — Reproducible benchmark methodology and results
- [docs/QUALIFICATION.md](docs/QUALIFICATION.md) — Corpus evaluation, fuzz campaign, and audit summary

## License

MIT License. See [LICENSE](LICENSE).
