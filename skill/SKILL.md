---
name: go-rust-transpile
description: Translate supported local Go modules into native Rust source and tests, then validate emitted Cargo builds against stock Go.
---

Run the bundled transpiler first. Preserve one emitted Rust counterpart for
each selected Go source and test. Keep the nonselected and unsupported file
census across the intended Go build matrix. Retain the exact emitted Rust,
original Go fixtures, generated tests, and command receipts.

For each language extension, first add a valid independent Go fixture and
oracle. Emit, build and run unedited generated Rust in debug and release, run
and identify the emitted tests, and require an intentional Go test change to
flow through to the Rust outcome. On unsupported semantics, fail explicitly;
do not substitute a handwritten port or a stub and call it emitted coverage.
Use compile and receipt claims separately from behavior claims. TreeDB or
another large repository is a held-out stress case, not a special lowering.
Use the default rustfmt/compiler cleanup on generated files. Keep its receipt;
do not treat clean formatting, compiler linting, or automatic fixes as proof
of parity. Run verify.sh for independent Go/Rust behavior and test evidence.
Read FEATURES.md for the tested scope. Start with --package ./path relative
to the Go module. Run the package-specific verifier where present, then
verify-map.sh and verify-pointer.sh for aliasing and sequencing controls.
If selected source has benchmark roots, do not silently drop them or present
workload verification as a performance comparison. For the supported subset,
use `--bench-replay N --tests include --package PATH` to fix positive `B.N`,
keep the benchmark receipt, and run ordinary and ignored Cargo tests separately.
Unsupportable timing/allocator/subbenchmark semantics remain blocked in this
mode. For a deliberate unit-and-example run use `--tests unit-examples
--package PATH`. Keep `go2rust-test-selection.json`: it identifies each omitted
benchmark and fuzz target (including seed runs). Keep all original Go files.
Report unit-and-example coverage separately from full test-included coverage.
See UNIT-EXAMPLES-REPLAY.md and GO-VARINT-V007-REPLAY.md for replays.

See the bundle README and verify.sh for the executable workflow.
