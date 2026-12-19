# Standalone run-length codec: verified on the unchanged compiler

The unchanged `github.com/kirkegaard/go-rle/pkg/rle` package is pinned to
`a429ae7b`. Both canonical source files map to their readable Rust
counterparts, and both original tests execute in native Go and Go-free Rust
debug/release. The comparison adds 3,072 independent encoded/decoded inputs,
including raw bytes, non-ASCII, large runs, and malformed or overflowing
decimal count fields. A deliberately disabled decoder fails the original test.

This reproduces the pinned codec as written. It does not claim arbitrary
binary round-trip support: the codec casts each non-count byte to a Go
string/rune and its textual run format is ambiguous for digit values. No
change to the compiler, package, or test source, and no performance claim.
Run `./scripts/verify/verify-go-rle-package.sh` with Go 1.26.3 and Rust 1.93.1.
