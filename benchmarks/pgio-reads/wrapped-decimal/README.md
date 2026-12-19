# Wrap errors: write builtin decimals directly into the byte buffer

This is the narrow wrapping-only successor to the source-held
[broader decimal experiment](../direct-decimal/README.md), not a replay or
reuse of its numbers. Only stock production bare %d operands in typed
fmt.Errorf wrapping calls use the direct byte-buffer write. Plain
Sprintf, unwrapped errors, tests, stdout, renderer, and ABI are unchanged.

Exact matched comparison: pinned pgx pgio fixture e2af963, Go 1.26.3
Linux/amd64-v1, Rust 1.93.1. Before compiler is local source 18aa51ed
(tree 0647affc); after compiler is 51e847d3 (tree a97fa2be). Full compiler
digests, fixture manifest and CPU are in environment.json.

| Workload (per call) | Go ns | Before Rust ns | After Rust ns | Median paired after/before [IQR] | After faster |
|---|---:|---:|---:|---:|---:|
| u16-1 | 8.211 | 35.790 | 35.184 | 0.992 [0.868, 1.055] | 6/12 |
| u32-1 | 8.550 | 35.701 | 35.686 | 1.054 [0.960, 1.128] | 5/12 |
| u64-1 | 7.680 | 34.574 | 34.710 | 1.035 [0.959, 1.065] | 4/12 |
| u64-16 | 73.934 | 226.515 | 218.159 | 0.954 [0.915, 0.998] | 9/12 |
| u64-128 | 490.276 | 1491.378 | 1494.149 | 0.960 [0.952, 1.001] | 9/12 |
| short | 316.198 | 250.917 | 224.357 | 0.887 [0.861, 0.936] | 11/12 |

The truncated decode is 11.3% lower by paired median, faster in 11/12
rounds. Separate allocation arms measured 2.003 / 10.001 / 7.001 events
per truncated call in Go / before Rust / after Rust: exactly three
allocation events removed. Success cases allocate 0 / 1 / 1; their
paired time variation is shown without claiming a successful-read speed
change. This is a local wire-level benchmark, not end-to-end Postgres.

One pinned CPU, twelve counterbalanced time rounds (all six lane orders
twice), three separate instrumented allocation rounds, and a discarded
warmup. The 270 raw rows and their checksums are retained. Only Go
benchmark executable -trimpath was omitted from the frozen driver,
because the original flag would rebuild 26 stock packages here. Same heap
profile, fixture, timer, input and control work. The measured Rust
production outputs match the native correctness outputs byte-for-byte
after removing exactly the dedicated benchmark entrypoint and feature
suffix. No comparison to previous-run absolutes is needed.

All 23 original pgx tests passed in stock Go and both Go-free generated
Rust builds in debug and release. The 71 exact independent wrapped oracle
rows include raw bytes, argument order trace 123, and 50,000-link shared
chain on a 512 KiB Rust stack. Exactly five signed/unsigned extrema and
cause-identity rows also byte-match Go in all four native Rust arms. The
qualification is the focused wrapped parity oracle, not the broader
unrelated negative/mutation suite. Full production and selected test
emission changes only six proven decimal expressions in read.rs; pgio
runtime, tests, write.rs and manifest stay byte-identical. The wrapped
proof changes one emission, and the extrema proof two.

Eight adjacent full emitted crates are byte-identical before/after under
the same raw profile (DAG, diff, cmerge, slicereader, slicewriter, smetrics,
x/image fixed, and Go by Example Errors). This emission-only check does
not claim the adjacent native tests were rerun or regenerate any
rustfmt-fix golden.

Exact pinned compiler source builders use Go 1.26.3 Linux/amd64-v1,
GOENV=off, GOWORK=off, GOTOOLCHAIN=local, empty GOFLAGS/GOEXPERIMENT,
CGO_ENABLED=0, and go build -p 1 -trimpath -buildvcs=false. Run the
paired captured protocol with a fresh output:

    python3 -I benchmarks/pgio-reads/wrapped-decimal/replay.py       --before /path/to/before --after /path/to/after --out /fresh/results       --cpu 0 --rounds 12 --scale 1.0

The runner verifies the exact frozen input/driver hashes and applies the
one described Go-build flag change in a private copy. The broader
repository verifiers verify-jackc-pgx-store.sh and verify-wrapped-errors.sh
can be run with the new compiler; the additional typed extrema fixture
and Rust counterpart are under correctness/.
