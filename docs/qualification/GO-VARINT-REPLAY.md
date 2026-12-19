# Multiformats unsigned varints in Rust

The [standalone Cargo crate](../../generated/go-varint/) has the complete original
[implementation](../../generated/go-varint/src/ported/varint.rs) and
[translated original tests](../../generated/go-varint/src/ported/varint_test.rs).
The inputs are the untouched [multiformats/go-varint v0.0.6](https://github.com/multiformats/go-varint/tree/v0.0.6)
[files and license](../../upstream/go-varint/), pinned at commit
a3ded45ab16ca9f2f2a516e68053ffa7ebd9bb0e. No FFI or Go process is needed for
the emitted crate.

Run the seven original tests with only Rust installed:

    cargo test --offline --locked --manifest-path generated/go-varint/Cargo.toml
    cargo test --offline --locked --release --manifest-path generated/go-varint/Cargo.toml

With pinned Go 1.26.3 Linux/amd64, Rust, Python 3 and git installed, run:

    bash scripts/verify/verify-go-varint.sh

The verifier checks source hashes, deterministic generation and the committed
output; runs the unchanged Go tests and their native Rust equivalents; then
compares 8,196 independent byte-level observations per profile. The original
nonminimal input test must catch a deliberately wrong emitted decoder. An
allocation check reports zero per warmed single-byte read on both runtimes;
it does not benchmark throughput.

New general compiler capabilities are integer bit length and unsigned varint
operations, plus a closed io.ByteReader interface for concrete
bytes.Reader and bytes.Buffer values. It preserves shared stream position,
backing-slice aliasing, EOF/overflow identity and nil distinction.
Writes or Writer coercions in a graph using bytes.NewBuffer are refused
rather than silently losing alias effects. See the [feature map](../../FEATURES.md).

The code and replay are independent of the coverage merger, DAG, Diff and
Txtar patches.
