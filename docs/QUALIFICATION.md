# Qualification Summary

## Held-Out Corpus Evaluation (`TestHeldOutQualificationCorpus`)

Evaluated on **21,800** samples (10,800 clean multilingual samples + 11,000 mechanically generated corrupted samples across 8 encodings, 2–3 layers, and mixed-script surrounds):

| Gate | Target | Measured Result | Status |
|---|---:|---:|---|
| Held-out clean preservation | ≥ 99.9% | **100.0000%** (`10,800 / 10,800`, FP = 0) | PASS |
| High-risk clean regression fixtures | 100% | **100.00%** (`18 / 18`) | PASS |
| Single-layer exact recovery | ≥ 95.0% | **97.50%** (`5,850 / 6,000`) | PASS |
| Multi-layer exact recovery (2x & 3x) | ≥ 90.0% | **100.00%** (`2,500 / 2,500`) | PASS |
| Mixed clean + corrupted exact recovery | ≥ 90.0% | **92.00%** (`2,300 / 2,500`) | PASS |
| Fabricated missing content | 0 | **0** | PASS |
| Invalid UTF-8 on successful repair | 0 | **0** | PASS |
| Crashes / panics / hangs | 0 | **0** | PASS |

### Single-Layer Recovery Breakdown by Encoding

| Encoding | Exact Recovery |
|---|---:|
| `latin-1` | `750 / 750` (`100.00%`) |
| `sloppy-windows-1252` | `750 / 750` (`100.00%`) |
| `sloppy-windows-1254` | `750 / 750` (`100.00%`) |
| `cp437` | `750 / 750` (`100.00%`) |
| `sloppy-windows-1251` | `720 / 750` (`96.00%`) |
| `sloppy-windows-1250` | `720 / 750` (`96.00%`) |
| `sloppy-windows-1253` | `720 / 750` (`96.00%`) |
| `macroman` | `690 / 750` (`92.00%`) |

## Native Fuzz Campaign (`go1.27.4 linux/amd64`)

Executed **1,100,000** total fuzzing iterations across 3 native targets:

| Target | Executions | Duration | New Corpus Entries | Crashes / Invariant Failures |
|---|---:|---:|---:|---:|
| `FuzzFix` | `400,000` | `65.16s` | `26` | `0` |
| `FuzzRepair` | `400,000` | `67.60s` | `109` | `0` |
| `FuzzDetect` | `300,000` | `10.79s` | `33` | `0` |
| **Total** | **`1,100,000`** | **`143.55s`** | **`168`** | **`0`** |

## Static Analysis, Race Detection, and Coverage

- `go fmt ./...`, `go vet ./...`, `go mod verify`: **PASS**
- `go test -race -shuffle=on ./...`: **PASS** (0 data races)
- `staticcheck 2026.2.2 (0.8.2)`: **PASS** (0 findings)
- `govulncheck v1.10.0`: **PASS** (0 vulnerabilities found)
- Statement coverage:
  - `github.com/piperland/unbake`: **92.0%**
  - `github.com/piperland/unbake/internal/detector`: **96.4%**
  - `github.com/piperland/unbake/internal/encodings`: **92.4%**
  - `github.com/piperland/unbake/cmd/unbake`: **73.1%** (uncovered lines are `main()` wrapper and OS `io.ReadAll`/`io.WriteString` error paths)
