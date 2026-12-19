# Go by Example: Testing and Benchmarking

This directory contains the complete, unedited Rust crate that Rusty Gopher
emitted for the unchanged
[Go by Example lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/testing-and-benchmarking/main_test.go).
The direct file counterpart is
[`generated/src/ported/main_test.rs`](generated/src/ported/main_test.rs).
The generated library root exposes the selected package only under
`cfg(test)`. No Go or Rust entry point was invented. The original benchmark
was recognized and excluded, not transpiled or run.

`generated/` is native Cargo source, not a hand-written port or a ZIP.
The two emissions compared byte-for-byte. To run the archived crate without
Go or the upstream tree:

```sh
sha256sum -c SHA256SUMS
CARGO_TARGET_DIR=/tmp/gobyexample-testing-target cargo test --offline --locked --lib --manifest-path generated/Cargo.toml
CARGO_TARGET_DIR=/tmp/gobyexample-testing-target cargo test --offline --locked --release --lib --manifest-path generated/Cargo.toml
```

[Qualification metadata](qualification.json) records the input identities,
exact compiler source and binary, and invocation. These archived files
were generated and replayed on the independent #187-based candidate
(baseline `60c345e`), not on the later Arrays composition. This is the corpus's
**default unprofiled Go configuration**, with explicit
`--tests unit-examples --postprocess none`. In particular, Rustfmt/Cargo fix
did not rewrite the output. [The repo verifier](../../../verify-test-only-command.sh)
can reproduce the tests from the pinned original Go file.

The [Go oracle](receipts/go-oracle.txt) and Go-free Rust
[debug](receipts/rust-debug.txt) and [release](receipts/rust-release.txt)
receipts show both original roots passing. Reversing only the generated
`IntMin` comparison made both roots and all five named table cases fail
([debug](receipts/mutant-debug.txt), [release](receipts/mutant-release.txt)).
The [refusal receipt](receipts/refusals.json) records seven diagnostic exit
codes and confirms none created a destination. A synthetic ordinary
command still emitted and ran as a Rust executable. Temporary path and
panic thread identifiers in the receipts were normalized; outcome text
was retained.

Lesson source © Mark McGranaghan and contributors. The Rust leaf adapts
that lesson under the upstream
[Creative Commons Attribution 3.0 Unported license](https://github.com/mmcgrana/gobyexample#license).
