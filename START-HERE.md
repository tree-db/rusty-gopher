# Go-to-Rust deterministic compiler v0.13

Actual generated stringset implementation and test:
- generated/stringset/src/ported/internal/stringset/set.rs
- generated/stringset/src/ported/internal/stringset/set_test.rs

Run the emitted crate without Go:

    cd generated/stringset
    cargo test --locked --offline

For exact regeneration from the original module use Go 1.26.3 on Linux amd64,
with the dependencies already cached:

    go mod download golang.org/x/text@v0.34.0
    bash verify-stringset.sh "$(go env GOPATH)/pkg/mod/golang.org/x/text@v0.34.0"

This replay checks the exact upstream source, generated Rust equality,
original tests, and independent behavior under debug and release.
The explicit heap profile for Go append is recorded by the generated crate.
`FEATURES.md` describes supported and excluded language features.
