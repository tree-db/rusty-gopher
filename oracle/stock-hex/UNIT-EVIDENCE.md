# Stock Hex unit and buffered I/O evidence

The three new snapshots are complete, unformatted outputs of the deterministic
compiler, not hand-written Rust or code excerpts:

- [Stock Hex internal units](../../generated/go-stock-hex-units): both original
  Hex input files and all 12 original unit roots. All 12 pass in Go and in
  Go-free Rust debug and release. The newly covered TestEncoderDecoder catches
  both an incorrect CopyBuffer window and a changed production encoder.
- [Plain buffered CopyBuffer](../../generated/go-copybuffer): compares
  [63 byte-exact output records](../copybuffer/qualified.rows) against Go in each
  Rust profile and covers nine atomic refusals. Direct optional WriterTo or
  ReaderFrom dispatch is not implemented. An explicit one-field Go interface
  wrapper really masks that optional method and is supported.
- [Live buffer diagnostics](../../generated/go-test-buffer-list): TestLive
  passes; TestRaw and TestList intentionally report a failure in order to check
  the actual raw and numeric diagnostic bytes. Run the named verifier, not an
  unfiltered pass-only test of those two intentional-failure controls.

The pinned inputs are stock [Go 1.26.3 encoding/hex](https://github.com/golang/go/tree/go1.26.3/src/encoding/hex);
see [source hashes](SHA256SUMS) and the [Go license](../../licenses/go-1.26.3/LICENSE).
The stock Hex production Rust file is byte-identical to its prior snapshot.
The existing [five-example native snapshot](../../generated/go-stock-hex-selected-examples)
is also unchanged and passes in both native profiles. All six original examples
pass in Go. The independent native selection does not include ExampleDumper:
asking for all six still refuses on its unsupported os import. This is not a
complete combined native suite.

[Machine-readable evidence](unit-evidence.json) names the compiler digest,
snapshot hashes, selected tests, mutation witnesses, and exact diagnostic
observations. To rerun with pinned Go 1.26.3 and Rust 1.93.1 from the repository
root:

```sh
./verify-stock-hex-units.sh /path/to/go2rust
./verify-copybuffer.sh /path/to/go2rust
./verify-test-local-buffer-contents.sh /path/to/go2rust
./verify-stock-hex-examples.sh /path/to/go2rust
```

The first snapshot can also run directly without Go:

```sh
cargo test --offline --locked --lib --manifest-path generated/go-stock-hex-units/Cargo.toml
cargo test --offline --locked --lib --release --manifest-path generated/go-stock-hex-units/Cargo.toml
```
