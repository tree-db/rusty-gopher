# Closed scalar type switch

This handles an ordinary local, nonescaping `func(any)` classifier. Its body
contains just a type switch, and each case can only print exact literal
strings or a raw stock `fmt.Printf` with one bare `%T` on the checked
switch binding. Cases can specify multiple supported builtin tags, nil,
a default, or no default. The selected arm and dynamic type name come
from ordinary Go type checking; no source-name or transcript test controls
admission. Each standalone direct call must use a constant, literal nil,
or direct read of a nonaddressed builtin scalar local. No argument can
execute an effect that the Rust type-only path could omit. This does not
open a general `any` value ABI, closure escape, complex/uintptr,
nested calls, or type switches on named scalar types. The existing tagged
error path is unchanged.

The native harness isolates the exact classifier bytes and calls from
the pinned [Go by Example Switch](https://gobyexample.com/switch)
source (upstream commit `0383d41ee84bd75e07cd5603944af1613477f421`,
blob `42f8eed284f7cb35d70e617428b855914eb4828a`).
**That seam is not a full unchanged Switch qualification**: the
original also uses timed and ordinary scalar-print mechanisms, which
are intentionally outside this lane. The separate heldout checks multi-tag
matching, nil, no default, the case-specific binding, canonical byte/rune
labels (`uint8`/`int32`), untyped literal defaults, typed scalar locals,
raw bytes, and stock import aliases. The verifier compares complete
native Go output with Go-free Rust debug/release, and separately proves
atomic refusal of eight valid-Go unsupported controls.

    python3 -I scripts/verify/verify-gbe-scalar-type-switch.py COMPILER PINNED_GOBYEXAMPLE NEW_EVIDENCE
