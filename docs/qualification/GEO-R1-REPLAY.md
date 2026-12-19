# Go geometry real intervals in Rust

[Complete generated Rust crate](../../generated/geo-r1/) from the original
[golang/geo/r1 directory](https://github.com/golang/geo/tree/b8a198b3c3177c46fe561c0de25393107c3e0124/r1).
All three Go files map to deterministic Rust files:

- [Package documentation counterpart](../../generated/geo-r1/src/ported/r1/doc.rs)
- [Public interval operations](../../generated/geo-r1/src/ported/r1/interval.rs)
- [Unchanged Go tests translated to native Rust](../../generated/geo-r1/src/ported/r1/interval_test.rs)

The package implements closed real intervals: containment, intersection,
union, expansion, approximate equality and directed Hausdorff distance.
The exact Go module/source, license and hashes are [here](../../upstream/geo-r1/).

Run without Go, network or third-party crates:

    cargo test --offline --locked --manifest-path generated/geo-r1/Cargo.toml
    cargo test --offline --locked --release --manifest-path generated/geo-r1/Cargo.toml

For independent differential checks, use stock Go 1.26.3 Linux/amd64,
Rust and Python 3 and run from the compiler checkout:

    bash scripts/verify/verify-r1.sh
    bash scripts/verify/verify-float-math.sh
    bash scripts/verify/verify-float-order.sh

Both original files and the original test file are verified against
pinned hashes before translation. The complete generated crate is
compared byte for byte against a repeat generation and the checked-in
snapshot. Every public interval operation runs on 4,420 deterministic
Go/Rust case rows per native profile. Non-NaN results are compared as
binary64 bits and returned strings as exact bytes; NaN payloads are not
part of the profile. Two deliberate changes to emitted production Rust
must fail existing original tests, and the replay checks the resulting
Stringer and Boolean failure diagnostics. Valid Go using an effectful
package initializer or an arbitrary Stringer callback is explicitly
rejected rather than rewritten.

The nested test record, constant record initializer and scoped String
diagnostic are generic compiler features, not r1-specific exceptions.
Go's potentially trapping operands are not freely sequenced around
ordinary calls. The math adapter explicitly rejects ambiguous sibling
orders, including ones inside a single argument. The order replay checks
five real invocation forms and three accepted, sequenced controls.
No throughput claim is made.
