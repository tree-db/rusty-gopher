# Private string slice append, without predicting capacity

This default-only proof follows exact typed local `[]string` identities in
a function. It starts from nil or bounded constant-size fresh `make`,
accepts direct self-append of compile-time string values, and tracks exact
live length (not post-append capacity). Before the first append, capacity
is still the exact fresh allocation's observable input; after append, no
capacity observer is allowed. Nonempty append preserves nonnil status and
all string bytes, including NUL and malformed UTF-8. The existing explicit
heap-profile implementation remains untouched.

A narrow set of occurrences proves the backing never escapes: exact
direct Println and metadata/constant comparisons, a known in-bounds direct
element access (owner writes require a constant string), fresh adjacent
`make([]string,len(owner)); copy(dst,owner)`, and read-only two-index
views bounded by known live length. Creating the first view bars any
further append/reset; registering a header alias does not permit returning
or handing it to arbitrary code. Final object-identity validation refuses
every other use, including a use in a nested statement. Closures, go/defer
statements and labels are outside this straight-line custody proof. The
runtime may set its model capacity equal to length after append; no admitted
Go expression can distinguish that from actual stock growth. The profile
is not broadened for returned Generics slices or unsupported append forms.

The replay pins unchanged Go by Example Slices and verifies both profiles
against actual Go/native Rust debug and release (no Go on native PATH).
Prior explicit-heap output must match byte-for-byte; old default refusal at
line 46 is preserved as historical evidence. Independent raw string,
pre-growth capacity, overlapping live views, detached copied backing,
and exact pre-panic stdout supplement 14 atomic refusals. Before execution this is a proposed
test, not a default coverage or performance result.

`./verify-default-private-string-append.sh NEW_COMPILER OLD_COMPILER PINNED_SLICES_GO [NEW_OUTPUT]`

## Verified default result

The unchanged [Slices lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/slices/slices.go) now passes in default mode. The exact prior compiler refused `append` at line 46. Stock default Go (without compiler flags) and Go-free Rust debug/release now match byte-for-byte; repeated default translation is deterministic. The explicitly selected heap variant still matches Go and its emitted crate is byte-identical to the older compiler's heap output. There is no new promise about exposing Go's spare capacity, allocator policy, or arbitrary owner escapes.

The independent controls check initial nil/capacity, a preallocated owner, overlapping live views with different windows, retained independent copies, invalid bytes and raw bytes before a bounds panic. Both the Go and Rust panic exit statuses are asserted separately from their diagnostics. Fourteen Go-valid unsupported cases refuse atomically, including observed capacity, spare windows, aliasing before append, append after a view, owner/view escapes, effectful operands, and unrelated grouped-builtin/effect traps. The neighboring Errors and both Path output profiles are byte-identical.

The [complete default emitted Rust crate](generated/go-by-example-slices) is tracked with [raw receipts](oracle/go-by-example-slices-default/proof/receipts), [qualification metadata](oracle/go-by-example-slices-default/proof/results.json) and [checksums](oracle/go-by-example-slices-default/proof/SHA256SUMS).
