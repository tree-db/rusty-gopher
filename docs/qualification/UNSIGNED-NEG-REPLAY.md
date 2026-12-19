# Unsigned negation: a whole Go regression and stock bit arithmetic

Rusty Gopher applies Rust's explicit wrapping negation to a typed unsigned Go
operand at its existing width. An 8-bit runtime value of 1 gives 255, not a
signed result. This is compatible with named unsigned scalars already supported
by the compiler. Operand evaluation remains single, and constant overflow
remains a Go type error rather than silently being wrapped.

[The unchanged Go 1.26.3 compiler regression](../../upstream/go-unsigned-neg/issue9604/issue9604.go)
for Go issue #9604 is a complete executable. Its original assertions run in
the [emitted native executable](../../generated/go-unsigned-neg/issue9604/src/ported/issue9604/issue9604.rs).
Changing its one negation to a bitwise complement makes that original program
fail. The paired [unsigned test file](../../generated/go-unsigned-neg/trailing-zero/src/ported/widths/negative_test.rs)
checks all supported unsigned widths, named unsigned operands, and mutation
from evaluating an operand exactly once.

The [emitted `TrailingZeros*` implementation](../../generated/go-unsigned-neg/trailing-zero/src/ported/bits/trailing_zeros.rs)
comes from the verbatim stock `math/bits` declarations and a full original
table file. The verifier compares the source-backed functions to the real Go
standard package and an independent arithmetic oracle. Both offline Rust
profiles match 76,078 records: exhaustive uint8 and uint16, and boundary and
seeded bit patterns at uint32, uint64, and the pinned 64-bit `uint`.

Run on the pinned Linux/amd64 Go 1.26.3 and Rust 1.93.1 toolchains:

    ./scripts/verify/verify-unsigned-neg.sh

This does not port all of `math/bits`. Untouched production sources advance
past the first unsigned negation (bits.go:77) to the typed runtime overflow
panic in `Div32` (bits.go:507). The stock package links its exact overflow
and divide-by-zero values from the Go runtime. The original complete Go
test suite passes in Go, but the compiler's full test mode still rejects
the rebuilt `fmt [math/bits.test]` dependency before emission. The native run
above contains the original assertion program and the explicit arithmetic
witness, not a claim of those original full package tests translated.

## Independent capacity guard

A source graph that becomes legal only because of unsigned negation must also
pass the existing dynamic string-to-byte storage proof. For example, the
separately returned and mutated three-byte allocation in
[the escaped witness](../../oracle/unsigned-neg/capacity/escaped.go.in) has Go
capacity 8, not 3, even though unsigned negation itself is exact. The guard
refuses that unmodeled allocation atomically in both supported Go profiles.
Contents-only consumption such as `len([]byte(s))` remains accepted.
[Run the independent gate](../../scripts/verify/verify-unsigned-neg-capacity.sh).
