# Exact combined replay after composition

This is a separate seven-round run of both MVCC allocation changes on the
bounded-endian baseline. The before/after compiler commits and trees are in
[`commits.txt`](recorded-composed/commits.txt); the compiler binary hashes,
toolchains, CPU and source manifest are in
[`environment.json`](recorded-composed/environment.json). The same unchanged
Go package, workload, heap-append profile and count controls are used for
all three lanes.

| Operation, spare capacity | Go ns/call | Rust before → after ns/call | Paired after/before | Rust allocations/call |
|---|---:|---:|---:|---:|
| Namespace prefix | 13.42 | 86.62 → 62.00 | 0.632 (6/7 faster) | 2 → 0 |
| Encode 8-byte key | 59.16 | 674.84 → 606.06 | 0.890 (6/7) | 4 → 0 |
| Encode 64-byte key | 334.17 | 3179.55 → 2981.84 | 0.957 (6/7) | 4 → 0 |

The allocation result repeated; forced-growth 8-byte keys also repeated
6 → 2 allocations. The 8-byte timing improvement is modest and Go is still
about 10× faster on this path. The 64-byte paired ratios ranged from 0.724
to 1.121; that is not a convincing timing win. These are per-call codec
measurements, not TreeDB throughput.

The larger, [historical direct comparison](WORD-SCRATCH.md) reported roughly
36 ns Go vs 340 ns final Rust for the spare 8-byte key. Don't combine its
absolute timings with this run. The newly composed crates match 12 of 13
archived files at each of the baseline, prefix-only and combined stages.
Only `src/go_std.rs` differs: the inherited bounded-endian change optimizes
reads, which are not reachable from either measured encode API. Generated
codec code and the driver are byte-identical; whole binaries are not.

Build each compiler at its recorded commit with the pinned Go toolchain,
`CGO_ENABLED=0 GOAMD64=v1 go build -p 1 -trimpath -buildvcs=false -o /path/to/bin .`.
Run the same driver with the recorded toolchains:

```sh
python3 -B benchmarks/mvcc-encode/run.py \
  --before /path/to/before --after /path/to/after --cpu 0 --rounds 7 --out /new/output
python3 -IB benchmarks/tools/check_paired.py \
  --app-plan benchmarks/mvcc-encode/verification-plan.json \
  benchmarks/mvcc-encode/recorded-composed
```

The offline check verifies the expected conditions, lane order and call
counts, equal checksums, and all reported medians. It does not authenticate
the source of timing measurements from CSV alone.
