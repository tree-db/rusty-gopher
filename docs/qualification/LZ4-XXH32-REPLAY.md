# Replay the unchanged LZ4 xxh32 port

This is the [`internal/xxh32` package of LZ4 v4.1.22](https://github.com/pierrec/lz4/tree/fdaa7e2eae2400f761d8503ca047b46d2ab67507/internal/xxh32), pinned to
`fdaa7e2eae2400f761d8503ca047b46d2ab67507`. It is **not** a port of
the complete LZ4 package or its ARM assembly path. Linux/amd64 Go 1.26.3
selects the portable implementation and the original external test package:

| Original Go file | Generated Rust file |
| --- | --- |
| `internal/xxh32/xxh32zero.go` | `src/ported/internal/xxh32/xxh32zero.rs` |
| `internal/xxh32/xxh32zero_other.go` | `src/ported/internal/xxh32/xxh32zero_other.rs` |
| `internal/xxh32/xxh32zero_test.go` | `src/ported/internal/xxh32/xxh32zero_test.rs` |

The original Go inputs, license, and SHA-256 pins are in
`upstream/go-lz4-xxh32`. The Cargo package and all generated source are
in `generated/lz4-xxh32`; its manifest lists source paths and hashes.
The unselected ARM files remain in the pinned Go archive, not in that crate.

## Run the Rust without Go

With Rust 1.93.1 installed, from the repository root:

```sh
cd generated/lz4-xxh32
cargo test --offline --locked --lib
cargo test --offline --locked --lib -- --ignored
```

Add `--release` before `--` for either command's release build. The
first command runs all nine original `Test*` functions, from the original
external Go file. It deliberately leaves benchmark roots ignored. The
second command explicitly runs all six original fixed-count workloads,
including aligned and unaligned xxh32, the CRC32 zero-table control,
and FNV-1. Each replay sets `b.N = 7`.

Fixed-count replay tests the lowered workload and iteration behavior.
It does not reproduce Go's benchmark warm-up, harness, allocation
measurement, or timing. Do not interpret either harness's reported
execution times as comparative performance.

## Rebuild and verify

On Linux/amd64 with pinned Go 1.26.3 and Rust 1.93.1:

```sh
export CGO_ENABLED=0 GOAMD64=v1 GOFLAGS= GOWORK=off GOPROXY=off GOTOOLCHAIN=local
go build -trimpath -o /tmp/go2rust .
/tmp/go2rust translate \
  --source upstream/go-lz4-xxh32 --package ./internal/xxh32 \
  --tests include --test-byte-capacity --bench-replay 7 --postprocess none \
  --append-profile go1.26.3-linux-amd64-v1-heap --out /tmp/xxh32-rust
bash scripts/verify/verify-lz4-xxh32-all.sh
bash scripts/verify/verify-lz4-xxh32-production.sh
bash scripts/verify/verify-array-pointers.sh
bash scripts/verify/verify-compiler-test-byte-capacity.sh
```

Choose an output path that does not already exist. The full-source
verifier checks the original file bytes and Go-selected files, replays
all originals under Go and both Rust build profiles, confirms unchanged
deterministic generated output, and instruments a temporary Rust copy
to verify all six workloads enter their original counted loops exactly
seven times. It also confirms a checksum mutant triggers an actual
original assertion. The pinned Go reference uses
`-gcflags=all=-d=variablemakethreshold=0`, as required by the selected
append capacity profile. For these original test locals,
`--test-byte-capacity` asks the pinned Go compiler for exact per-site
conversion facts while building, not running, a temporary test binary.
That build reads the selected source files captured for parsing, not the
live checkout. The emitted capacity ledger records those facts; the generated Rust
does not call Go. Without the opt-in, the compiler still rejects conversions
whose spare capacity it cannot reproduce. No speed comparison is asserted.

## Independent production checks

The production-only verifier compiles the exact source files into two
Rust counterparts, runs the nine original Go tests, checks deterministic
output, and matches 2,265 records from a separate checksum and streaming
oracle in each Go-free Rust build profile. It also compares against an independently written
xxHash32 reference and detects a changed checksum prime and a
changed partial-write count.

The records cover empty inputs, 1–3 byte offsets, 16-byte boundaries,
longer buffers, chunked writes, reset, preserving state across
`Sum`, and appending digest bytes into a caller-owned prefix buffer.
Some writes completing a partial block return the bytes left after that
fill, not their input length. The Rust result preserves that behavior.

Directional allocation observations, 500 warmed 4 KiB operations per
release profile, not throughput or an acceptance gate:

| Operation | Go allocations/op | Rust allocations/op |
|---|---:|---:|
| One-shot checksum | 0 | 0 |
| Write, reset | 0 | 0 |
| Write, Sum32, reset | 0 | 2 |

The two remaining allocations are from the generated local fixed-array
slice in `Sum32`; the warmed pointer projections themselves do not allocate.
