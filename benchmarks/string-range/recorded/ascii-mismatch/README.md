# sMetrics Hamming: guarded ASCII byte comparison

Native Go 1.26.3 vs generated Rust 1.93.1 release on one pinned Intel Xeon CPU, 18 counterbalanced rounds, 100,000 calls per condition. Exact original package; first-string ASCII and equal visible byte length choose the fast path. All other cases retain their original rune-start and byte-comparison semantics.

| Input | Go ns | Old Rust ns | New Rust ns | Median paired ratio | Rounds faster |
|---|---:|---:|---:|---:|---:|
| 16 B ASCII | 27.95 | 32.59 | 27.09 | 0.783 | 17/18 |
| 16 B ASCII reversed | 24.86 | 33.40 | 25.14 | 0.757 | 18/18 |
| 128 B ASCII | 136.40 | 195.34 | 89.41 | 0.459 | 18/18 |
| 128 B ASCII reversed | 136.82 | 194.19 | 90.56 | 0.458 | 18/18 |

This trades a few nanoseconds of fallback overhead for faster ASCII inputs. On this run the 16-byte malformed fallback was 1.08–1.09× the paired old Rust time; the 16-byte UTF-8 controls ranged 1.01–1.09×. The longer controls did not show the same slowdown. See raw runs, including both input directions. This run did not instrument allocations.

Correctness: 131,846 output matches before timing; 372 focused original-API cases for each native Rust profile versus Go before/after, exact byte-identical fallback, and the guard-removal mutant fails. All seven unchanged sMetrics unit roots pass in Go and native Rust debug/release; the unit-examples mode intentionally emits baseline bytes and does not itself exercise the optimized production body. Both complete production crates and the unit-mode crate are archived here. Original source and licenses are checked in under upstream/smetrics-39c47d93.

Replay: `python3 -I -B verify-string-mismatch-range.py OLD NEW FRESH` and `python3 -I -B benchmarks/string-range/run.py --before OLD --after NEW --cpu PIN --rounds 18 --calls 100000 --out FRESH_BENCH`.
