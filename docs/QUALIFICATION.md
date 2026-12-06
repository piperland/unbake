# Qualification Summary

Qualification is reported separately for (1) the **Independent Public-Domain UDHR Corpus** (genuinely distinct real-world texts across 28 languages, zero wrapper multiplication; see [testdata/PROVENANCE.md](../testdata/PROVENANCE.md)) and (2) the **Generated Regression Corpus**.

## 1. Independent Public-Domain UDHR Evaluation (`TestIndependentUDHREvaluation`)

Source: Official United Nations Universal Declaration of Human Rights translations across 28 languages (`eric-muller/udhr@e6a1b6f`, Public Domain).

- **In-repo offline CI fixture** (`testdata/independent_udhr.tsv`, 140 genuinely distinct texts, SHA-256 `25c8f7ac5b0a4ad98850e2276b5efac2d89e248b424dd416ba358ee044157e86`): Clean `140/140` (`100.00%`, FP=`0`), Single-layer `1,005/1,040` (`96.63%`, wrong=`0`), Multi-layer `518/520` (`99.62%`, wrong=`2`), Mixed-text `117/130` (`90.00%`, partial=`12`, wrong=`0`).
- **Full 1,810-paragraph UDHR audit** (SHA-256 `beea0d45beae46571a83c8a400d69681ffb7739d818f1c7e84ff2f1e6312097d`): reported in the tables below.

### Clean Preservation

| Corpus | Total | Preserved | Modified (FP) | Errors | Preservation Rate | FP Rate |
|---|---:|---:|---:|---:|---:|---:|
| Independent UDHR (28 languages) | `1,810` | `1,810` | `0` | `0` | **100.0000%** | **0.0000%** |

### Corrupted Recovery (7-Category Classification)

| Category | Total | Exact | Unchanged | Partial | Wrong | Errors | Exact Recovery | Exact Precision |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Single-layer (8 codecs) | `6,568` | `6,333` | `235` | `0` | `0` | `0` | **96.42%** | **100.00%** |
| Multi-layer (2x & 3x) | `2,176` | `2,176` | `0` | `0` | `0` | `0` | **100.00%** | **100.00%** |
| Mixed clean + corrupted | `821` | `751` | `1` | `69` | `0` | `0` | **91.47%** | **91.59%** |

Single-layer breakdown by codec (`wrong=0`, `errors=0` across all 8):
`latin-1` `100.00%` (`821/821`), `cp437` `100.00%` (`821/821`), `sloppy-windows-1252` `99.88%` (`820/821`), `sloppy-windows-1254` `99.88%` (`820/821`), `sloppy-windows-1253` `97.08%` (`797/821`), `sloppy-windows-1251` `95.49%` (`784/821`), `sloppy-windows-1250` `90.01%` (`739/821`), `macroman` `89.04%` (`731/821`).

## 2. Generated Regression Corpus (`TestHeldOutQualificationCorpus`)

| Category | Total | Exact / Preserved | Unchanged | Partial | Wrong / FP | Errors | Rate |
|---|---:|---:|---:|---:|---:|---:|---:|
| Clean multilingual | `10,800` | `10,800` | — | — | `0` | `0` | **100.0000%** |
| High-risk clean fixtures | `18` | `18` | — | — | `0` | `0` | **100.0000%** |
| Single-layer (8 codecs) | `6,000` | `5,820` | `180` | `0` | `0` | `0` | **97.00%** |
| Multi-layer (2x & 3x) | `2,500` | `2,500` | `0` | `0` | `0` | `0` | **100.00%** |
| Mixed clean + corrupted | `2,500` | `2,300` | `50` | `150` | `0` | `0` | **92.00%** |

## 3. Native Fuzz Campaigns (`go1.27.4 linux/amd64`)

- Initial qualification campaign: **1,100,000** executions (`400k FuzzFix`, `400k FuzzRepair`, `300k FuzzDetect`), **0 failures**.
- Post-hardening requalification campaign: **600,000** executions (`200k FuzzFix`, `200k FuzzRepair`, `200k FuzzDetect`), **0 failures**.
- **Cumulative**: **1,700,000** executions — **0 crashes, 0 panics, 0 invalid UTF-8 outputs, 0 determinism/idempotence failures**.

## 4. Static Analysis, Race Detection, and Coverage

- `go fmt ./...`, `go vet ./...`, `go mod verify`: **PASS**
- `go test -race -shuffle=on ./...`: **PASS** (0 data races)
- `staticcheck 2026.2.2 (0.8.2)`: **PASS** (0 findings)
- `govulncheck v1.10.0`: **PASS** (0 vulnerabilities found)
- Statement coverage:
  - `github.com/piperland/unbake`: **91.7%**
  - `github.com/piperland/unbake/internal/detector`: **96.4%**
  - `github.com/piperland/unbake/internal/encodings`: **92.4%**
  - `github.com/piperland/unbake/cmd/unbake`: **73.1%**
