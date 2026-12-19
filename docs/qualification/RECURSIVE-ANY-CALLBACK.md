# Scoped callbacks receiving recursive scalar payloads

A nonvariadic method with an admitted same-type recursive pointer receiver,
one `func(any)` parameter and no result may synchronously invoke that
parameter. The compiler verifies its formal is used only as a direct
callee, not rebound, stored, forwarded, deferred, or captured. An admitted
call site supplies nil, a compiled package-level function of the exact
signature, or a scoped inline literal with unaddressed builtin scalar
local captures. Aliased/addressed captures, graph handles, other retained
closure values, and background or deferred execution are not admitted here.

The emitted parameter contains an optional callback borrowed until the
method returns. A normal Rust mutable borrow gives a literal shared
access to the caller's scalar variables during that synchronous interval;
the caller observes mutations after return. A Go nil callback is not
checked on entry, so an empty traversal is quiet. A nonempty traversal
checks it only after the argument was evaluated. A payload read clones
the tag/value before the callback, releasing the arena borrow so it is
never held across arbitrary callable code. No claim is made that Rust's
incidental panic text has the same spelling as Go's.

Run `./scripts/verify/verify-recursive-any-callback.sh COMPILER NEW_EVIDENCE`. This pins
and attempts unchanged Go 1.26.3 `container/ring` production, evaluates a
separate API driver against stock Go and a Go-free Rust crate linked to
the generated library, and measures original test admission separately.
The controlled fixture separately exercises translated static functions,
mutating scoped closures, nil and refused escape/defer/alias shapes. The
verifier can isolate either part with `RG_RING_CALLBACK_SCOPE=stock` or
`RG_RING_CALLBACK_SCOPE=fixture`. Do not draw original-suite conclusions
from the independent consumer or the controlled command.

The stock replay separately attempts its unchanged Len example, which
does not use unsupported dynamic formatting or one-result interface
assertions. A passing selected example is not the original suite.

The terminating nil-callback control stages an observable payload
preparation before invoking the nonempty callback. Native Go and Rust must
both print the same preparation marker before exiting via a nil-call panic.
The verifier deliberately does not compare incidental panic text.
