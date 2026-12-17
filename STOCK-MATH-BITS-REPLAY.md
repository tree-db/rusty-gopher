# Full stock Go math/bits production in native Rust

Rusty Gopher translates all three production files and all 49 functions selected
by Go 1.26.3 for `math/bits` on Linux amd64 v1. The arithmetic algorithms and
tables are [emitted from the original Go source](generated/go-stock-math-bits/src/ported/math/bits/bits.rs),
not replaced by handwritten Rust algorithms. The per-file manifest records the
original bytes, and [a separate receipt](generated/go-stock-math-bits/go2rust-stock-arithmetic.json)
pins the Go runtime files that specify the two error values.

## The small runtime boundary

The stock `bits_errors.go` file declares two Go linker aliases. Within this
exact typed package, Rusty Gopher recognizes only their builtin `panic` uses
and emits a native `ArithmeticPanic` payload. Explicit overflow and zero
branches remain in their original functions. Dynamic integer division and
remainder in this stock body use the same typed zero payload after evaluating
their operands. This matters: `Div32` on zero and both remainder paths can
trigger the ordinary integer zero trap, not just a Go source `panic` call.

A pure native Rust caller can catch and distinguish `DivideByZero` and
`Overflow`, inspect the exact Go type name `runtime.errorString` and message,
and see the original argument evaluation and unwind boundary. Payloads are
silent until the caller handles them. The same message in an unrelated
string panic is not a runtime arithmetic error. Rust's unwind target is
required. This is not arbitrary `go:linkname`, a new Go-side `recover` subset,
or byte-for-byte top-level crash formatting and exit status.

## What was run

    ./verify-stock-math-bits.sh

In each offline native Rust profile, 52,173 public caller records matched actual
stock Go and independent Python arithmetic. The tape exercises every emitted
public function, including 384 divide-by-zero and 2,458 quotient-overflow cases
and both successful and unwinding caller traces. Three additional native Rust
integration tests catch the payload, distinguish it from a same-string foreign
panic, and check the unreassigned result on unwind. Replacing one overflow
with divide-by-zero fails these tests. A lookalike Go module, altered pinned
runtime file, wrong profile, and Rust abort mode all refuse.

## Original Go tests have a different blocker

All 62 original top-level test/example roots pass in Go, with the real Go
test graph and unmodified files. They have **not** been translated into
Rust. The verifier attempts normal mixed `--tests include` and unit-file
selection separately. Include refuses the actual rebuilt dependency
`fmt [math/bits.test]`; unit-file selection currently refuses packages with
external test files before it can select `export_test.go`.

This is not just an import spelling. `export_test.go` augments the tested
package; external `math/bits_test` is then checked with remapped `fmt`,
`runtime`, `testing`, and `math/bits`. The shortest backedge in the real Go
listing is rebuilt `fmt → math → math/bits [math/bits.test]`. Any fix needs to
prove how those remapped dependencies are represented, not substitute ordinary
exports silently. The original test bodies also use a dot import of the tested
package, `runtime.Error` recovery assertions, `unsafe.Sizeof`, and benchmark
roots. The current success is the unchanged production package and independent
native callers, not those test bodies or timed benchmark support.
