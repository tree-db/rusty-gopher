# Named record vectors in anonymous test rows

An anonymous active Go test row can hold an ordinary slice of selected
same-package named records whose fields are builtin scalars or plain
scalar-slice headers. The generated anonymous type preserves its Go-typed
field identity and slice-header copying, without pretending the
row is Rust-comparable. The existing named record and shared slice
representation is used; no production codec or package dependency changes.

A bounded keyed vector of these records can also be emitted in tests
when every row is literal data and the indexes are Go constants in
0 through 4095. The output length and capacity are the highest occupied
index plus one, unused slots are true zeros, and explicit and implicit
positions are applied in source order. The default empty and nil slices
remain distinguishable. Dynamic row constructors and wider keyed forms
still refuse. No generic specialization, production keyed-literal
admission, or reflective record ABI is introduced.

    python3 -I scripts/verify/verify-test-record-vectors.py EXISTING_COMPILER NEW_EVIDENCE

The synthetic original-style unit covers a nonmonotonic sparse initializer,
implicit continuation, nil and empty vectors/fields, separate row value
copies and shared live field backing. It asserts a real exact native test
failure from a misplaced sparse row and checks three Go-valid atomic
refusals. The complete untouched upstream godebug/diff tests are a
separate qualification, not implied by this packet.
