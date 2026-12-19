# Checked scalar compound updates on Go slices

Supported slices of already-lowered integers accept `+= -= *= /= %= &= |= ^= &^= <<= >>=`.
Supported binary64 slices accept `+= -= *= /=`. Existing string, map,
array, and parallel assignment lowering is separate. This does not add
binary32 arithmetic, new element representations, or general Go support.

The destination expression and index are evaluated once. Where the
checked operands include a right-hand-side call, its required inputs
and the call run before the destination bounds check. The old element
is loaded after those effects, so a call writing through an alias
affects the update. A call-free right-hand side is evaluated only after
checking the destination and without holding a mutable backing borrow;
it may read another element of that backing. The write then uses the
same storage without allocating a new slice, changing capacity, or
breaking aliases. A quiet local bit-packing update borrows the slice
header rather than cloning it.

This is a checked subset of the order observed on Go 1.26.3 Linux/amd64,
both with ordinary compilation and with inlining disabled in the
fixture package. In particular a call can reassign a Go destination
header or index through an alias before Go reads it. The compiler
refuses these shapes as well as conflicting trap/call operands whose
order it cannot preserve; it does not try to implement every legal
assignment by capturing the operands early.

`./scripts/verify/verify-slice-compound.sh` checks deterministic file mapping, 1,216
operator/boundary pairs and 11 separate typed/native observations
against independent expected results, pinned Go, and Go-free Rust
debug/release. It checks panic categories, wrapping arithmetic, shared
backing, nil, and call effects before a bad destination. A mutant that
evaluates the call-free right-hand side before bounds fails the oracle.
Six legal inputs outside the proved subset must fail before publication.

On the unchanged TreeDB inputs, this advances the RaBitQ generator
past packing to `math/bits.OnesCount8`, and BRQ past packing to a slice
of anonymous records with slice fields. Neither full package is
claimed to translate in this change.
