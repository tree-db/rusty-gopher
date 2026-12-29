# Run the generated Rust

## Start with the original Go defer regression

The unchanged Go compiler regression [issue19710](upstream/go-issue19710/issue19710/issue19710.go)
checks whether deferred map deletions execute before the caller uses the returned map.
Run its [complete native Rust crate](generated/go-issue19710/) without Go:

    cargo run --locked --offline --manifest-path generated/go-issue19710/Cargo.toml

Success is silent. The [static defer replay](docs/qualification/STATIC-DEFER-REPLAY.md)
links the full generated Rust source, pinned Go input and mapping, and
documents the checked cleanup subset. To verify the original input, deterministic
output, both Rust builds, and deliberately broken cleanup:

    bash scripts/verify/verify-static-defer.sh

## Run the original external Go example fixtures

Two unchanged external test files from the Go 1.26.3 toolchain are available
as complete Rust crates. The original Go doc example checks its exact ordered
`Hello, world!` transcript; the Go test-skip fixture checks an empty example
transcript alongside two original unit tests and a subtest:

    cargo test --locked --offline --manifest-path generated/external-go-doc/Cargo.toml
    cargo test --locked --offline --manifest-path generated/external-go-skip/Cargo.toml

[Read the original source and verified replay](docs/qualification/EXTERNAL-EXAMPLES-REPLAY.md)
or run `bash scripts/verify/verify-external-examples.sh` to check deterministic regeneration,
Go-free compilation, the expected-output mutation, and declined cases.

## Multi-package Diff and Txtar

This example translates two unchanged Go 1.26.3
production files and the original Diff test:

- [Diff Rust](generated/diff/src/ported/diff/diff.rs)
- [Txtar Rust](generated/diff/src/ported/txtar/archive.rs)
- [Diff test Rust](generated/diff/src/ported/diff/diff_test.rs)
- [Original Go source and 12 fixture archives](upstream/go-diff/internal/)
- [Full Cargo crate and runtime](generated/diff/)

Build and run only Rust; the fixture bytes are already in the crate:

    cargo test --locked --offline --manifest-path generated/diff/Cargo.toml

For the full Go-to-Rust provenance, deterministic regeneration, and all 12 fixture
visits in both native profiles, run:

    bash scripts/verify/verify-stock-diff.sh

The separately authored [parity replay](oracle/diff-parity/README.md)
compares 2,618 additional Diff and Txtar Parse/Format/alias observations:

    bash scripts/verify/verify-diff-parity.sh

The test opt-in seals a fixture directory; native ambient `txtar.ParseFile`
is not claimed. The standalone Diff production crate needs no fixture mode.

# Earlier standalone TreeDB MVCC example

Actual generated TreeDB MVCC source:
- generated/mvcckey/src/ported/internal/mvcckey/codec.rs
- generated/mvcckey/src/ported/internal/mvcckey/read_batch.rs

The compiler emits both production Go files unchanged as input, one Rust
file per Go file. The compiler's default is to translate package tests too;
the MVCC replay explicitly omits the five upstream Go test/benchmark/fuzz
files from Rust generation and records that in the manifest. They remain in
the kit. Go ran the upstream test suite; Rust was checked by a separate
differential oracle, not by a translation of those Go tests.

    bash scripts/verify/verify-mvcc.sh /path/to/full-pinned-TreeDB-checkout

The verifier pins the Go source SHA256, the Go 1.26.3 amd64 append profile,
deterministic repeat generation, debug and release behavior, and a
wrong-endian mutation. The standalone runnable ZIP includes the Rust
oracle and reference output for self-contained testing without Go.

### Ordered `slices.Sort` example

See [the ordered sort replay](docs/qualification/SLICES-SORT-ORDERED-REPLAY.md) for the
original Go `Ints` and `Strings` wrappers, their generated Rust, and
reproducible tests that run without Go.

## Use two translated libraries in one Cargo project

Select each library with `--package` and give each translation a Cargo package
name. Run from this checkout with a built translator and fresh output paths.

    mkdir -p out
    ./go2rust translate --source upstream/strictjson --package . --crate-name auto --out out/json
    ./go2rust translate --source upstream/go-varint --package . --crate-name auto --out out/varint
    python3 -IB scripts/verify/verify-library-cargo.py ./go2rust

The verifier creates a separate Cargo caller, runs the original tests and
compares both libraries to a native Go client in debug and release.
To also check both generic stack specializations, add `--heap-stack` to
the verifier command. This requires the complete Go 1.26.3 SDK and its
pinned sources on Linux amd64 v1, with empty GOEXPERIMENT and GOFLAGS.
An unavailable heap profile fails that explicit check.

For a short import such as `varint`, use the package name from `out/varint/Cargo.toml`
in the caller’s manifest. For example, choosing `--crate-name my-varint`
instead of `auto` lets a sibling project declare the following dependency.

```toml
[dependencies]
varint = { package = "my-varint", path = "../out/varint" }
```

With `auto`, the
translator uses a readable prefix and the first 128 bits of the SHA-256 digest
of the selected Go import path. Moving the checkout or editing the library
keeps that identity. Supply distinct explicit names when importing two
versions of the same Go path. Use 1–64 lowercase ASCII letters, digits,
hyphens or underscores, starting with a letter. Rust keywords, device names
and reserved Cargo or built-in crate names are unavailable.

This option applies to a selected legacy library or an ordinary
[typed IR library with explicit function exports](docs/ordinary-initialized-library.md).
Commands, resource factories and provider-owned manifests are refused.
Without the option the package remains `go2rust-output`.

Named legacy libraries expose the selected package at `go_package`. For
example, the varint dependency above can be called without knowing any module
hashes.

```rust
fn main() {
    assert_eq!(varint::go_package::g_UvarintSize(128), 2);
}
```

This path includes exported Go declarations that have public Rust bindings
in production. A generic type or constructor with several public bindings
retains each emitted name, such as `__rg_ctor_g_New_int`. Exported methods
on exported types that become free functions keep their emitted names
and take the receiver as their first argument. For example, import
`go_package::_g_scalar_436f756e74_416464 as add` for `Count.Add` on a
named scalar type. In named crates, private fields and inherent methods
are accessible only inside the generated crate. The facade omits private
helpers, test declarations and internal-only specializations. Existing
generated module paths remain available. Generated
parameter types stay the same, so for a Go byte slice such as the input to
`strictjson::go_package::g_Valid` use that dependency’s own
`strictjson::go_slice::Slice::literal(vec![...])`. A changed Go signature can
still require a caller update.
