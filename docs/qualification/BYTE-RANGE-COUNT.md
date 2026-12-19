# One read-only borrow for a closed scalar byte count

The original TreeDB MVCC encoder counts zero bytes in two unchanged
functions. The general range lowering holds a copied header and reborrows
that slice's bytes for each iteration. For one typed, side-effect-free byte
reduction, use the visible bytes with a single existing read-only borrow,
then add the count to the outer Go int using wrapping arithmetic. No
runtime helper or compiler acceptance rule changes.

The source must be a by-value builtin byte slice parameter used only by the
range and direct builtin len. The loop has a blank index, a fresh byte
binding, comparison to a compile-time byte constant, and only an increment
of an ordinary nonescaping local int. Slots, other input uses including a
copied header, and all other shapes fall back to their prior translation.
Nil and nonnil empty windows take the zero-trip path without borrowing.
The borrow never encloses a source call, destination write or callback.

`bash scripts/verify/verify-byte-range-count.sh OLD NEW` qualifies the actual transpiler,
requires the two original TreeDB functions to be the only changed production
emission, and compares Go plus both generated Rust versions on excluded
aliases/slots/calls and on empty, offset, clipped, mixed and wrapped seeded
counts. Run `bash scripts/verify/verify-treedb-mvcc-units.sh upstream/treedb-mvcc NEW` for the
existing original-suite and differential selection. No native replay results
or performance claim are part of this source patch.

For the first measured decision use one pinned CPU and Go 1.26.3 / Rust
1.93.1, the exact compiler parent and candidate, and identical fixture bytes:

    python3 -I benchmarks/mvcc-encode/run.py \
      --before OLD --after NEW --cpu PIN --rounds 12 --scale 0.35 --out FRESH
    python3 -I benchmarks/tools/check_paired.py \
      --app-plan benchmarks/mvcc-encode/verification-plan.json FRESH

Report the original append 8/64-byte and forced growth cases with the
prefix/empty/error controls. Counts remain a separate instrumented lane.
A standalone original EncodedLen benchmark on the same bytes and extra
zero-heavy inputs would help attribute any observed effect. No expected
allocation savings: this hypothesis removes borrow/check dispatch, not the
existing output backing.
