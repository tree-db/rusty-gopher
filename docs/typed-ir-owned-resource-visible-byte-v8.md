# Explicit visible byte inputs (owned adapter v8)

The first direct owned-resource v7 profile remains unchanged. Its
closed manifest will not accept additional byte fields. The new
explicit `go2rust-manual-adapters/v8` discriminator adds an optional
`visible_byte` descriptor on a selected direct read operation only:
`{"parameter":0,"maximum":64}`. At least one operation must opt in.
The parameter is the actual checked zero-based original canonical
`[]byte` formal, not a Rust name or a new source authority. The
maximum is an explicit positive byte sampling budget (bounded by
the first profile's 64 MiB upper limit).

The compiler checks actual original source references to that
parameter: nil comparison, Len, and scalar element reads only. It
refuses direct writes, address, cap, input forwarding, closure/defer/
goroutine or other escapes. The checked generated caller sites must
supply a direct fresh slice literal, explicit fresh string-to-byte
slice conversion, or nil, with no stored alias at that boundary.
The original owner direct-handle proof also remains required.

Generated Rust receives the actual Go Slice carrier, first applies
the original receiver nil/retired guard, then samples exactly its
visible length within the explicit budget. The separate hand method
receives `Option<&[u8]>`: None and a nonnil empty slice differ, and
malformed byte values remain raw bytes. A runtime sampling/budget
failure remains explicitly unsupported, never a fabricated Go source
error. No input mutation, retained descriptor, alias lifetime or
capacity/element identity reconstruction is inferred.

The byte adapter's stable ABI digest includes the existing checked
source ABI, exact parameter and budget, carrier mode and runtime
asset SHA; it is different from the ordinary source-signature ABI.
The existing `go2rust-manual-adapters.json` receipt uses the distinct
`receipt-v7` discriminator and carries actual source call/argument
physical digest/extent rows for selected byte operations. The
separate hand file and per-declaration generated wrappers remain in
normal v7 output locations. Old v7 outputs on valid prior manifests
retain their earlier receipt/module shape. These source/ABI checks
are not semantic proof of the user's handwritten algorithm.

This scope does not admit arbitrary aliases, byte writes, captured
or retained bounds, pointer forwarding, derived interfaces, archives
or maintenance. Captured descriptor semantics are a separate
runtime capability which needs its own future checked source proof.
