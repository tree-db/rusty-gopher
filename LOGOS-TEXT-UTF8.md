# Logos text package: UTF-8 validation and bounded rune snapshots

This witness targets the complete two-file Logos internal/text Go package,
not the Logos application. See upstream/logos-text/SOURCE for the exact
commit, byte hashes, and reason for the explicitly synthetic module wrapper.
The unmodified upstream module requires Go 1.26.11; replay is on Go 1.26.3.

On the baseline compiler the isolated original package refuses at the
conversion to []rune. Before the candidate compiler is qualified there is
no claim about native original tests or generated outputs.

The proof only permits an immediate string snapshot of a fresh private
conversion's prefix, after an earlier dominating exit guard on the same
header. A plain bound cannot exceed the logical length; a subtracted constant
is allowed only with an earlier nonnegative guard and cannot overflow or
exceed the original bound. Negative bounds still trap. Observable capacity,
saved views, addresses, mutations, different headers, and branch-local
guards do not get this proof. The new utf8.ValidString adapter operates on the
original bytes, including malformed sequences and zero bytes, with exact typed standard-library
identity and ordinary operand evaluation. The existing strings.HasSuffix
implementation is unchanged; it is exercised as an inherited raw-byte
control, not presented as a new mapping.

Run verify-logos-text.sh with an explicit candidate executable. It builds and
executes all three unchanged original test bodies on Go and generated Rust
debug/release; the independent tape checks both original exported functions,
the new UTF-8 adapter and inherited suffix control, exact-once argument order,
and bound panic occurrence. The Rust phase pins Rust 1.93.1 and constructs a
minimal PATH with no Go executables.
A separate negative suite exercises snapshot scope and grouped builtins.
Defined scalar bounds and user-declared scalar aliases are not added by
this patch; their existing refusal is qualified separately.
