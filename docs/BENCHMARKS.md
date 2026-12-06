# Benchmarks

## Environment

- **CPU**: Intel(R) Xeon(R) Platinum 8481C (2 vCPUs)
- **OS / Arch**: Linux `6.12.105+` `x86_64` (`linux/amd64`)
- **Memory**: 7.8 GiB RAM
- **Go toolchain**: `go1.27.4 linux/amd64`
- **Reference comparison**: `python-ftfy 6.3.1` on Python `3.11.2` (`ftfy.fix_encoding()`, process startup excluded)
- **Repetitions**: 3 runs per benchmark (`-count=3 -benchmem`)

## Reproduction Commands

```bash
go test -bench=BenchmarkWorkloads -benchmem -benchtime=200ms -count=3 -run=^$ .
go test -bench='^(Benchmark100MiBClean|BenchmarkDirectReversalBaseline1KiB)$' -benchmem -benchtime=1x -count=3 -run=^$ .
```

## Scaling Across Sizes (Median of 3 Runs)

| Workload | 128 B | 1 KiB | 10 KiB | 100 KiB | 1 MiB | 10 MiB | Allocs (1 KiB) |
|---|---:|---:|---:|---:|---:|---:|---:|
| ASCII | `53.4 ns` (`2,396 MB/s`) | `282.5 ns` (`3,624 MB/s`) | `2.66 µs` (`3,847 MB/s`) | `26.3 µs` (`3,897 MB/s`) | `272 µs` (`3,853 MB/s`) | `2.72 ms` (`3,858 MB/s`) | `0 B, 0 allocs` |
| CleanMultilingual | `2.57 µs` (`49.8 MB/s`) | `20.0 µs` (`51.1 MB/s`) | `193 µs` (`52.9 MB/s`) | `1.94 ms` (`52.7 MB/s`) | `19.9 ms` (`52.7 MB/s`) | `202 ms` (`51.9 MB/s`) | `0 B, 0 allocs` |
| SingleLayer | `10.4 µs` (`12.2 MB/s`) | `74.8 µs` (`13.7 MB/s`) | `745 µs` (`13.7 MB/s`) | `7.38 ms` (`13.9 MB/s`) | `110.9 ms` (`9.5 MB/s`) | `741 ms` (`14.2 MB/s`) | `2,848 B, 8 allocs` |
| MultiLayer | `27.6 µs` (`4.6 MB/s`) | `165.7 µs` (`6.2 MB/s`) | `1.64 ms` (`6.2 MB/s`) | `16.5 ms` (`6.2 MB/s`) | `165.8 ms` (`6.3 MB/s`) | `1.67 s` (`6.3 MB/s`) | `6,768 B, 17 allocs` |
| MixedText | `12.0 µs` (`10.6 MB/s`) | `92.6 µs` (`11.1 MB/s`) | `909 µs` (`11.3 MB/s`) | `8.99 ms` (`11.4 MB/s`) | `90.3 ms` (`11.6 MB/s`) | `917 ms` (`11.4 MB/s`) | `3,264 B, 132 allocs` |
| Ambiguous | `3.39 µs` (`37.8 MB/s`) | `26.4 µs` (`38.8 MB/s`) | `267 µs` (`38.4 MB/s`) | `2.66 ms` (`38.5 MB/s`) | `27.2 ms` (`38.6 MB/s`) | `266 ms` (`39.4 MB/s`) | `0 B, 0 allocs` |
| InvalidUTF8 | `34.6 ns` | `34.4 ns` | `34.6 ns` | `34.5 ns` | `34.9 ns` | `34.6 ns` | `0 B, 0 allocs` |
| Adversarial | `11.3 µs` (`11.3 MB/s`) | `83.6 µs` (`12.2 MB/s`) | `392 µs` (`26.1 MB/s`) | `3.86 ms` (`26.5 MB/s`) | `38.5 ms` (`27.2 MB/s`) | `1.27 s` (`8.2 MB/s`) | `6,504 B, 179 allocs` |

### 100 MiB Clean ASCII & Direct Reversal Baseline

- `Benchmark100MiBClean` (`MaxInputBytes: 128 MiB`): **`28.1 ms/op` (`3,730 MB/s`, `0 B/op`, `0 allocs/op`)**.
- `BenchmarkDirectReversalBaseline1KiB` (unchecked `sloppy-windows-1252` encode + `utf-8` decode, no detection): **`23.7 µs/op` (`43.1 MB/s`, `2,624 B/op`, `6 allocs/op`)**.

## Comparison Against `python-ftfy 6.3.1` (`ftfy.fix_encoding()`)

| Workload | Size | Unbake (`Repair`) | `ftfy.fix_encoding()` | Speedup |
|---|---:|---:|---:|---:|
| Clean ASCII | 1 KiB | `282.5 ns` (`3,624 MB/s`) | `5,488 ns` (`193.9 MB/s`) | `19.4x` |
| Clean Multilingual | 1 KiB | `20.0 µs` (`51.1 MB/s`) | `144.1 µs` (`7.6 MB/s`) | `7.2x` |
| Single-Layer Mojibake | 1 KiB | `74.8 µs` (`13.7 MB/s`) | `211.9 µs` (`4.9 MB/s`) | `2.8x` |
| Multi-Layer Mojibake | 1 KiB | `165.7 µs` (`6.2 MB/s`) | `273.5 µs` (`3.9 MB/s`) | `1.7x` |
| Mixed Clean + Corrupted | 1 KiB | `92.6 µs` (`11.1 MB/s`) | `510.1 µs` (`2.0 MB/s`) | `5.5x` |
| Clean Multilingual | 100 KiB | `1.94 ms` (`52.7 MB/s`) | `13.00 ms` (`7.9 MB/s`) | `6.7x` |
| Mixed Clean + Corrupted | 100 KiB | `8.99 ms` (`11.4 MB/s`) | `49.41 ms` (`2.1 MB/s`) | `5.5x` |

Note: `InvalidUTF8` rejects in ~34.5 ns regardless of size because the invalid byte sequence (`\xff\xfe`) occurs near the start of the test payload and `utf8.ValidString` fails fast on the first invalid byte.
