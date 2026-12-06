# Benchmarks

## Environment

- **CPU**: Intel(R) Xeon(R) Platinum 8481C (2 vCPUs)
- **OS / Arch**: Linux `6.12.105+` `x86_64` (`linux/amd64`)
- **Memory**: 7.8 GiB RAM
- **Go toolchain**: `go1.27.4 linux/amd64`
- **Reference comparison**: `python-ftfy 6.3.1` on Python `3.11.2` (`ftfy.fix_encoding()`, process startup excluded)
- **Repetitions**: 3 runs per benchmark (`-count=3 -benchmem`)

These measurements describe the specified workloads and environment; performance and allocations vary with inputs, options, and hardware. The Go and Python implementations have different runtimes and behavior.

## Reproduction Commands

```bash
go test -bench=BenchmarkWorkloads -benchmem -benchtime=200ms -count=3 -run=^$ .
go test -bench='^(Benchmark100MiBClean|BenchmarkDirectReversalBaseline1KiB)$' -benchmem -benchtime=1x -count=3 -run=^$ .
```

## Revalidated Results (1 KiB, Median of 3 Runs, Full All-Codec Tie-Breaking)

| Workload (1 KiB) | Unbake (`Repair`) | Throughput | Allocations | `ftfy 6.3.1` (`fix_encoding`) | Speedup |
|---|---:|---:|---:|---:|---:|
| Clean ASCII | `282.5 ns/op` | `3,625 MB/s` | `0 B/op, 0 allocs` | `5,488 ns/op` (`193.9 MB/s`) | `19.4x` |
| Clean Multilingual | `19.2 µs/op` | `53.4 MB/s` | `0 B/op, 0 allocs` | `144.1 µs/op` (`7.6 MB/s`) | `7.5x` |
| Single-Layer Mojibake | `109.6 µs/op` | `9.3 MB/s` | `3,008 B/op, 11 allocs` | `211.9 µs/op` (`4.9 MB/s`) | `1.9x` |
| Multi-Layer Mojibake | `227.6 µs/op` | `4.5 MB/s` | `6,144 B/op, 23 allocs` | `273.5 µs/op` (`3.9 MB/s`) | `1.2x` |
| Mixed Clean + Corrupted | `206.8 µs/op` | `5.0 MB/s` | `7,064 B/op, 328 allocs` | `510.1 µs/op` (`2.0 MB/s`) | `2.5x` |
| Invalid UTF-8 | `33.9 ns/op` | `30,190 MB/s` | `0 B/op, 0 allocs` | — | — |
| Direct Reversal Baseline | `23.7 µs/op` | `43.1 MB/s` | `2,624 B/op, 6 allocs` | — | — |

### 100 MiB Clean ASCII

- `Benchmark100MiBClean` (`MaxInputBytes: 128 MiB`): **`31.8 ms/op` (`3,293 MB/s`)**.

The measured clean ASCII and multilingual workloads used `0 B/op, 0 allocs/op`; this does not imply every clean multilingual input takes the same path.
