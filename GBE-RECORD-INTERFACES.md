# Closed record-value interfaces
Pinned unchanged Go by Example source: mmcgrana/gobyexample at
0383d41ee84bd75e07cd5603944af1613477f421.

One batch targets Interfaces and Struct Embedding in the default append
profile. Concrete non-generic, ordinary named value records are copied
into a fixed checked sum where a concrete-to-interface conversion is
observed. Existing pointer variants remain a separate ABI path. Method
dispatch is derived from go/types identities/indices, not names or
lesson-specific patterns. A promoted value method snapshots the selected
value receiver before evaluating any actual argument. Explicit and
promoted scalar reads use the same field path and storage. Comma-ok
assertions compare exact dynamic types, distinguish absent and zero
payloads, and return a copied value. String-only signatures and lexical
interface names are supported for these proved record-value graphs.
Pointer embeddings, open/interface-to-interface conversions, arbitrary
format methods and single-result assertions are not added.

The two lessons also use stock fmt: scalar %v with the ordinary exact
builtin renderer, and one observed record-value interface operand with
recursive value display and the pre-existing Go1.26.3 shortest float
algorithm. Dynamic String/Error/Format hooks are fail-closed. Translation
does not change e.g. fail-closed grouped builtin or implicit byte capacity
checks in newly admitted graphs.

The paired verifier accepts the exact prior and candidate compiler and
untouched pinned corpus root. It checks confirmed prior refusals
(Interfaces line 49, Struct Embedding line 16), candidate output bytes,
Rust generation repeatability and exact original file mapping, plus
independent wrapper/mutation, miss/zero, raw bytes and refusal controls.
The actual warmed compiler build and native replay are separate; no
new pass or updated coverage denominator is claimed by this source.
