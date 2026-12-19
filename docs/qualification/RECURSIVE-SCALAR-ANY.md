# Scalar dynamic payloads for recursive record pointers

A recognized same-type recursive record may have an `any` (exact empty
interface) field. The selected translation graph then represents this
interface with a closed, cloneable sum: nil, bool, raw string, the builtin
sized integer types (excluding uintptr), and float64. `int` is not the
`int64` tag, despite identical width on the admitted amd64 target. An alias
such as `byte` uses the same tag as its true Go type `uint8`. Named,
non-scalar, typed-nil pointer, or otherwise opaque payloads are refused
rather than erased or retained in the node arena.

This increment supports passing the bounded payload as itself, testing it
against nil, ordinary stores and loads, and the two-result exact scalar
assertion. Wrong-tag or nil assertions return the scalar zero value and
false. It does not implement panicking one-result assertions, interface
dispatch/comparisons, or `func(any)` callbacks. The exact zero-value Ring
addressability and its original test suite remain separate from this payload
work. No unchanged Ring support is inferred from a successful fixture.

Run `./scripts/verify/verify-recursive-scalar-any.sh COMPILER NEW_EVIDENCE` for reproducible
Go-free differential checks covering every supported scalar tag and stock `container/ring` admission diagnostics.
Run the original `scripts/verify/verify-recursive-record.sh` as a separate regression.

The native order fence applies when this type is live, including otherwise
ordinary helpers returning or consuming boxed values. A Go-only recover
test proves that a sibling effect precedes division failure in a rejected
return expression. A separate address-taken read checks mutable snapshot
ordering; the verifier retains whether the existing storage guard or the
payload-specific guard rejected it.
