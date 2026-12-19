# Join paired result

Go/native Rust old/native Rust new, same CPU7 (Xeon Platinum 8573C), 18 paired orders per mode. All 12 independent 16-record tapes matched exact output and quote/fallback branch before timing. The six independent allocation observer controls passed. The earlier parser-only failed preparation has no samples and is excluded.

Values are in-driver medians in ns/call. The paired column is the median of matched per-round Rust new/old changes; the next column counts rounds where new Rust is faster. Allocation events come from separate binaries with the same workload tapes.

| Workload | Go ns | Old Rust ns | New Rust ns | Paired change | Wins | Allocations (Go / old / new) |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| nil | 5.54 | 28.52 | 21.51 | -23.3% | 18/18 | 0 / 1 / 1 |
| empty-nonnil | 5.57 | 28.36 | 23.35 | -19.8% | 17/18 | 0 / 1 / 1 |
| singleton-view | 6.16 | 24.85 | 17.39 | -28.9% | 18/18 | 0 / 1 / 0 |
| two-tiny | 42.84 | 75.45 | 45.93 | -38.3% | 17/18 | 1 / 4 / 2 |
| eight-empty-separator | 82.57 | 131.83 | 85.16 | -36.1% | 18/18 | 1 / 5 / 2 |
| eight-offset-raw | 100.24 | 210.82 | 81.52 | -61.3% | 18/18 | 1 / 7 / 2 |
| eight-all-empty | 67.12 | 97.67 | 73.89 | -23.5% | 17/18 | 0 / 2 / 1 |
| 64-short-growing | 632.33 | 717.07 | 399.89 | -46.7% | 18/18 | 1 / 11 / 2 |
| 64-long-growing | 7,470.70 | 2,783.94 | 1,490.91 | -44.9% | 18/18 | 1 / 13 / 2 |
| quoted-fallback-early | 980.79 | 1,050.25 | 869.45 | -13.1% | 17/18 | 4 / 24 / 18 |
| quoted-fallback-late | 2,123.03 | 2,459.95 | 2,291.46 | -7.1% | 14/18 | 9 / 35 / 28 |
| quoted-success | 1,544.84 | 1,489.93 | 1,462.01 | -1.4% | 9/18 | 6 / 12 / 12 |

The optimization removes input-header materialization and output-buffer growth/copy from the borrowed Join path. The large and offset workloads improve, and singleton views no longer allocate. Go remains faster on several short or empty inputs and the late quoted fallback. Successful quoting does not take the changed path: only 9/18 paired wins and unchanged allocations. None of these measurements describe whole-project throughput.

The benchmark source reconstructs tapes byte-for-byte from its deterministic generators; exact tape and expected-byte hashes are in [the environment receipt](receipts/environment.json). The [native crates](native-crates) preserve full Rust for both endpoints (original emitted files plus only the driver and explicit allocator feature). The raw CSV and seal are in [receipts](receipts); measured binaries remain external and their hashes are recorded. Go TotalAlloc counts allocator-rounded bytes while Rust counts requested bytes and realloc sizes; they do not mean the same memory units.
