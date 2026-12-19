# Stock Go runtime arithmetic replay

Unchanged Go 1.26.3 `internal/runtime/math`, its external test file,
and the three original active amd64 files of `internal/goarch`
translate together. No Rust stand-in for the Go math implementation
or for its architecture constants is used. The emitted files match the
five source paths; file hashes are in the replay receipt. The sole
original unit root, `TestMulUintptr`, runs in Go and in Go-free Rust
debug and release. `BenchmarkMulUintptr` is explicitly excluded by
`--tests unit-examples`; this is not an intrinsic speed comparison.

Two conservative additions unblock this graph. Flat records can carry
numeric `uintptr` under the compiler's existing numeric operand-order
guard and checked amd64 word width. This does not add indirect pointer
access or unsafe conversions. An explicitly typed same-type group of
zero-initialized scalars can be split into independent declarations
without losing initializer order or effects. Groups with initializers
are deliberately not handled. When a Go local shadows a numeric-word
record or record table declared in the same file, only the internal Rust
file symbol is renamed. The package re-export and noncolliding output
stay unchanged.

Run `./scripts/verify/verify-stock-runtime-math.sh [candidate] [baseline]` with Go
1.26.3 and Rust 1.93.1. The Rust toolchain is resolved before isolating
the replay's HOME, so a rustup-managed installation works. The replay
computes 4,096 widened-integer reference
rows independently for each debug/release run, checking both multiply
outputs and sum/carry. It also proves original test sensitivity by
mutating the generated overflow flag and demonstrates atomic rejection
of grouped global initializer calls.
