# TreeDB's pure-Go JSON scan in Rust

The scanner locates the next quote, backslash, or control byte within
a JSON string. On TreeDB's unchanged source at `22da8809`, the Go build
tag `purego` selects `scan_generic.go` and `scan_scalar.go`, not the
architecture-specific assembly wrappers. Both and the entire original
`scan_test.go` map file to file; the verifier checks source digests and
the selected file list instead of deleting or replacing other source.

All three original unit roots run in Go and in generated Rust debug and
release, including the exhaustive byte/alignment test and the original
seeded differential test. The separate observer compares 16,384 byte
and start-position inputs against the pinned pure-Go build. A scanner mutant fails the unchanged tests.
The original benchmark is visible as unselected in the Rust receipt.
No SIMD, Rust performance, or translated assembly parity is claimed.

The purego heap profile is a new explicit selection mode. It accepts only
`GOFLAGS=-tags=purego` and `CGO_ENABLED=0`, pins the same Go sources
and heap compiler flag, and records all three. The original heap profiles still reject nonempty
`GOFLAGS`; the verifier checks extra compiler flags and cgo-enabled build selection cannot slip
into the purego profile. This companion also supports exact builtin unsigned
`%0Nx` on direct typed `testing.T` numeric diagnostics, reusing the
existing argument-order proof.

Run `./scripts/verify/verify-treedb-jsonsimd.sh [go2rust]` on Go 1.26.3 Linux/amd64
and Rust 1.93.1. Set `JSONSIMD_OUTPUT` to retain full generated Rust
and logs. The Rust replay has no Go executable on its PATH.
