# Borrow input for TreeDB's strict metadata JSON validator

The unchanged Go package calls `utf8.Valid`, then `json.Valid`, then checks escapes. Its generated Rust used to clone the input at both validator calls, even when the first byte was illegal. Both adapters now pass exactly the current byte-slice window to the same read-only validator, then release the borrow before the next Go operation. No callbacks, lifetime changes to Go-visible data, JSON parser replacement or change to `ParseUint`. The parent already borrows for `IndexByte`; this measures *only* the two validator changes on top of that baseline.

The rows below are separate cases, not a combined application speedup. Time columns are independent medians in ns per invocation. The ratio is computed **within** each paired round first, then summarized; lower is faster. Allocation columns count allocator events per Rust invocation, not bytes or peak memory.

| Input | Go ns | Generated before ns | Generated after ns | Paired after/before | Faster rounds | Rust allocations before→after |
|---|---:|---:|---:|---:|---:|---:|
| Small valid object | 192 | 242 | 159 | 0.645 | 12/12 | 4→2 |
| Valid quoted 8 KiB ASCII | 47,315 | 23,173 | 18,744 | 0.964 | 7/12 | 3→1 |
| Valid, 128 ordinary escapes | 5,459 | 6,634 | 2,994 | 0.420 | 12/12 | 3→1 |
| Valid, 64 escaped surrogate pairs | 12,638 | 13,014 | 10,786 | 0.879 | 9/12 | 259→257 |
| Illegal syntax at start of 8 KiB input | 791 | 650 | 387 | 0.559 | 12/12 | 3→1 |
| Illegal UTF-8 at start of 8 KiB input | 14 | 127 | 8 | 0.061 | 12/12 | 1→0 |
| Illegal UTF-8 at end of 8 KiB input | 296 | 373 | 262 | 0.657 | 12/12 | 1→0 |

The allocation reduction holds in every measured case. Timing for ordinary valid 8 KiB is **inconclusive**: pairs split 7:5. Most allocations for escaped surrogate pairs remain. This is one function used for metadata validity, not general JSON ingestion, document parsing, or a database benchmark.

## Reproduce and audit

Use Go 1.26.3 on linux/amd64 and Rust 1.93.1. Build the parent and candidate binaries separately. From the repository root:

```sh
python3 benchmarks/strictjson-borrow/run.py --before /absolute/before/go2rust --after /absolute/after/go2rust --out /new/run --rounds 12
python3 benchmarks/tools/check_paired.py --paired-effects --app-plan benchmarks/strictjson-borrow/verification-plan.json /new/run
bash benchmarks/strictjson-borrow/verify-views.sh /absolute/after/go2rust
bash verify-real.sh
```

The performance driver validates the pinned Go source snapshot once, uses identical input bytes and verifies expected validity on every iteration. CPU 0, one process per measurement, twelve rotated timed rounds with three separate allocation rounds; full 315 rows and compiler hashes under `observed/`. The additional native controls keep an alias live, mutate it between calls, validate nil/empty and bounded views, and verify invalid bytes just outside the view remain untouched. The original replay verifies exact regeneration, debug/release, 9,050 Go/Rust inputs and a mutation control.

The recorded timings predate integration on the Parquet and C-string verifier changes. On the composed base, each full generated benchmark Cargo project (including runtime, ported function, harness and manifests) was byte-identical to its respective timed endpoint. The compiler, upstream differential suite and live-window controls were run on the composed changes; wall-clock timings were not rerun.
