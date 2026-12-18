# Pointer-field byte zero extension restores stock slicewriter

A direct `p.bytes = append(p.bytes, make([]byte, n)...)` can pass the
operand-order check when the two selectors are the same checked direct
pointer and byte-slice field, and the length uses only local scalars,
local slice lengths, and addition or subtraction. The fresh temporary
cannot be observed and its length check can still panic. Go's pointer
field read comes first: with a nil receiver and a negative size Go
reports the nil pointer, not the negative length. Existing Rust append
and store lowering remains unchanged, including live backing aliases,
growth capacity, and zero-filled extension.

This restores stock Go 1.26.3's unchanged
`internal/coverage/slicewriter` production file and its original
`TestSliceWriter` in Go-free Rust without a rewritten fixture. The
source and test hashes are pinned. The replay checks 39 additional
alias, capacity, and trap-order result rows under default/noinline
pinned Go heap profiles and both native Rust profiles. The stock test
detects a wrong zero tail size.

Different receivers and sizes with arbitrary calls remain unsupported.
The new shape also activates existing whole-graph call/trap and
string-to-byte capacity checks, so the looser local proof cannot admit
an unrelated ordering or conversion mismatch. This does not claim
native append allocation parity or a faster implementation.

    ./verify-pointer-zero-tail.sh [candidate] [baseline]
