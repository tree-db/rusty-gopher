# Jaro's local mark arrays

The two lists of match flags in [unchanged sMetrics Jaro](../../upstream/smetrics-39c47d93/jaro.go)
are private to one call. The general Go slice representation allows sharing its backing
store, but these two slices never share it. The compiler proves that property
and uses a plain owned Rust vector instead. This changes neither the string
representation nor the matching algorithm.

| Input pair | Go ns/call | Rust before | Rust after | Rust allocations before → after |
|---|---:|---:|---:|---:|
| 16 ASCII bytes, partial matches | 402 | 981 | 526 | 4 → 2 |
| 128 ASCII bytes, partial matches | 11,695 | 39,140 | 15,361 | 4 → 2 |
| 128 bytes, no matches | 33,056 | 143,939 | 87,707 | 4 → 2 |
| Empty, returns before allocation | 6.0 | 7.8 | 8.2 | 0 → 0 |
| 128 bytes, including malformed UTF-8 | 15,302 | 46,482 | 20,058 | 4 → 2 |

On the 128-byte partial-match workload this cuts elapsed time by 61%;
the generated code still takes 1.31× as long as Go. Empty strings do not use
this optimization. Counts are Go mallocs / Rust allocator events (alloc, alloc_zeroed,
and realloc); native Go uses two on all four nonempty workloads.

**Exactly what is eligible:** a non-generic production function, no closures,
go statements or defers; a new local declared by `m := make([]bool, len(s))`
with a plain local string; every use of that particular variable must be a
read indexed by a plain local int in a boolean guard, or a similarly indexed
assignment of a constant boolean. Handles use Go type/object identity, not
variable names. If an alias is created, a header escapes or changes, or
any unproved use is seen, the whole variable keeps the shared Go slice.
Fixed-length Rust bounds checks remain; nothing suppresses an out-of-bounds panic.

**Reproduce.** Build the base and candidate go2rust binaries at distinct
paths. From the repository root, with Go 1.26.3/linux-amd64 and Rust 1.93.1:

```sh
python3 -IB benchmarks/jaro-marks/run.py --before /absolute/base-go2rust \
  --after /absolute/candidate-go2rust --out /new/results --rounds 12
./verify-local-bool-marks.sh /absolute/candidate-go2rust
```

The shared benchmark runner freezes and verifies the same upstream Go files
once, builds native Go and both Rust crates, then compares 256 prebuilt input
pairs per workload. It checks float-bit sums, not just elapsed time. Native Go
uses the pinned heap-allocation profile. The [recorded results](recorded/)
include all 225 measurements: three implementations, five cases, twelve
time rounds on one CPU plus three separate allocation rounds. Final compiler
cleanup moved its assignment emitter into a helper after timing;
the regenerated complete benchmark crate, including driver and metadata,
was byte-identical to the timed crate. No timing threshold gates admission.

The unchanged sMetrics package's seven original tests, 4,096 all-API
differential rows per debug/release profile and the existing rejection and
mutant checks passed. The new semantic replay adds 248 rows per profile
covering early returns, read/write panics, and a shared-slice alias control.
