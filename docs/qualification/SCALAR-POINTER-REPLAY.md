# Builtin scalar pointers: Go compiler regression #26153

Rusty Gopher now translates the complete unchanged [Go 1.26.3
issue26153 program](https://github.com/golang/go/blob/go1.26.3/test/fixedbugs/issue26153.go).
The stock regression is an official standalone compiler test. It passes a
pointer to a caller's string to a function, which stores through the pointer.
Its original panic checks that the store reached the caller. The previous
translator stopped at unary address-of in that file and could not represent
its builtin scalar pointer parameter.

- [Unmodified Go source](../../upstream/go-issue26153/issue26153/issue26153.go)
- [Full generated Rust source](../../generated/go-issue26153/src/ported/issue26153/issue26153.rs)
- [Generated shared-slot runtime](../../generated/go-issue26153/src/go_ptr.rs)
- [File-for-file mapping and source SHA](../../generated/go-issue26153/go2rust-manifest.json)

## Reproduce

With Go 1.26.3, Rust 1.93.1 and Linux x86-64, run
**bash scripts/verify/verify-scalar-pointers.sh**. The archived standalone Rust program
also runs directly with **cargo run --offline --locked** in
generated/go-issue26153. It needs no Go binary or original Go sources.
Success produces no output.

The replay checks byte-identical regeneration; the Go and Rust executables
of the original program; and whether disabling the emitted store makes its
original Go self-check report **write incorrectly elided**. Independent
Go/Rust controls cover caller-visible stores through independently copied
pointers, rebinding, escaped local and parameter slots, same- and different-
object identity, nil, and ordinary new(T) and one-time new(expr). Tested
element types include integers, aliases such as byte/uint8, Boolean,
binary64 assignments and strings with arbitrary bytes.

Three failing programs check actual Go/Rust user-effect order and failure
status for a nil-pointer load and for plain and compound nil-pointer stores.
For both stores the address operand and RHS run before the final nil trap.
The replay does not equate runtime panic text or backtraces. Fifteen valid-Go
programs remain refused, including interior field and slice addresses, global
and pointer-to-pointer addresses, named results and addressed loop or closure
variables, parallel pointer stores, unsequenced effects, and a byte
conversion whose spare capacity would be observable. The compiler applies the
existing sibling operand check across the selected builtin-scalar-pointer
graph, so putting a pointer read behind an ordinary helper or dependency does
not silently move a trap before that call. Separate statements and ordinary
nontrapping calls still work; this does not implement general Go operand order.
Setting
SCALAR_POINTERS_REPLAY_OUT to a new directory saves the complete generated
Rust for the original and all executable native controls.

The slot uses the existing owned reference-counted pointer runtime. Copying
a pointer shares a slot; new(expr) creates a different slot with a copied
initial scalar. Numeric or string values, including equal and zero values,
do not determine pointer identity. Pointer equality on this path compares
reference identities without reading their values. The translator does not
attempt to duplicate Go's stack escape optimization, so the feature makes
no allocation or speed parity claim.

Wider stock Go cases are still genuinely outside this patch: test/newexpr.go
now progresses past its scalar initializers to aggregate new([2]int);
issue39651 progresses past its *bool and *int64 arguments to the unsupported
float-to-integer cast; issue52953 reaches its unsupported address of a record
field. None of these were edited to fit the translator.
