# Own private decoded-rune inputs

The compiler already admits fresh string→[]rune conversions whose capacity and identity are not observed. A narrower, name-independent proof keeps a qualifying owner as Vec<i32> rather than a shared slice header. Scalar reads and len use the vector directly; an exact two-owner swap moves the allocations without copying elements. The UTF-8 decoder is shared, including Go’s one-byte advance on malformed input. Out-of-range text and signed index handling are retained.

This does not admit more Go programs. A header copy, slice view, cap/nil observation, escaping slice, element write or address, callback, effectful index, or non-permutation assignment leaves the old representation in place when the source was already supported. The supplied unchanged v1.0.2 original tests run in Go-free Rust, both debug and release. The Go/Rust oracle checks 68,368 pairs per profile with separate malformed-advance and refusal controls. Both empty cases and the equal-string bypass are byte-identical in the generated source. v1.2’s view cases remain covered by their separate fallback replay.

## Matched timing and allocation controls

One Intel Xeon 8573C logical CPU, Go 1.26.3 and Rust 1.93.1. Identical input pairs for unchanged Go and both actual compiler-emitted Rust ends (trees `abb2409fdbcb1fac05ef2f029c60c0d26399f426` → `9e364a6842b838d8795ff49f2043587f183a6b3e`). Allocation counting used separate builds/processes outside the timing samples.

| Input | Rust before → after | Go | Rust allocations before → after |
|---|---:|---:|---:|
| 32×32 ASCII | 4.55 → 1.55 µs | 2.69 µs | 5 → 3 |
| 128×128 ASCII | 67.6 → 26.7 µs | 33.9 µs | 5 → 3 |
| 256×256 ASCII | 281 → 101 µs | 147 µs | 5 → 3 |
| 12×1,024 or reversed | 52.5 → ~20.4 µs | 30–32 µs | 5 → 3 |
| 128×128 malformed UTF-8 | 73.1 → 29.9 µs | 38.1 µs | 15 → 13 |
| Multibyte, unequal lengths | 43.6 → 17.5 µs | 24.5 µs | 5 → 3 |

Those and the tiny mixed case (54 of 96 pairs unequal) beat both previous Rust and Go in every one of their eight matched pairs on this runner. The equal bypass was mixed (20.3 → 20.8 ns by medians, paired 0.918×, 5/8 faster than previous Rust); the empty bypass was 24.2 → 19.8 ns (paired 0.886×, 6/8 faster). Both bypasses allocate zero and neither is a guaranteed timing improvement. This is one library benchmark, not claimed parity for other packages or workloads. No timing thresholds in CI.

Re-run on Linux/amd64 using `./replay.sh </path/to/repo/.git> <before> <after> <new-results-dir>` with the supplied commits and pinned toolchains. A bare repo path also works. For correctness use `LEVEN_COMPILER=/path/to/go2rust ./verify-levenshtein-v102.sh` from the repo root.
