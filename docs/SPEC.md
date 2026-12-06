# Unbake Specification

## Supported Encoding Matrix

All single-byte tables in `internal/encodings/tables_gen.go` are generated deterministically by `internal/encodings/gen.go` from `golang.org/x/text/encoding/charmap` (`v0.44.0`, BSD-3-Clause, derived from Unicode Consortium and WHATWG Encoding Standard tables) and unit-tested across all 256 byte values.

| Codec Name | Standard / Family | Unassigned Slot Handling | Typical Use Case |
|---|---|---|---|
| `latin-1` | ISO/IEC 8859-1 | Complete (0x00–0xFF) | UTF-8 misdecoded as Latin-1 |
| `windows-1252` | Strict Windows-1252 | 0x81, 0x8D, 0x8F, 0x90, 0x9D unassigned | Strict C1-to-Windows-1252 mapping |
| `sloppy-windows-1252` | WHATWG / HTML5 Windows-1252 | Unassigned slots pass through as U+00xx | Web/browser mojibake (quotes, euro, emoji, accents) |
| `sloppy-windows-1251` | Windows-1251 (Cyrillic) | 0x98 passes through as U+0098 | Cyrillic UTF-8 misdecoded as CP1251 |
| `sloppy-windows-1250` | Windows-1250 (Central European) | Unassigned slots pass through as U+00xx | Central European mojibake |
| `sloppy-windows-1253` | Windows-1253 (Greek) | Unassigned slots pass through as U+00xx | Greek mojibake |
| `sloppy-windows-1254` | Windows-1254 (Turkish) | Unassigned slots pass through as U+00xx | Turkish mojibake |
| `sloppy-windows-1257` | Windows-1257 (Baltic) | Unassigned slots pass through as U+00xx | Baltic mojibake |
| `iso-8859-2` | ISO/IEC 8859-2 (Latin-2) | Complete including C1 (0x80–0x9F) | Central/Eastern European ISO-8859-2 mojibake |
| `macroman` | Apple Mac OS Roman | Complete (0x00–0xFF) | Legacy macOS / Office mojibake |
| `cp437` | IBM PC OEM CP437 | Complete (0x00–0xFF) | Legacy DOS / terminal mojibake |

Target UTF-8 decoding layers:

- `utf-8`: Standard RFC 3629 UTF-8.
- `utf-8-variants`: Standard UTF-8 plus CESU-8 paired UTF-16 surrogates (`0xED 0xA0..0xAF xx 0xED 0xB0..0xBF xx`) and Java Modified UTF-8 NUL (`0xC0 0x80`). Unpaired surrogates and invalid byte sequences are always rejected.

## Repair Policies

### `PolicyConservative` (Default)

- Maximum 4 repair passes.
- Requires heuristic mojibake signals before attempting reversal.
- Evaluates all candidate encodings and ranks by `(badnessScore, structuralPenalty)` (where `structuralPenalty` penalizes accidental combining marks such as MacRoman `0xCC -> U+0300..U+033F`, private-use code points, unexpected controls, and `U+FFFD`). If two encodings still tie with distinct outputs, `PolicyConservative` abstains and reports `Ambiguous: true`.
- Disables speculative ASCII-space-to-NBSP (`0x20 -> 0xA0`) reconstruction by default (`RestoreNBSP: false`) so intentional characters followed by ordinary spaces (e.g. `Ã is a Portuguese letter`) are never mutated.
- Preserves lossy sequences containing `U+FFFD` without collapsing.
- Never performs silent normalization, quote uncurling, entity decoding, or BOM removal.

### `PolicyPermissive`

- Maximum 8 repair passes.
- Enables `AllowLossyCollapse` and `RestoreNBSP` by default.
- Resolves equal-quality distinct candidate ties using canonical `CandidateOrder` priority while still setting `Result.Ambiguous = true`.
- Still never fabricates missing characters or emits invalid UTF-8.

## Resource Limits and Invariants

- Every public entry point enforces `MaxInputBytes`, `MaxOutputBytes`, `MaxPasses`, `MaxWorkUnits`, and `MaxDiagnostics`.
- No panics on arbitrary or invalid UTF-8 input.
- Every successful `Repair` result is guaranteed to be valid UTF-8.
- Deterministic output across repeated and concurrent invocations.
- Idempotent on converged conservative repairs: `Fix(Fix(x)) == Fix(x)`.

## Intentional Limitations

- Unbake is not a general raw-byte charset detector (such as `chardet`); it operates on already-decoded UTF-8 strings.
- Single-byte-to-single-byte mixups (for example, Windows-1251 bytes decoded as Latin-1 without UTF-8 structure) are intentionally out of scope unless they involve Latin-1 C1 controls mapped to Windows-1252.
- Information irreversibly destroyed before reaching Unbake (such as `?` substitutions or truncated byte sequences) cannot be reconstructed.
