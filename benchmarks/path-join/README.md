# Borrow the immutable bytes in Go append(dst, string...)

Stock Go 1.26.3 path.Join gathers its input segments into a byte slice. The
previous generated Rust allocated a temporary Vec for each nonempty segment
before copying it to the destination. The new compiler uses the immutable
bytes of the already-evaluated string as the source of that copy. It does
not avoid the required copy into the destination or change the allocation
policy when capacity runs out. General mutable slice spreads are unchanged.

**What improved: allocation pressure, not a demonstrated latency win.**
Direct end-to-end calls to the original stock path.Join, release Rust,
one core. We measured allocation events in separate processes, not in
the timed benchmarks. Go is an additional reference.

| Path components | Original Go allocs/call | Former Rust | New Rust | Paired median after / before time | Faster rounds / 12 |
| --- | ---: | ---: | ---: | ---: | ---: |
| one short | 2 | 9 | 8 | 0.987 | 7 |
| four short | 2 | 12 | 8 | 0.973 | 8 |
| 32 short | 2 | 40 | 8 | 1.008 | 5 |
| four 512-byte | 2 | 12 | 8 | 0.968 | 7 |
| four with .., malformed and NUL | 4 | 16 | 12 | 0.966 | 8 |
| all empty | 0 | 1 | 1 | 0.987 | 6 |

Reported timing ratios are medians of within-round ratios, not ratios of the
lane medians. Individual ns and CPU/process data are in observed/. For 32
input components generated Rust still takes ~8.4 µs versus Go's ~1.5 µs.
A permanent throughput claim or whole-package speedup is not warranted.

The harness snapshots the five hash-pinned stock Go package files exactly
once. A temporary Go toolchain tree uses those files for both the reference
Go build and both compiler translations, with other toolchain components
linked to the installed pinned compiler. The Go driver asserts that
`go list path` actually resolves to that snapshot. Each process uses the
same precomputed component lists. Original Go tests, native semantic tests,
Go-free examples, and byte-for-byte differential outputs are separate
correctness checks, not timing gates.

    python3 benchmarks/path-join/run.py --before /path/to/old --after /path/to/new --cpu 0 --out /new/directory
    python3 benchmarks/tools/check_paired.py --app-plan benchmarks/path-join/verification-plan.json benchmarks/path-join/observed
    bash verify-immutable-string-append.sh
    bash verify-stock-path-units.sh
    bash verify-stock-path-examples.sh
    bash verify-stock-path.sh
