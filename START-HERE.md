# Go-to-Rust deterministic compiler v0.12

Actual generated x/text source:
- `generated/tag/src/ported/internal/tag/tag.rs`
- `generated/tag/src/ported/internal/tag/tag_test.rs`

Run the generated crate without Go:
    cd generated/tag
    cargo test --locked --offline

Direct replay against the full pinned module:
    go mod download golang.org/x/text@v0.34.0
    bash verify-tag.sh "$(go env GOPATH)/pkg/mod/golang.org/x/text@v0.34.0"

The two unchanged Go tests translate to native Rust tests. A separate benchmark-free oracle compares all four public operations plus Next over 66,818 records. The verifier also checks source hashes, identical repeat generation, and a deliberate case-normalizer mutation.

The compiler, its Go sources, both original example packages, all generated Rust, and verifier scripts are included. Unqualified Go syntax fails closed.
