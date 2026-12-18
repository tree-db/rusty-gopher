# Original TreeDB MVCC semantic tests

Pinned TreeDB revision: `22da88099fea4148bbf2580222b52508132bce8b`.
Run `./verify-treedb-mvcc-units.sh /path/to/that/checkout [go2rust]` with Go
1.26.3 and Rust 1.93.1 installed. The offline Go test run also needs the
pinned `go.uber.org/goleak v1.3.0` in its Go module cache. Set
`MVCC_UNITS_ARCHIVE` to a new directory to keep the complete generated Rust.
No archive becomes visible at that path until all checks pass.

Go runs all ten original units with their actual package `TestMain`.
The native view contains the two exact production files and
`codec_test.go` with no changes. Explicit root selection runs three
of its original tests in both native Rust profiles:

| Original test | What it checks |
| --- | --- |
| `TestLogicalPrefixAndKeyVersionBounds` | For eight logical keys and three timestamps, both range constructions agree with exact byte prefix/equality checks across 384 comparisons. |
| `TestEncodedLengthMaximumBoundary` | Max-size and one-over keys with ordinary bytes and escaped zeros, plus range-bound construction at the boundary. |
| `TestTimestampExtremesSortNewestFirst` | Timestamps `1` and `MaxUint64` sort newest first, while zero is rejected by exact error identity. |

This is not the full native suite and does not implement Go's goroutine
leak harness. The full unchanged package is intentionally refused at
`TestMain`; the separate Go-only golden, fuzz, bench and leak test files are
excluded from the native view. Six remaining unit roots in the retained file
are explicitly omitted and recorded by name and source in the test
selection manifest. They still pass in the original Go test run. Their
blockers include random byte/uint64 generation, a static-array append view,
and compound read/call ordering. No timing claim is made.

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
