# One checked borrow for a byte field indexed by its own receiver

Base: Rusty Gopher main `a61588e175f3cce2fb29ec57329ffb2deae94239` (#327), tree `b87055a2dda77b1fbb51a8ddbd50ee560231f28f`. In the unchanged pgx `internal/pgio.Reader.Byte`, the old generated scalar read cloned the same receiver header twice, then cloned the byte-slice header, to load one byte. The typed optimization reads the two direct fields under one immutable record borrow and calls the same checked `Slice::get`. Normal `need`, nil faults, visible slice bounds, cursor mutation, aliasing, and short/error paths do not change. There are no runtime changes or PgIO name checks.

The source proof permits only a standalone ordinary return, local declaration or scalar assignment RHS that indexes an exact `[]byte` field using the direct `int` field of the same ordinary receiver. Promoted, captured, addressed or rebound receivers, dynamic indices, indirect/effectful operands, write places and compound assignments keep their old paths. The borrow ends before any cursor write. The regenerated pinned pgx corpus differs only on the single body line for `Reader.Byte`.

## Matched results

One virtual CPU (7; AMD EPYC 9V74), rotated process order after warmup. Pinned Go 1.26.3 Linux amd64-v1 heap profile and Rust 1.93.1 release. Time is p50 ns per reader/batch. The paired column compares new and old Rust within each round; independent per-lane medians need not have the same ratio. All lanes process equal byte views and checksums. Allocation counts are from separate processes.

| Work per reader | Go | Old Rust | New Rust | Paired new time reduction | New Rust wins |
| --- | ---: | ---: | ---: | ---: | ---: |
| 1 byte | 8.221 | 48.415 | 41.172 | 12.5% | 17/18 |
| 16 bytes | 63.335 | 233.111 | 175.207 | 27.7% | 18/18 |
| 128 bytes | 428.945 | 1288.872 | 949.284 | 27.4% | 18/18 |
| 1024 bytes | 3290.265 | 9741.686 | 7164.719 | 26.6% | 16/18 |
| Sticky empty | 283.277 | 303.245 | 314.258 | **−2.5%** | 5/18 |

The sticky-error workload never executes the changed byte load. It was flat in the earlier 18-round capture and flat in a longer, 24-round repeat **using exactly the same final executable files** (Go/old/new 378.325/401.395/407.545 ns p50; paired after/before 1.002, 12/24 faster). No timing claim for sticky error and no sustained regression observed. Successful reads still measure **0/1/1** allocation events per reader (Go/old/new); sticky reads still measure about **2/7/7**. Native Go remains faster. The baseline capture, earlier build and final exact captures have separate compiler fingerprints; the two candidate builds generate byte-identical benchmark sources.

## Replay

```sh
python3 -IB benchmarks/pgio-byte-reads/run.py --before /absolute/before \
  --after /absolute/after --out /new/run --cpu 7 --rounds 18 --scale 0.55
python3 -IB benchmarks/tools/check_paired.py /new/run --app-plan benchmarks/pgio-byte-reads/verification-plan.json
bash verify-receiver-byte-index-read.sh /absolute/before /absolute/after /new/replay
bash verify-jackc-pgx-store.sh /absolute/after
```

For the sticky repeat use the same binaries in `/new/run`, 280,000 timed calls and 1,024 allocation calls per process/row, 24 rotating `sticky-empty` timed rounds, same CPU. The paired function in `benchmarks/tools/paired_processes.py` takes that one-item plan and the existing Go/Rust binaries. Measurements are local wire-reader kernel results, not a PostgreSQL application performance claim.

All **110,593** alias, visible/hidden-band, nil, negative/extreme, actual alias mutation and out-of-bounds observations are exactly equal in Go and Go-free old/new Rust debug/release. Rebound, other-receiver, dynamic index, store and compound expressions keep identical old/new emission; a valid-Go effectful index is refused before output with the same diagnostic. The unchanged upstream verification passes all 23 original tests and 4,096 wire/read plus 61 staged-order rows per profile. Root `go vet .` and `go test .` pass.
