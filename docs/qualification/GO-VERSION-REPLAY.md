# Go version in Rust

[The Cargo crate](../../generated/go-version/) contains all three Rust
counterparts: the public [implementation](../../generated/go-version/src/ported/go/version/version.rs),
the [original tests](../../generated/go-version/src/ported/go/version/version_test.rs),
and the [real internal/gover dependency](../../generated/go-version/src/ported/internal/gover/gover.rs).
Its manifest records the original hashes and package identities. The
input is the untouched Go 1.26.3 standard-library source, not a copy with
rewritten imports or substituted test code.

Run the three translated original tests with only Rust installed:

    cargo test --offline --locked --manifest-path generated/go-version/Cargo.toml
    cargo test --offline --locked --release --manifest-path generated/go-version/Cargo.toml

With Go 1.26.3 Linux/amd64, Rust, and Python 3 available, run
[bash scripts/verify/verify-go-version.sh](../../scripts/verify/verify-go-version.sh) for qualification. It checks
the source archive, deterministic generation, the exact generated crate,
all 52 original table rows, and 11,448 independent comparison records per
Rust profile. The same original test rejects a wrong suffix-splitting adapter.

The CLI enables this mode only with an explicitly selected stock GOROOT
package and a checked allowlist of reachable original dependencies:

    rusty-gopher translate --source "$(go env GOROOT)/src" --stock-stdlib \
      --package ./go/version --stdlib-dependency internal/gover \
      --append-profile go1.26.3-linux-amd64-v1-heap --out /path/to/new-rust-crate

This does not translate the full standard library or include the
dependency's own tests. They remain covered by the separate
[internal/gover replay](../../scripts/verify/verify-gover-tests.sh).
