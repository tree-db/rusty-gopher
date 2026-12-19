# Original TreeDB MVCC semantic tests

Pinned TreeDB revision: `22da88099fea4148bbf2580222b52508132bce8b`.
Run `./verify-treedb-mvcc-units.sh /path/to/that/checkout [go2rust]` with Go
1.26.3 and Rust 1.93.1 installed. The offline Go test run also needs the
pinned `go.uber.org/goleak v1.3.0` in its Go module cache. Set
`MVCC_UNITS_ARCHIVE` to a new directory to keep the complete generated Rust.
No archive becomes visible at that path until all checks pass.

Go runs all ten original units with their actual package `TestMain`.
The native view contains the two exact production files and
`codec_test.go` with no changes. Explicit root selection runs eight
of its original tests in both native Rust profiles:

| Original test | What it checks |
| --- | --- |
| `TestLogicalPrefixAndKeyVersionBounds` | For eight logical keys and three timestamps, both range constructions agree with exact byte prefix/equality checks across 384 comparisons. |
| `TestEncodedLengthMaximumBoundary` | Max-size and one-over keys with ordinary bytes and escaped zeros, plus range-bound construction at the boundary. |
| `TestTimestampExtremesSortNewestFirst` | Timestamps `1` and `MaxUint64` sort newest first, while zero is rejected by exact error identity. |
| `TestAppendPreservesPrefixAndErrorLeavesDestinationUnchanged` | A caller prefix survives append; a zero timestamp returns the exact error without modifying its destination. |
| `TestEncodeDecodeRoundTrip` | Round trips an empty key, embedded zeros, literal physical namespace bytes, and all 256 byte values at four timestamps. |
| `TestNamespaceBounds` | Physical namespace bounds enclose an encoded key; changing only the version yields the exact wrong-namespace error. |
| `TestVersionPrefixAndExactVersionRange` | Version prefix and affinity-prefix compatibility, exact lower/upper range identity, and rejection of malformed/truncated/oversized keys and noncanonical upper bounds. |
| `TestDecodeRejectsMalformedKeys` | Seven exact malformed cases check error singleton identity and that the existing caller destination prefix is unchanged. |

This is not the full native suite and does not implement Go's goroutine
leak harness. The full unchanged package is intentionally refused at
`TestMain`; the separate Go-only golden, fuzz, bench and leak test files are
excluded from the native view. The remaining ordering unit root in the
retained file is explicitly omitted and recorded by name and source in the
test selection manifest. It still passes in the original Go test run. Its
blockers include random byte/uint64 generation and callback sorting. The canonical test file and all retained assertions are unchanged. No timing claim is made.

The compiler change maps exact standard `bytes.Compare` to Rust
lexicographic byte comparison (including invalid UTF-8, empty and nil
slices, and overlapping views), returning exactly `-1`, `0`, or `1`. The
comparison itself does not copy or allocate. Checked calls preserve operand
order; unsafe mixtures of effects and possible traps refuse instead of
guessing. An independent 682-case replay compares both native profiles to
Go, and reversing the comparison is detected by the unchanged timestamp
test. Tests also show that an unused import left by an explicitly omitted
original test can be retained as metadata without lowering an API **only**
when it is part of the actual ordinary standard Go `testing` initialization
closure. Active imports, imports outside that closure and unmodeled
`TestMain` still refuse.

The comparison also preserves both constant short circuits: an unreachable
right-hand side does not run or impose an operand-order constraint on the
live program. The same uncertainty in a reachable branch is rejected.
The review replay checks readonly static-array operands and shared local
array and buffer slices. Two Go-valid examples that mutate a package array
at the comparison site are refused before output. They are not treated as
snapshot comparisons, and this adapter does not add writable package arrays.

A typed `append([]byte(nil), source...)` initializes the existing nil slice
header on the pinned append profile. That keeps an empty result nil; a
nonempty result copies into independent backing and preserves the existing
capacity policy. Both ordinary slice and string spreads stay in the
existing append implementation. A shadowed builtin or named slice does
not get this lowering, and newly admitted graphs still check sibling
trap order, parenthesized unlowered builtins, and dynamic string-to-byte
capacity. Run `./verify-typed-nil-byte-append.sh [go2rust]` for 4,101
independent rows per native profile, an incorrect nil-header mutant,
and fail-closed Go-valid controls.

The RoundTrip addition proves only the whole slice of a private, same-package
non-pointer byte array when it is copied by the already supported
typed-nil append of at most 64 bytes. The pinned byte-comparison graph keeps
the earlier evaluation-order and capacity fences. Sliced bounds, pointer
dereferences, local live backing and non-nil append destinations do not
receive this proof. Run `./verify-whole-static-byte-order.sh /path/to/go2rust`
for the fresh/empty and staged live-view positives plus eight checked atomic
refusals. In the newly admitted graph a lexical binding that shadows a
package array in the same Go file refuses rather than emitting a conflicting
Rust static. Locals in another file remain supported.

The exact-version-range test keeps its original nested byte-slice literal.
An earlier direct append to a fresh conversion of a bounded constant string,
with only bounded constant byte items, cannot affect any sibling. The order
proof recognizes that exact form only in retained test source and does not
alter how its append is emitted. It does not certify the subsequent nil
append or its dynamic subslice as nontrapping. An alias receiver, variable
or effectful arguments, an ordinary call, and an arbitrary nested append all
keep their prior checks.

The malformed-key test uses a runtime, locally ranged anonymous table
with raw byte slices and stable error values. The compiler proves that
the private package array cannot be changed or escape anywhere in the
retained Go package. Its whole view is given identical bytes, length and
capacity and may only enter verified readonly consumers. Reads of scalar
index values, stock byte predicates and fixed-endian window consumers
do not expose backing identity; writes, addressing, unverified forwarding
and captures do not qualify. Error fields keep their existing singleton
identity, not just an equal message. The original test's subslice bounds
still run. The enclosing literal is evaluated at the original statement;
nil-started appends cannot mutate earlier or sibling storage but retain
their own potential length and allocation failures. Unknown effects keep
the previous order checks. This is not a lowering for writable static
array views, arbitrary error-typed fields or arbitrary list literals.
