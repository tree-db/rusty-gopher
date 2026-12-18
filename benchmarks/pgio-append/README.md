# Measuring a short byte append

This harness measures unchanged pgx `internal/pgio` Go functions and the Rust
the two named compiler binaries generate from the **same** files. It is a
serializer benchmark, not a database, PostgreSQL client, or SQL benchmark.

Each timed operation appends one or 16 varying uint16, uint32 or uint64 words
to a fresh view of either (a) the same already allocated destination buffer,
with enough room for the full batch, or (b) a zero-capacity slice that must
grow. Every lane observes a byte at a changing offset and the final length
and capacity; checksums must agree. Setup and process startup are outside
the timer. The benchmark includes the ordinary public-call/loop and result
consumption costs. The capacity-zero tests include all allocation/copying of
the growing destination. All lanes are pinned to one allowed CPU. The first
round per case is discarded; subsequent rounds permute all six lane orders.
Median times are descriptive, not a machine-independent threshold.

From two checkouts (Go 1.26.3 linux/amd64 and Rust/Cargo 1.93.1):
```sh
(cd /path/to/before && CGO_ENABLED=0 go build -p 1 -buildvcs=false -trimpath -o /tmp/g2r-before .)
(cd /path/to/after && CGO_ENABLED=0 go build -p 1 -buildvcs=false -trimpath -o /tmp/g2r-after .)
python3 benchmarks/pgio-append/run.py --before /tmp/g2r-before --after /tmp/g2r-after \
  --rounds 7 --calls 1000000 --check-spare --out /tmp/pgio-fresh
```
The output directory must not already exist. It retains the native executables,
full generated sources/drivers, environment, compiler binary hashes, raw rows
and medians. Timing and allocation measurements are separate. The Rust
counting executable counts global alloc, alloc_zeroed and realloc requests;
Go uses the change in runtime.MemStats.Mallocs. Neither measures bytes,
live objects or peak memory. The useful comparison is before/after within
each runtime. `--check-spare` rejects **any** nonzero candidate allocation
count in a preallocated case; it makes no speed claim.

All compilers use the same isolated, hash-verified snapshot.

The allocated source Vec used to be staged *even with available capacity*.
Short lists of 1–16 explicit byte operands now go into a bounded stack array.
The measured patch also inlines the spare-capacity path and thin wrappers;
the table measures the combination, not the stack buffer in isolation.
The receiver and operands still evaluate first; the Go slice keeps its
actual shared backing store, checked length and pinned Go growth policy.
This recorded pgx patch did not optimize string/slice spreads, non-byte
elements or wider lists. A later pass also stages a single builtin `int`
without a heap allocation; no other integer type or element count changed. A growing Go slice still allocates. `./verify-fixed-byte-append.sh`
checks observable aliasing/panic timing and a deliberately incorrect early
write; `./verify-jackc-pgx-store.sh` checks the 23 original pgx tests and wire
traces. Allocation elimination is not Go speed parity.

## Recorded paired run (base #131)

Seven measured rounds, one pinned Xeon Platinum 8573C core, one million calls
per timed case; timings below are median nanoseconds **per batch**. For 16
uint64 writes to a destination with 128 bytes already available:

| uint64 workload | Go | Generated before | Generated after | Rust allocation events before → after |
|---|---:|---:|---:|---:|
| One write, spare capacity | 6.57 | 51.07 | 46.76 | 1 → 0 |
| One write, must grow | 35.09 | 118.30 | 102.72 | 3 → 2 |
| 16 writes, spare capacity | 53.37 | 543.34 | 493.77 | 16 → 0 |
| 16 writes, must grow | 349.00 | 932.38 | 919.43 | 26 → 10 |

The 16-write, spare-capacity case took 9% less time. When the uint64
destination had to grow, the 1.4% time difference is too small to call a
speed win from this run. All six preallocated width/batch cases eliminated
the temporary allocations. The remaining gap to Go is significant. See
[all 12 cases](recorded/summary.csv), [per-process measurements](recorded/raw.csv)
and [toolchain/CPU/compiler hashes](recorded/environment.json). The [previous
run on base #130](recorded/base130/summary.csv) is retained separately.
The new base did not change the generated pgx production crate in either lane.
