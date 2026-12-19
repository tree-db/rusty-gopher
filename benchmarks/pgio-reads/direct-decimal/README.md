# Production decimal formatting in the existing byte buffer

**Measured experiment only.** This receipt does not change the compiler or
replace any generated golden. The exact unmerged candidate change is
[candidate.patch](candidate.patch); apply it to the stated baseline to
rebuild the measured implementation. We withheld the broad candidate:
DAG, slicereader and slicewriter require the existing canonical
rustfmt-fix workflow, but that pinned rustfmt binary was unavailable on
this runner. Raw emission is not a substitute for those goldens.
See the [census](golden-census.json) for exact file effects and scopes.
A future wrapping-only variant was not built or timed here.

Exact matched comparison, pinned pgx pgio fixture e2af963 and Go 1.26.3 /
Rust 1.93.1. Before compiler is local source c1b3a7f7 (tree 38d9e70e);
after is f6bb11bf (tree 410c2b91). Compiler SHA-256, CPU and source
manifest are in environment.json. No historical measurement is a baseline.

| Workload (per call) | Go ns | Before Rust ns | After Rust ns | Median paired after/before [IQR] | After faster |
|---|---:|---:|---:|---:|---:|
| u16-1 | 8.712 | 35.722 | 36.834 | 1.032 [1.017, 1.059] | 2/12 |
| u32-1 | 8.288 | 36.421 | 34.504 | 0.967 [0.821, 1.004] | 9/12 |
| u64-1 | 8.269 | 35.701 | 34.811 | 0.978 [0.899, 1.059] | 7/12 |
| u64-16 | 73.459 | 235.877 | 233.489 | 0.986 [0.956, 1.010] | 6/12 |
| u64-128 | 516.451 | 1618.225 | 1629.847 | 1.069 [0.928, 1.093] | 5/12 |
| short | 319.201 | 266.386 | 241.121 | 0.908 [0.896, 0.952] | 10/12 |

The targeted truncated decode is about 9% lower by paired median,
faster in 10/12 rounds, and removes exactly three allocation events per
call. Separate allocation arms measured 2.003 / 10.001 / 7.001 events per
truncated call in Go / before Rust / after Rust. Successful reads still
allocate 0 / 1 / 1 events. The unmodified-success-path controls vary:
the single 16-bit control was about 3% slower by paired median (10/12
rounds), and batches of 128 spread around parity. There is no general
successful-read win or end-to-end PostgreSQL performance claim.

Twelve counterbalanced time rounds on one pinned core, three separate
allocation rounds, one discarded warmup per lane/mode. Raw checksums
match and all 270 measurements are retained. The only harness derivative
omits Go executable -trimpath to avoid rebuilding 26 standard packages;
the same source, heap profile, compiler toolchain, allocation
instrumentation, case data and order apply to all comparisons. All
measured Rust endpoint source bytes match the correctness endpoint
except for the inserted benchmark entrypoint and allocator feature.

All 23 original pgx tests and all 9 original x/image/math/fixed tests
passed in actual Go and both Go-free Rust debug/release pairs. The
wrapped-error oracle produced 71 exact rows in all five arms including
raw bytes, single-evaluation trace 123, and shared 50,000-link chain
with a 512 KiB Rust stack. Independent signed/unsigned ranges, extrema,
raw error text and identity add five exact rows. This was the scoped
wrapped oracle, not a rerun of the broad negative/mutation suite.
New pgx generated production and complete tests only differ in read.rs
(17 one-for-one byte writes) and x/image production/full test crates
only differ in fixed.rs (four one-for-one byte writes). The fixed case
was validated for correctness here, not timed.

Build both compiler sources with Go 1.26.3 linux/amd64-v1, GOENV=off,
GOWORK=off, GOTOOLCHAIN=local, empty GOFLAGS/GOEXPERIMENT and
CGO_ENABLED=0, using go build -p 1 -trimpath -buildvcs=false. Run the
stored paired harness with a new output directory:

    python3 -I benchmarks/pgio-reads/direct-decimal/replay.py       --before /path/to/before --after /path/to/after --out /fresh/results       --cpu 0 --rounds 12 --scale 1.0

The replay verifies exact harness bytes and applies only the described
Go-build derivative in a private copy. Existing repository verifiers
verify-jackc-pgx-store.sh, verify-wrapped-errors.sh and
verify-ximage-fixed-tests.sh supply the broader independent checks;
the additional extrema fixture is included in correctness/.
