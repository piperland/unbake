# Qualification Summary

Qualification is reported separately for (1) the **Independent-Source Public-Domain UDHR Corpus** (genuinely distinct real-world texts across 28 languages, zero wrapper multiplication; see [testdata/PROVENANCE.md](../testdata/PROVENANCE.md)) and (2) the **Generated Regression Corpus**.

**Evaluation disclosure**: Edge cases from the UDHR corpus informed detector tuning during development (Greek multi-layer lookahead, Polish mixed-text punctuation, Romanian `Ä‚` low-9 quote, and Turkish `eÅŸ` detection). Accordingly, the UDHR corpus is an **independent-source multilingual evaluation and regression benchmark**, not a strictly unseen held-out set.

The rates and zero-error counts below apply only to the stated corpora and test conditions. They are not guarantees of accuracy, clean-text preservation, or absence of defects on other inputs.

Both the 140-paragraph in-repo offline CI fixture and the full 1,810-paragraph upstream corpus were evaluated against the same implementation and the exact same unsubsampled, strict 7-category harness (`classifyCorruptedOutcome`), which requires verified token/span preservation for any partial recovery and fails on any clean error, clean false positive, or wrong mutation.

## 1. Independent-Source Public-Domain UDHR Evaluation (`TestIndependentUDHREvaluation`)

Source: Official United Nations Universal Declaration of Human Rights translations across 28 languages (`eric-muller/udhr@e6a1b6f`, Public Domain).

### In-Repo Offline CI Fixture (`testdata/independent_udhr.tsv`, 140 Texts, SHA-256 `25c8f7ac5b0a4ad98850e2276b5efac2d89e248b424dd416ba358ee044157e86`)

| Category | Total | Exact / Preserved | Unchanged | Partial | Wrong / FP | Errors | Exact Rate | Exact Precision |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Clean (28 languages) | `140` | `140` | — | — | `0` | `0` | **100.0000%** | — |
| Single-layer (8 codecs) | `1,040` | `1,008` | `32` | `0` | `0` | `0` | **96.92%** | **100.00%** |
| Multi-layer (2x & 3x) | `520` | `520` | `0` | `0` | `0` | `0` | **100.00%** | **100.00%** |
| Mixed clean + corrupted | `130` | `120` | `0` | `10` | `0` | `0` | **92.31%** | **92.31%** |

### Full Unsubsampled 1,810-Paragraph UDHR Audit (SHA-256 `beea0d45beae46571a83c8a400d69681ffb7739d818f1c7e84ff2f1e6312097d`)

| Category | Total | Exact / Preserved | Unchanged | Partial | Wrong / FP | Errors | Exact Rate | Exact Precision |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Clean (28 languages) | `1,810` | `1,810` | — | — | `0` | `0` | **100.0000%** | — |
| Single-layer (8 codecs) | `13,152` | `12,681` | `471` | `0` | `0` | `0` | **96.42%** | **100.00%** |
| Multi-layer (2x & 3x) | `6,576` | `6,576` | `0` | `0` | `0` | `0` | **100.00%** | **100.00%** |
| Mixed clean + corrupted | `1,644` | `1,536` | `0` | `108` | `0` | `0` | **93.43%** | **93.43%** |

Full unsubsampled single-layer breakdown by codec (`wrong=0`, `errors=0` across all 8):
`latin-1` `100.00%` (`1,644/1,644`), `sloppy-windows-1252` `100.00%` (`1,644/1,644`), `sloppy-windows-1254` `100.00%` (`1,644/1,644`), `cp437` `100.00%` (`1,644/1,644`), `sloppy-windows-1253` `97.02%` (`1,595/1,644`), `sloppy-windows-1251` `95.13%` (`1,564/1,644`), `sloppy-windows-1250` `89.96%` (`1,479/1,644`), `macroman` `89.23%` (`1,467/1,644`).

## 2. Generated Regression Corpus (`TestHeldOutQualificationCorpus`)

| Category | Total | Exact / Preserved | Unchanged | Partial | Wrong / FP | Errors | Rate |
|---|---:|---:|---:|---:|---:|---:|---:|
| Clean multilingual | `10,800` | `10,800` | — | — | `0` | `0` | **100.0000%** |
| High-risk clean fixtures | `18` | `18` | — | — | `0` | `0` | **100.0000%** |
| Single-layer (8 codecs) | `6,000` | `5,820` | `180` | `0` | `0` | `0` | **97.00%** |
| Multi-layer (2x & 3x) | `2,500` | `2,500` | `0` | `0` | `0` | `0` | **100.00%** |
| Mixed clean + corrupted | `2,500` | `2,500` | `0` | `0` | `0` | `0` | **100.00%** |

## 3. Native Fuzz Campaigns (`go1.27.4 linux/amd64`)

- Initial qualification campaign: **1,100,000** executions (`400k FuzzFix`, `400k FuzzRepair`, `300k FuzzDetect`), **0 failures**.
- Post-hardening requalification campaign: **600,000** executions (`200k FuzzFix`, `200k FuzzRepair`, `200k FuzzDetect`), **0 failures**.
- Final blocker-closure requalification campaign: **300,000** executions (`100k FuzzFix`, `100k FuzzRepair`, `100k FuzzDetect`), **0 failures**.
- **Cumulative**: **2,000,000** executions — **0 crashes, 0 panics, 0 invalid UTF-8 outputs, 0 determinism/idempotence failures**.

## 4. Static Analysis, Race Detection, and Coverage

- `go fmt ./...`, `go vet ./...`, `go mod verify`: **PASS**
- `go test -race -shuffle=on ./...`: **PASS** (0 data races)
- `staticcheck 2026.2.2 (0.8.2)`: **PASS** (0 findings)
- `govulncheck v1.10.0`: **PASS** (0 vulnerabilities found)
- Statement coverage:
  - `github.com/piperland/unbake`: **91.3%**
  - `github.com/piperland/unbake/internal/detector`: **96.0%**
  - `github.com/piperland/unbake/internal/encodings`: **92.4%**
  - `github.com/piperland/unbake/cmd/unbake`: **73.1%**
