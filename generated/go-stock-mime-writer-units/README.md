# Stock MIME quoted-printable writer test replay

This is the complete pristine Rust crate emitted twice, byte-for-byte, from
the three unchanged Go 1.26.3 stock named file inputs. The source paths,
excluded tests, exact original SHA256 values and selected test roots are
in the accompanying receipts.

- Compiler source commit: `58c8c0996baa3398d4baf409cd4bd81cd171f141`
- Compiler source tree: `81df82ffd5ad8375a879e386b84c8ea4d7dff741`
- Compiler binary SHA256: `a351fc6e2c5efa10f076670dbe511ffb2639eec68548fe9f75811392657f4022`
- Native pinned Go, exact named file build: three originals pass.
- Native Go-free Rust 1.93.1 debug and release, explicit selected scope:
  TestWriter and TestWriterBinary both pass.

The original TestRoundTrip is explicitly omitted from the successful Rust
run. When retained it still refuses atomically at its non-leaf bufio
callback. This is not a complete package-suite result. See
`verify-named-stock-mime-writers.sh` for reproduction.
