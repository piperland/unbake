# Unbake Public API Reference

Package import path:

```go
import "github.com/piperland/unbake"
```

## Entry Points

### `Fix(text string) string`

Repairs mojibake in `text` using conservative defaults (`DefaultOptions()`).

- Clean ASCII and text with no detected mojibake signals use an allocation-free fast path. Legitimate text can resemble mojibake and trigger the heuristics.
- If `text` is invalid UTF-8, exceeds `DefaultMaxInputBytes` (10 MiB), or cannot be safely repaired, returns `text` unchanged as a safe fallback.
- For typed errors, custom limits, or metadata, call `Repair`.

### `Repair(text string, opts Options) (Result, error)`

Repairs mojibake in `text` according to `opts`. The zero value `Options{}` is valid and uses conservative defaults.

Returns typed sentinel errors:

- `ErrInvalidUTF8`: `text` is not valid UTF-8.
- `ErrInputTooLarge`: `len(text) > MaxInputBytes`.
- `ErrOutputTooLarge`: a candidate output exceeds `MaxOutputBytes`.
- `ErrWorkLimitExceeded`: internal scanning/decoding work exceeded `MaxWorkUnits`.
- `ErrInvalidOptions`: invalid `Policy` or `Normalization` enum value.

### `Detect(text string) Detection`

Non-mutating inspection using conservative defaults.

### `DetectWithOptions(text string, opts Options) (Detection, error)`

Non-mutating inspection using custom options and limits.

## Configuration (`Options`)

| Field | Type | Default | Description |
|---|---|---|---|
| `Policy` | `Policy` | `PolicyConservative` | `PolicyConservative` or `PolicyPermissive`. |
| `MaxPasses` | `int` | `4` (conservative), `8` (permissive) | Maximum multi-layer repair passes (clamped to `16`). |
| `MaxInputBytes` | `int` | `10 MiB` | Maximum accepted input length in bytes. |
| `MaxOutputBytes` | `int` | `max(2*len(in), 10 MiB)` | Maximum accepted output length in bytes. |
| `MaxWorkUnits` | `int` | `max(48*len(in), 65536)` | Linear work budget for untrusted inputs. |
| `MaxDiagnostics` | `int` | `64` | Maximum `Diagnostic` entries recorded. |
| `CollectDiagnostics` | `bool` | `false` | Record repair decisions in `Result.Diagnostics`. |
| `IncludeSnippets` | `bool` | `false` | Allow short text excerpts in diagnostics (off by default for privacy). |
| `AllowLossyCollapse` | `*bool` | `false` (conservative), `true` (permissive) | Collapse lossy mojibake bytes containing `U+FFFD` to a single `U+FFFD`. Never fabricates missing characters. |
| `RestoreNBSP` | `*bool` | `false` (conservative), `true` (permissive) | Permit restoring ASCII space (`0x20`) to NBSP (`0xA0`) inside broken mojibake sequences. Disabled by default in conservative mode because it is not strictly reversible from the input alone. |
| `RemoveBOM` | `bool` | `false` | Strip leading `U+FEFF` after repair. |
| `NormalizeLineEndings` | `bool` | `false` | Convert `\r\n`, `\r`, `U+2028`, `U+2029` to `\n`. |
| `RemoveControlChars` | `bool` | `false` | Strip non-whitespace ASCII/format control characters. |
| `RemoveTerminalEscapes` | `bool` | `false` | Strip ANSI CSI escape sequences. |
| `DecodeHTMLEntities` | `bool` | `false` | Decode semicolon-terminated HTML entities. |
| `Normalization` | `Normalization` | `NormNone` | Optional Unicode normalization (`NormNFC`, `NormNFD`, `NormNFKC`, `NormNFKD`). |

## Optional Standalone Helpers

The opt-in post-repair transformations are also exported as pure functions:

- `RemoveBOM(text string) string`
- `NormalizeLineEndings(text string) string`
- `RemoveControlChars(text string) string`
- `RemoveTerminalEscapes(text string) string`
- `DecodeHTMLEntities(text string) string`
- `NormalizeUnicode(text string, form Normalization) string`

## Result and Detection Types

- `Result`: `Text`, `Changed`, `Passes`, `Transformations`, `Steps []Step`, `PartialRecovery`, `Ambiguous`, `Converged`, `Diagnostics []Diagnostic`.
- `Step`: `Pass`, `Kind` (`"whole"`, `"segment"`, `"c1"`, `"transform"`), `FromEncoding`, `ToEncoding`, `Detail`.
- `Detection`: `Corrupted`, `Ambiguous`, `Unrecoverable`, `ValidUTF8`, `Candidates []string`, `Signals`, `Reason`.
