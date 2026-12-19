# Stock MIME quoted-printable named-file unit tests

Full pristine Rust crate emitted deterministically from unchanged Go 1.26.3
`reader.go`, `writer.go`, and `writer_test.go` in `mime/quotedprintable`.
The manifest and named-file receipt pin all selected/excluded original bytes.

- Compiler source: `5e1411696290f839ea4b689d3cc5654b539bf1a8` (tree `398b49be949854f49d01095723d472a00cd11b48`).
- Compiler SHA256: `761c2c2ed8cce7a2f48120fbc232a5027ac6d5d9673e2fa7e6adf7c788b3d9ff`.
- `TestRoundTrip`, `TestWriter`, and `TestWriterBinary` passed in native
  Go 1.26.3 and Go-free Rust 1.93.1 debug and release, on Linux/amd64 with
  the explicit pinned heap profile. No named unit was omitted.
- Publishing a fresh scratch slice at the direct read call, instead of
  the existing live window, made the actual original `TestRoundTrip` fail.
- An independent case matched both Rust profiles to Go for normal and early
  reads, live aliases, typed nil, error identity, counted receiver evaluation,
  exact request length/capacity, and ordinary `io.Reader` in the same runtime.
  A Go-valid storable non-leaf Reader still refused before emission.

Reproduce with `bash verify-named-stock-mime-writers.sh COMPILER NEW_OUT --all`
and `bash verify-direct-buffered-readall.sh COMPILER NEW_OUT`.
The ordinary full package (including other test files and benchmarks) is
not the qualified named-file suite. See `NAMED-STOCK-TESTS.md`.
