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

## Separate experiment: compare two string bytes without temporary handles

This follow-up starts **after** the owned-mark-array change above. In
`a[i] == b[j]` and `a[i] != b[j]` the Go result needs two bytes, not two
owned strings. If both hosts and both indexes are ordinary local variables
with the proven plain storage lowering, borrow the string receivers. The
established index conversion and bounds checks run unchanged, in the same
order. Computed indexes, pointer slots, tests, and nonpaired byte reads keep
their existing paths. Only Jaro and Jaro-Winkler changed among the checked-in
generated sMetrics source files.

The [second receipt](paired-byte-reads/) uses the same harness and input grid
on another run. Compare lanes **within** this receipt, not across runs:

| Workload | Go ns | Owned marks, before ns | After ns | Median paired after / before |
|---|---:|---:|---:|---:|
| 16-byte partial | 600 | 851 | 530 | 0.620 |
| 128-byte partial | 11,088 | 13,939 | 11,364 | 0.847 |
| No matches | 18,860 | 51,019 | 27,262 | 0.532 |
| Empty (control) | 3.9 | 8.2 | 7.6 | 0.975 |
| Invalid UTF-8 | 13,945 | 19,236 | 16,371 | 0.860 |

Each nonempty case improved in at least 11 of 12 rounds. Empty was faster
in six of twelve; it is not a win. No allocation counts changed. The
new Go/Rust oracle (`./verify-compared-string-bytes.sh`) checks 2,048
input/index/short-circuit rows per profile, including malformed strings,
both bounds panics, local rebinding and fallback forms. The original
7 sMetrics tests, 4,096 all-API differential rows/profile and both
existing string storage layouts passed. This measures Jaro, not a general
speedup for Go strings.


## Matched current baseline, including public Jaro–Winkler

Run the exact current compiler alone to pair native Go with generated Rust
and distinguish remaining algorithm work from the extra threshold/prefix
path. This adds **no optimization**. The five original Jaro workloads
and source pin are unchanged. Five additional cases call the unchanged
public JaroWinkler over those same 256 prepared input pairs: high threshold,
threshold exactly equal to each pair's Jaro score, actual prefix boost on
128-byte ASCII and malformed bytes, and no-match early return. Preparation
checks that intended boost paths change at least one score and that
early paths change none. An ordered fold of all 256 exact float bit patterns
is added to the timed-call checksum for Winkler and must match across
languages in every process. That preflight is outside both measured phases.

```sh
python3 -IB benchmarks/jaro-marks/run.py --compiler /path/to/current-go2rust \
  --cpu 2 --rounds 18 --out /new/matched-receipt
python3 -IB benchmarks/tools/check_paired.py --app-plan benchmarks/jaro-marks/matched-plan.json \
  /new/matched-receipt
```

Choose an available exclusive CPU; lane launch order alternates Go/Rust
per round. Separate allocation passes and all raw per-process times, calls,
and checksums are retained. To compare two compiler versions on this
same plan, supply `--before` and `--after` with `--extended` in place of
`--compiler` (three lanes). Existing two-compiler commands without that
flag still run only the five Jaro cases. Compare lanes within this run,
not historical native Go and Rust numbers across machines.
