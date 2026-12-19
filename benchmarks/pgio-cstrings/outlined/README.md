# Faster long borrowed byte views

The typed bytes.IndexByte adapter immediately returns a match in the first 24 bytes. Beyond this prefix a separate function reads each complete 16-byte chunk in little-endian order, XORs it with the repeated needle, and tests for zero bytes. Word borrow can mark bits *after* the first true match, not before it; we use only the lowest bit. The incomplete tail is scanned one byte at a time. No allocation, unsafe code, new dependency, additional ISA assumption, or escaped borrow. Only generated crates lowering a typed bytes.IndexByte call change.

A paired pgx comparison used unchanged pinned Go and the exact #162 generated crate, changing only this Rust helper. The separate per-lane medians and median paired ratios below preserve all workloads. See raw.csv for 18 rounds × 3 lanes on one Xeon 8573C logical CPU, Go 1.26.3 and Rust 1.93.1. This is a pgx parser workload, not a database measurement.

| Case | Rust before → after | Paired time / faster rounds |
|---|---:|---:|
| First-byte delimiter | 70 → 73 ns | 1.003×; 9/18 |
| 8-byte field with 8 KiB tail | 79 → 77 ns | 0.952×; 13/18 |
| 4 KiB late | 2.447 → 0.554 µs | 0.225×; 18/18 |
| 4 KiB shifted late | 2.283 → 0.531 µs | 0.245×; 18/18 |
| 4 KiB absent | 2.476 → 0.857 µs | 0.314×; 18/18 |
| 64 packed short fields | 2.858 → 2.830 µs | 0.977×; 9/18 |
| 512 packed short fields | 19.487 → 19.839 µs | 1.011×; 8/18 |

The 15-byte case was mixed/slower (1.059× paired; 7/18 faster); the 16-byte case was flat (0.995×; 10/18). Other raw cases cover a 32 KiB field, offset early/missing, a single short field and a sticky error. The rejected inlined-tail implementation gave material early and packed-64 regressions. Go remains faster on these rows. No general short-message improvement and no timing gate are claimed.

Replay with `./benchmarks/pgio-cstrings/outlined/replay.sh <merged-162> <this-commit> <new-results-dir>` using both local Git commits. The bundled Rust/Go drivers share message bytes and output checksums. For correctness, run `./verify-index-byte-words.sh /path/to/go2rust` and the existing borrow, pgx, strictjson and Diff/Txtar replays.
