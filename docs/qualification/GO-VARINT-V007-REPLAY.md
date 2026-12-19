# Go-varint v0.0.7: unit tests and fixed-count benchmark workloads

Rusty Gopher translates both [unchanged upstream Go files](../../upstream/go-varint-v007/), pinned to
[`8c8129a`](https://github.com/multiformats/go-varint/tree/8c8129accb08fc978bb276c81d568c41eafdd48f). It keeps the nine original unit tests and two original benchmark bodies in the same
[generated Rust test file](../../generated/go-varint-v007/src/ported/varint_test.rs).
The [complete standalone crate](../../generated/go-varint-v007/) includes the
[translated decoder](../../generated/go-varint-v007/src/ported/varint.rs), runtime,
file manifest and [benchmark receipt](../../generated/go-varint-v007/go2rust-benchmark-replay.json).

Run it with Cargo; these commands do not need Go or the upstream Go files:

    cargo test --offline --locked --lib --manifest-path generated/go-varint-v007/Cargo.toml
    cargo test --offline --locked --lib --manifest-path generated/go-varint-v007/Cargo.toml -- --ignored

The first command runs nine unit tests and skips the two benchmark workloads.
The second runs the two workloads, each with `B.N` fixed at seven. Add
`--release` before `--` to switch profiles. To translate from the original files
with a different positive loop count:

    go build -o /tmp/go2rust .
    /tmp/go2rust translate --source upstream/go-varint-v007 --package . \
      --tests include --bench-replay 7 --postprocess none \
      --append-profile go1.26.3-linux-amd64-v1-heap --out /tmp/go-varint-v007-rust

Use a new output directory. The optional switch applies to standard
`BenchmarkX(*testing.B)` functions in selected same-package test files or
the existing separately typed external test graph. External benchmarks do
not extend library exports or add test-augmented imports. The tool
requires direct read-only `B.N`, standalone `ResetTimer()`, and single-string
`Fatal`; other uses of the benchmark handle stop translation. Without explicit
opt-in, the compiler names the benchmark roots and refuses instead of dropping
them. A file with both kinds of roots cannot be selected via `--tests unit`.
For a unit-only run of this unchanged mixed file, use the separate
[`--tests unit-examples` mode](UNIT-EXAMPLES-REPLAY.md).
The benchmark receipt records the fixed count, original names and Rust harness names,
and the number of source `ResetTimer` markers, not a count of executed timer calls.

`ResetTimer()` contributes no runtime action in this correctness replay. This
is **not** Go's benchmark runner: no timing or allocation metrics, calibration,
warmup, `B.Loop`, parallel/subbenchmark support, or performance parity.

    bash scripts/verify/verify-benchmark-replay.sh

The verifier checks original hashes, identical repeat generation and unchanged
v0.0.6 output, Go's nine unit tests and its two `-benchtime=7x` runs, both
Go-free Rust profiles, exact seven-iteration loop traces, a failure mutation
that must stop at the first round, and 8,196 independent decoder/byte-reader
comparisons per Rust profile. It also checks diagnostic bytes including invalid
UTF-8, and that unsupported benchmark options or handle uses fail without
publishing a partial output directory.
