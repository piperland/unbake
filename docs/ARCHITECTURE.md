# Unbake Architecture

Unbake is organized as a small, pure-Go module with immutable lookup tables, zero global mutable state, and full concurrency safety without locks.

## Package Layout

- Root package `unbake` (`unbake.go`, `repair.go`, `segment.go`, `transforms.go`, `errors.go`): Public API, bounded multi-pass repair loop, mixed-text span segmentation, and opt-in transformations.
- `internal/encodings` (`gen.go`, `tables_gen.go`, `encodings.go`, `utf8variants.go`): Reproducible single-byte encoding tables generated from `golang.org/x/text/encoding/charmap`, O(1) forward/reverse byte lookups, and UTF-8 / CESU-8 / Modified UTF-8 decoding.
- `internal/detector` (`detector.go`): Zero-allocation, regex-free O(N) sliding-window heuristic scanner for mojibake signal detection.
- `cmd/unbake` (`main.go`): Thin CLI wrapper strictly calling the public `unbake` API.

## Execution Pipeline

1. **Bounds & Fast ASCII Check**: Validate `Options` and `MaxInputBytes`. Run an 8-byte-at-a-time ASCII scan (`detector.IsASCII`). Clean ASCII with default options returns immediately with zero heap allocations.
2. **UTF-8 Validation**: Verify `utf8.ValidString(text)`. Invalid UTF-8 returns `ErrInvalidUTF8` from `Repair` (or the original string unchanged from `Fix`).
3. **Clean-Text Fast Path**: Run `detector.Score(text)` in a single O(N) pass with zero allocations. If `Score == 0` and no optional transforms are requested, return `text` directly with zero allocations.
4. **Bounded Multi-Pass Repair Loop** (`1..MaxPasses`):
   - **Stage 1 — Whole-string candidate evaluation**: Iterate over `encodings.CandidateOrder`. For each encodable codec, encode into a reusable scratch buffer, optionally restore `0x20 -> 0xA0` in broken mojibake sequences (excluding MacRoman), optionally collapse lossy `U+FFFD` sequences when enabled, and decode via `DecodeUTF8Variants`. Accept a candidate only if it produces valid UTF-8 within `MaxOutputBytes` and satisfies `isAcceptableImprovement`.
   - **Stage 2 — Mixed-text span segmentation**: When whole-string decoding cannot apply (because clean non-legacy scripts or clean accented characters coexist with mojibake), scan for maximal contiguous runs of valid multi-byte UTF-8 sequences encodable in a candidate legacy codec. Replace a span only when local context exhibits mojibake signals and decoding strictly lowers local badness (or unwraps a multi-layer mojibake span). Surrounding clean text is preserved byte-for-byte.
   - **Stage 3 — C1 control fallback**: Replace remaining assigned Latin-1 C1 controls (`U+0080..U+009F`) with their Windows-1252 printable equivalents.
   - **Cycle & Convergence Guards**: Track visited states to prevent oscillation or cycles; stop immediately when `Score == 0`, no candidate improves, or `MaxPasses` is reached.
5. **Opt-in Post-Transforms**: If explicitly enabled in `Options`, apply BOM removal, ANSI escape removal, HTML entity decoding, line-ending normalization, control-character removal, and Unicode normalization in deterministic order.

## Streaming Design Decision

Incremental streaming is intentionally omitted in `v0.1.0`. Automatic mojibake detection depends on surrounding context (for example, distinguishing intentional Latin-1 characters from mixed-script corruption or multi-layer sequences). A premature streaming boundary decision can corrupt valid text, whereas buffering the entire stream would be fake streaming. Callers processing large files should split on natural record or line boundaries and call `Repair` per record.
