# Deterministic Go-to-Rust compiler v0.14

Actual generated TreeDB MVCC source:
- generated/mvcckey/src/ported/internal/mvcckey/codec.rs
- generated/mvcckey/src/ported/internal/mvcckey/read_batch.rs

The compiler emits both production Go files unchanged as input, one Rust
file per Go file. The compiler's default is to translate package tests too;
the MVCC replay explicitly omits the five upstream Go test/benchmark/fuzz
files from Rust generation and records that in the manifest. They remain in
the kit. Go ran the upstream test suite; Rust was checked by a separate
differential oracle, not by a translation of those Go tests.

    bash verify-mvcc.sh /path/to/full-pinned-TreeDB-checkout

The verifier pins the Go source SHA256, the Go 1.26.3 amd64 append profile,
deterministic repeat generation, debug and release behavior, and a
wrong-endian mutation. The standalone runnable ZIP includes the Rust
oracle and reference output for self-contained testing without Go.
