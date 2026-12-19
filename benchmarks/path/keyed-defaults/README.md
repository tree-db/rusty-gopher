# Keyed record defaults: actual Path benchmark

The emitter no longer constructs and discards an explicit string field's default for eligible named records. It still evaluates explicit fields in Go source order and defaults only genuinely omitted fields. This is a typed generic rule, not a special case for Path.

One repeatable result: across 36 original clean-path allocation cases, the emitted Rust removes exactly one allocation per call. At 100 calls each, native Go allocates 0, old emitted Rust 8,000, and new emitted Rust 4,400. This does not bring Rust to Go parity. The official Go allocation test passes in Go; the native original Rust semantic selection still explicitly omits it because its Go runtime import is unsupported.

## Same-run comparisons

Go 1.26.3, Rust 1.93.1 optimized, Linux/amd64 on one pinned CPU with 18 balanced matched blocks. Time and allocations use distinct Rust executables. Medians are nanoseconds per call; paired ratio is computed within blocks, not from table medians.

| Frozen workload | Native Go | Old Rust | New Rust | New/old paired | New wins |
|---|---:|---:|---:|---:|---:|
| Canonical clean paths | 19.86 | 115.15 | 101.01 | 0.860 | 16/18 |
| Original dirty inputs | 56.53 | 202.13 | 183.51 | 0.850 | 12/18 |
| Long clean paths | 508.03 | 3272.31 | 3255.35 | 0.964 | 12/18 |
| Mixed malformed inputs | 113.44 | 366.47 | 368.74 | 0.990 | 11/18 |
| Empty and short zero-width cases | 16.43 | 84.77 | 64.10 | 0.775 | 17/18 |

Long and malformed timing changes were unclear; only the allocation reduction was consistent there. The benchmark measures the Path library, not TreeDB or overall compiler performance. The complete generated Path production crate is tracked under generated/go-stock-path. The two measured crates differ in one line; the original examples and selected semantic units have the identical one-line change. The emitted DAG archive has one related changed constructor but was not timed.

The unchanged Go Path suite passed all 17 original semantic/allocation tests and examples; Rust passed all 16 selected original semantic tests and examples at optimization levels 0 and 3, as well as the independently selected eight example-only cases at both levels. All three executables matched 8,270 independently frozen Path outputs. The DAG parser passed the four original units and 597 frozen Go observations in each native profile. Ordered-construction controls verify reverse key order, nil/zero defaults, shared slice writes, Unicode field mappings, panic ordering, and unchanged fallback output in both supported ABIs.

## Reproduce from a GitHub checkout

The historical timings are not rewritten during replay. Use a checkout containing full history, Go 1.26.3, Rust 1.93.1, Python 3 and a native linker. The last command also needs Linux CPU affinity index 7. From the repository root:

    bench=benchmarks/path/keyed-defaults
    scratch=$(mktemp -d)
    (cd "$bench" && sha256sum -c SHA256SUMS)
    python3 -I "$bench/audit-paired.py" "$bench"
    python3 -I "$bench/materialize-path.py" --repo . --out "$scratch/source"
    bash "$bench/replay.sh" . "$scratch/new-run"

The source materializer reads the pinned baseline and current tracked Rust directly from Git and verifies both full source sets against their actual emitted file hashes. The Go driver builds against Go's original Path from the pinned toolchain, with its source hashes checked. The offline audit independently recomputes all expected answer checksums and 270 wall/CPU plus 30 allocation records, and checks the 36 allocation rows for every lane. To replay the targeted emitter controls with exact compiler executables:

    bash "$bench/verify-keyed-ordered.sh" BEFORE AFTER "$bench/controls" "$scratch/controls" "$(rustc --print sysroot)/bin/rustc"

There is no timing gate and this does not claim native Rust coverage of the allocator test.
