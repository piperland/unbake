# Reference Compatibility (`python-ftfy 6.3.1`)

Unbake is an independent, idiomatic Go implementation inspired by the problem domain of Python's `ftfy` (MIT License, Robyn Speer). It is not a line-by-line port of `ftfy`.

## Scope Distinction: `ftfy.fix_encoding()` vs `ftfy.fix_text()`

- Unbake's default `Fix()` and `Repair(..., DefaultOptions())` correspond to **`ftfy.fix_encoding()`** (encoding repair only), **not** `ftfy.fix_text()`.
- `ftfy.fix_text()` enables NFC normalization, quote uncurling, ligature expansion, width folding, HTML entity decoding, BOM removal, and line-ending normalization by default. In Unbake, all non-mojibake transformations are disabled by default and must be explicitly requested via `Options`.

## Side-by-Side Comparison (`python-ftfy 6.3.1`)

Evaluated across 30 representative cases comparing `unbake.Fix()` against `ftfy.fix_encoding()`:

| Outcome Classification | Count | Examples |
|---|---:|---|
| Equivalent behavior | 28 / 30 | `cafÃ©` → `café`, `cafÃƒÂ©` → `café`, `東京 — Welcome to the cafÃ©` → `東京 — Welcome to the café`, `IL Y MARQUÉ…` unchanged, `5×£35` unchanged, `voilÃ  le travail` → `voilà le travail`, `‚Äúhello‚Äù` → `“hello”`, `РџСЂРёРІРµС‚` → `Привет` |
| Unbake recovers ground truth where `ftfy 6.3.1` abstains | 1 / 30 | `РњРѕСЃРєРІР°` → Unbake: `Москва`, `ftfy 6.3.1`: `РњРѕСЃРєРІР°` |
| Intentional conservative difference | 1 / 30 | `â€œhelloâ€\uFFFD` → Unbake conservative preserves lossy suffix (`“helloâ€\uFFFD`) and sets `PartialRecovery: true`; Unbake permissive matches `ftfy 6.3.1` (`“hello\uFFFD`) |
| Genuine Unbake defect | 0 / 30 | — |

Unbake does not claim full parity with all `ftfy` heuristics or `ftfy.fix_text()` defaults; differences are intentional where conservative data preservation takes precedence.
