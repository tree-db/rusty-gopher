# One receiver borrow for remaining byte counts

Base: Rusty Gopher main `f000f84e9868b7b7fb66ee1571c3daa4e46a6f9c` (#322), tree `696ae7cab3e0459b284ee1e8ed76307197a264f9`. On the pinned unchanged pgx `internal/pgio` Go source, the original generated expression `len(r.s) - r.rp` borrowed the same record twice and took temporary Rust owners of its receiver and slice. The optimized expression reads the visible byte length and cursor in one immutable borrow and keeps Go's wrapping `int` subtraction. There is no altered malloc/free policy or runtime.

The proof takes only an exact built-in `len` of a direct byte slice field minus the direct `int` field of the same original pointer receiver. It excludes promoted/addressed/captured/rebound receiver bindings and computed field expressions. The borrow does not cover sibling calls, cursor mutation, error construction or later decoding. The same typed direct-field checker is shared with the existing endian and `IndexByte` proofs. The pinned generated `read.rs` changes only four occurrences of the paired field read (`need`, `failShort`, `Remaining`, and an error-formatting argument); unsigned word loads themselves are unchanged.

## Matched timings

Pinned Go 1.26.3 heap profile and Rust 1.93.1 release on virtual CPU 7 (AMD EPYC 9V74). Six workloads, each measured in timing and separate allocation modes, with 18 rotated timing rounds. Timings are separately measured per-lane p50 in ns per reader/declared batch. Paired percentages below compare new Rust with old Rust within each round. Runner verifies the same checksums for all three binaries. This isn't end-to-end database throughput or a claim of host exclusivity.

| Work per reader | Native Go | Old Rust | New Rust | Paired median reduction | New faster |
| --- | ---: | ---: | ---: | ---: | ---: |
| one u16 | 7.568 | 51.099 | 41.470 | 19.1% | 15/18 |
| one u32 | 7.545 | 49.520 | 40.204 | 20.8% | 17/18 |
| one u64 | 7.351 | 48.847 | 40.733 | 17.0% | 18/18 |
| 16 u64 | 72.545 | 375.433 | 197.708 | 47.8% | 17/18 |
| 128 u64 | 567.578 | 2736.249 | 1233.906 | 55.5% | 18/18 |
| truncated u64 | 253.776 | 215.399 | 204.201 | 5.5% | 11/18 |

No sustained regression appeared across these cells. The truncated cell is noisy, not a claimed speedup. Allocator events are unchanged: **0/1/1** Go/old/new per successful reader and about **2/7/7** per truncated case, in separately instrumented binaries. An earlier capture with a less restrictive source proof had byte-identical emitted pgx benchmark source and similar 128-word timing (578/2789/1267 ns; faster 18/18). The exact final compiler and original profile each have separate binary fingerprints.

## Replay

```sh
bash verify-receiver-remaining-read.sh /absolute/before /absolute/after /new/qualification
bash verify-jackc-pgx-store.sh /absolute/after
python3 -IB benchmarks/pgio-reads/run.py --before /absolute/before \
  --after /absolute/after --out /new/run --cpu 7 --rounds 18 --scale 0.55
python3 -IB benchmarks/tools/check_paired.py /new/run --app-plan benchmarks/pgio-reads/verification-plan.json
```

Go and Go-free old/new Rust debug/release match all **368,641** boundary records: nil receivers, aliased/shifted/clipped/nil slice headers, visible `len` versus `cap`, constrained negative offsets, and wrapping at signed extremes. The different-receiver, `cap`, and rebound shapes retain identical generated expressions; a valid-Go sibling mutation stays refused before any output on both compilers. The original suite verifies all 23 pgx roots, 4,096 wire/cursor rows and 61 staged-order rows per mode, including end-of-buffer error and sticky cursor state. `go vet .` and `go test .` pass. Raw benchmark sample coverage and medians are checked independently (378 final process samples).

Exact integrated replay after #323: compiler SHA-256 `46876d2fe7d0e58669676c1f20af960dba8e2f51e2e37e02d14ed55922c0296e` passed the 368,641 boundary records, all 23 original pgx tests, wire/order witnesses and compiler vet/tests. Old and new generated source and translation manifests are byte-identical to their corresponding pinned #322 timing inputs (excluding the benchmark harness driver and its Cargo entries). Timings were not rerun on the integrated compiler.
