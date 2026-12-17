# Direct ASCII85 slice-header copy experiment

This optimization removes a clone only for a direct, ordinary local slice's
header during a single indexed store of pure integer or boolean expressions.
It does not keep a borrow of the backing array, alter any bounds check, or
touch the immutable archive's original Go source. Methods, calls,
pointer-backed and named headers, fields, array indexes, global reads and
trapping indirect RHS loads continue through their prior paths. Neither
codec-specific Rust code nor changes to len/get/view were required.

## Initial measurement before the later runtime changes

Native optimized Rust before/after, seven warm alternating/rotated samples,
one pinned CPU on Xeon Platinum 8573C, Linux/amd64/Rust 1.93.1. Each sample
processed the same 1 MiB + 3 byte input 16 times. Both timed binaries did
zero allocations; separately instrumented counts and all checksums matched
the unchanged Go codec. The output checksum is outside the stopwatch.

| Workload | Before median (range), ms | Candidate median (range), ms | Go median, ms |
| --- | ---: | ---: | ---: |
| Mixed bytes, encode | 17.103 (13.285–24.686) | 12.126 (9.597–19.087) | 2.086 |
| Zero bytes, encode | 11.161 (10.030–13.733) | 8.126 (8.036–9.952) | 0.989 |
| Mixed bytes, decode | 9.480 (7.788–11.795) | 8.968 (6.623–10.731) | 2.770 |
| Zero bytes, decode | 3.726 (3.443–4.317) | 2.318 (2.244–2.686) | 0.748 |

The improvement is clearest for zero payloads and mixed encoding. Mixed
decode is noisy; the modest median difference is not a reliable speed
claim. Go remains substantially faster. Preallocated in-memory buffers
omit streaming overhead, file access, disk latency and transport entirely.

## Forward baseline with the copy/runtime changes

The baseline is the fully qualified ASCII85 port plus the preceding slice
copy/string runtime work and index-order guard (compiler `bc3a91b`). In
this comparison both generated crates, including their runtimes and
original Go inputs, differ only by shared-header borrows in the emitted
stores. Encoding borrows seven sites and decoding five. Timed allocations
remained zero in eight separately instrumented Rust checks.

These are median milliseconds per operation, before → after. Each operation
processes 1 MiB + 3 bytes. The two independent paired runs use one pinned CPU
each and the same benchmark input/returned sizes/checksums in Go and Rust.

| Workload | 7 × 16 warm pairs (CPU 8) | 11 × 24 warm pairs (CPU 6) | Go, larger run |
| --- | ---: | ---: | ---: |
| Mixed bytes, encode | 19.952 → 15.726 | 15.501 → 12.054 | 2.580 |
| Zero bytes, encode | 16.009 → 12.050 | 11.104 → 8.544 | 0.990 |
| Mixed bytes, decode | 10.219 → 11.603 | 10.615 → 7.678 | 2.217 |
| Zero bytes, decode | 4.956 → 2.785 | 3.933 → 2.740 | 0.820 |

Encoding and zero-heavy decoding improved in both runs. Mixed-byte decoding
improved in the larger run but was noisier and had a worse marginal median
in the shorter run; treat it as workload- and run-sensitive, not a blanket
speed claim. See [exact forward pins and raw timings](results/).

## Replay on the corrected baseline

Replayed the optimization directly atop the named-array-return correctness
fix (`1c0ed2d53a4ab7d36f22b262d1ed34f786c4a6f5`). Fresh generation recovered
the same complete ASCII85 tree IDs as the paired runs, before
(`0b18b067e90de42c2230d8ade926815c5ac91e90`) and after
(`caffe3bc4005036862e481b95199ddc72fd399ec`). The kernel and runtime SHA-256
digests match the forward pins. All seven modified generated crates replay
byte-for-byte. The borrowed-store and named-array-field checks both passed
in debug and release, including rejection of implicit named-result array
overwrites. This establishes source equivalence; it is not a new timing
measurement.

## Reproduce

From the optimization commit on Linux amd64 with pinned Go 1.26.3, Rust,
Cargo and Python installed, choose an unused output directory and an allowed
CPU. Use the optimization commit and its exact baseline parent. For later
revisions, supply explicit before/after commits. The initial measurement
used compiler `42ac00b`; the forward measurements used compiler
`bc3a91b` (see the separate source pins).

    bash benchmarks/ascii85-kernel/prepare.sh HEAD^ HEAD /tmp/ascii85-store-bench
    cd /tmp/ascii85-store-bench
    python3 measure.py --cpu 0 --samples 7

The setup archives both commits' generated production/test crates and
original Go files. It changes no generated source, only adds the standalone
driver. Go uses GOAMD64=v1 and the pinned heap-growth comparator. The
optional standalone allocation count is outside the timing experiment:

    taskset -c 0 ./bin/base-full-alloc encode mixed 1048579 16
    taskset -c 0 ./bin/pure-store-alloc encode mixed 1048579 16

[Recorded paired timing and allocation rows](results/) include preflight
rows marked sample 0; these are excluded from the medians. Replay
`verify-borrowed-slice-store.sh` for positive and negative eligibility,
shared backing and trap order. The original `verify-ascii85.sh` exercises
both generated files and the direct/streaming parity corpus independently.
