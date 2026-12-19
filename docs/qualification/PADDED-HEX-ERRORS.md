# Padded hexadecimal formatting for text errors

Direct, nonwrapping calls to the real standard `fmt.Errorf` may use the same
`%0Nx` renderer as direct `fmt.Sprintf`: a literal width from 1 through
128 and an exact builtin unsigned integer other than `uintptr`. Width is
a minimum, so it never truncates digits. There is no blanket implementation
of Go's dynamic formatter, signed or named values, custom formatting methods,
padded decimal for Errorf, or mixed wrapping. Existing error-object behavior
and the source's raw bytes are retained.

The type-based selection is shared with the graph ordering preflight. That
preflight activates before lowering, including for callers of a local
formatting helper. A checked snapshot guard rejects address-taken or
captured reads that might race with sibling evaluation, as well as mutable
global/field reads and indirections. Stable lexical scalars and constants
remain admissible; a single format operand does not require this sibling check.

Run `verify-padded-hex-error.sh COMPILER NEW_EVIDENCE` with the repository's
pinned Go and Rust toolchains. It checks native raw stdout for 256 unsigned
inputs, an additional very-wide case, a keyed struct construction with an
effectful value, repeatable output, testable refusal
boundaries, and the first remaining result on unchanged stock
`mime/quotedprintable`. That last probe is a reachability diagnostic, not a
claim that quoted-printable itself translates or passes its original suite.

The two scalar snapshot controls retain the actual compiler diagnostics.
An existing storage-order guard may refuse the witnessed address-taken
read before the formatter-specific check. That still verifies atomic
refusal of the source, but does not by itself demonstrate that the new
snapshot check was reached.

The separate by-value field-read control requires the formatter-specific
diagnostic. It locks in the conservative rejection of fields around
effectful sibling expressions without needing an unsupported global write.

A struct field label in a keyed literal is a typed name, not an evaluated
read. It does not trigger the snapshot guard. Actual field selections and
evaluated map keys are still inspected.
