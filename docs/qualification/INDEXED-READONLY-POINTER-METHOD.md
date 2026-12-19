# Read-only pointer predicates on indexed value records

This packet lowers a direct zero-argument pointer method on a read of a
plain local slice of exact same-package named scalar/scalar-slice records.
The index is a builtin int local or a nonnegative integer constant. The
typed method must return a builtin bool in exactly one statement. Its
grammar is constants and direct bool/int fields, builtin len of a direct
slice/string field, integer comparisons and Boolean composition. Receiver
identity, other calls, assignments, captures, promoted methods and
method values are outside the proof.

The real index is checked once against the current slice window, including
nil and nonzero offsets. Only then is the read-only original method called
with a shallow record snapshot in the existing Rust pointer slot. This
slot never escapes and cannot change the predicate's observable behavior
under the proof; no translation method receives a detached copy when
mutation or identity could matter. Existing pointer receiver forms are
unchanged.

    python3 -I scripts/verify/verify-indexed-readonly-pointer-method.py EXISTING_COMPILER NEW_EVIDENCE

The source-only verifier stages a live-offset mutation before subsequent
reads, a skipped out-of-range call, the actual nil and negative index
fault categories, and six valid-Go atomic refusals. Do not count this
single seam as parity of the complete untouched godebug/diff package,
TestDiff or ExampleDiff without their separate native replay.
