# Stock Go coverage ULEB128 replay

Go 1.26.3's unchanged internal/coverage/uleb128 is an entire small
production package, not a handwritten Rust replacement. Its sole API
appends a minimal unsigned LEB128 representation to a caller's live byte
slice. Go stock has no unit tests or examples for this internal package;
none are counted as translated.

The deterministic compiler emits the sole ordinary Go file to its Rust
counterpart without compiler changes or a source edit. The verifier checks
the Go source hash, package selection, exact file map, append profile and
exported API, then confirms that a second emission is byte-identical.

The independent replay covers 24,626 values and buffer shapes, including
every 1- and 2-byte encoded value, all ten unsigned 64-bit encoding widths,
every 7-bit width boundary, 4,096 seeded values and 4,096 held-out values.
It compares the encoded bytes, length, capacity, and live alias behavior
before and after deliberate writes. Cases where some bytes reach the
original backing before a later appending byte triggers growth are kept
separate from immediate growth and no growth. A base-128 reconstruction
check independently verifies minimality and value. A mask-bit mutation is
compiled and rejected by the same replay.

Run ./scripts/verify/verify-stock-coverage-uleb128.sh [candidate] using Go 1.26.3
Linux/amd64 v1, Rust 1.93.1, and the explicitly pinned Go heap-capacity
profile. The Oracle Go compiler flag is
-gcflags=all=-d=variablemakethreshold=0. Rust debug and release execute
without Go or the upstream source on their PATH. Set STOCK_ULEB128_OUTPUT
to capture all generated Rust, the exact original Go source, probe, and
receipts. This qualifies behavior in the named profile, not relative speed.

The optional ./scripts/verify/verify-stock-coverage-uleb128-guards.sh [candidate]
fault-injects Go onto the Rust PATH, makes the native mutant output
identical to Go's, and removes one operand to make cmp fail. All three
must stop verification with the corresponding diagnostic.
