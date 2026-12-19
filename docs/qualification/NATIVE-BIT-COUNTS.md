# Native Go byte population count and machine-word length

Direct calls to the genuine, opaque `math/bits.OnesCount8(uint8) int` and
`math/bits.Len(uint) int` lower to Rust unsigned byte population count
and 64-bit word length. `Len(0)` is zero; a word whose top bit is set
has length 64. Go's `uint` and result `int` here are the loader's
64-bit Go-amd64 values, not Rust's platform-sized types. The generated
Rust needs neither a rebuilt `math/bits` nor Go at build/run time. A
selected rebuilt dependency keeps its own implementation instead.

Arguments run once. The compiler retains normal Go call classification
and fails closed on unproved sibling call/read/trap order; a syntactically
dead but lowered call also activates the guard. It refuses conversions
whose Go string-to-byte capacity would be observable but unmodeled.
The optional call-site ledger records typed standard-library targets,
not a local package or method with a matching spelling.

`./scripts/verify/verify-native-bit-counts.sh` compares 4,291 independent expected
records with pinned Go (normal and no-inline) and Go-free Rust debug
and release. The fixture covers every byte at every logical length
from 1 to 16 bits, zero and every word-width boundary, next power of
two, and side effects. It checks exact provenance and deterministic
output, kills two wrong-intrinsic mutants, and observes seven specific
Go effects or capacities before checking that translation refuses
those shapes atomically.

On the unchanged selected TreeDB production snapshot
`22da88099fea4148bbf2580222b52508132bce8b`, the first RaBitQ refusal
moves from the `OnesCount8` call at line 418 to Go binary32 formatting
inside the error at line 437. The first BRQ refusal remains the
anonymous-record field of type `[]byte` at line 362. Set
`TREEDB_QUANT_SOURCE` to that source snapshot to replay the checked
diagnostics (supply a baseline compiler as the second argument to
verify the old RaBitQ refusal). Neither package is claimed to build
as Rust.
