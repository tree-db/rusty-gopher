# GoSpooky original tests in native Rust

[The pinned upstream package](https://github.com/dgryski/go-spooky/tree/ed3d087f40e29d80bfe4d9c1c1f2d4885eb1b82a)
is an ordinary noncryptographic data checksum library. The original
production file and both original test files have full Rust counterparts.
The untouched `TestShort` and `TestHash` pass in Go and Go-free Rust debug
and release. The two original benchmark roots are excluded explicitly;
this does not claim benchmark or allocation parity.

An independent replay compares **4,160** packets in both Rust profiles.
It checks the original 32-, 64- and 128-bit outputs, seeded variants,
the incremental API over different chunk boundaries, and resets, with
lengths from zero through 65,536 bytes. Expected output SHA-256:
`3249c2bd6c6c88c7405163e37e2c8bc884bc95847b3dfd0dfde52bab87fcba00`.

The incremental tail uses a fixed unsigned array index that must update
live backing also observable through a slice. Only compile-time in-bounds
indices and an RHS without ordinary calls are newly admitted. Emission
requires the exact typed statement found in the function preflight, so
this does not turn on compound stores in unplanned closures. Plain
package-level `var _ hash.Hash32/64 = &T{}` checks are carried by Go's
type checker, then erased only when that entire import use is type-only.
No dynamic hash interface escapes this proof. Padded literal integer
diagnostics are bound to exact builtin integer types on the active
testing handle. No runtime fmt library or broad floating conversion
is supplied.

Run `bash scripts/verify/verify-go-spooky.sh` with Go 1.26.3 Linux/amd64, Rust 1.93.1,
Python 3, and the system linker. It regenerates the exact full crate,
checks the cross-language observer and proves the guards reject dynamic
indices, unplanned closure statements, mutation through a callback, and
non-static interface witnesses. It also mutates an emitted hash implementation
and checks that the original test detects the change with the expected output.
