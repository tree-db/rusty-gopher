# Feature activation and operand order replay

Run `./scripts/verify/verify-order-activation.py [path/to/go2rust]` using Go 1.26.3
linux/amd64 and Rust 1.93.1. This is an opt-in regression verifier, not a CI
gate. It tests interactions between a feature that makes a program admissible
and operations elsewhere in the same package. It does not change the compiler
or claim a complete Go evaluation-order model.

- **Scalar address × trap:** another source file declares the scalar pointer
  constructor. In a Go-valid mixed expression, Go calls `mark` before
  dividing by zero. A translated expression cannot panic before the mark.
- **Scalar address × capacity:** implicit string-to-byte spare capacity is not
  a qualified Go ABI. The separated fixture asks for explicit capacity and
  checks the same result without relying on the implicit conversion's spare
  capacity.
- **Captured float Example × live scalar:** sampling an address-backed
  scalar next to a mutating call prints `2 2` in both inlined and
  non-inlined Go, not the `1 2` produced by eager argument staging. The
  separated sequence must still translate and pass its captured Output check.

## Add a case

Add one entry to `oracle/order-matrix/cases.json` with a descriptive unique
`name`, `kind` (`program` or `example`) and expected refusal diagnostic.
Under a same-named folder, put shared Go files in `common/` and counterpart
files in `separated/` and `combined/`, using the `.go.in` suffix. Keep the
triggering feature small and, when appropriate, in another file from the
witness. Avoid cases whose observable results differ across qualified Go
profiles.

For a `program`, record complete stdout for both variants in the
`go_stdout` array. If the combined program panics, record the Go diagnostic
fragment in `go_panic`; to allow a future parity-preserving native lowering,
also specify the Rust fragment via `rust_panic`. For an `example`, use one
original-shape `Example` root with an exact `// Output:` assertion in each
variant. A separated program or Example must always translate and match in
native Rust debug and release. A combined program or Example may either
do the same or reject before output with status 2 and its declared diagnostic.
The runner checks stock and explicit heap-capacity profiles by default.
Set `profiles` when a feature explicitly qualifies only one profile, as for
the stock-only captured float path. The runner
validates each witness in inlined and non-inlined Go, and runs native Rust
with no Go on PATH.
