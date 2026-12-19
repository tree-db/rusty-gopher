# Unchanged Sortorder unit tests

The pinned Sortorder checkout at `edc3fa94c108b5d9a4ee8931e2920aea61647c87`
now provides all four original unit roots in native Rust debug and release.
The Go baseline also runs the three original comparison subtests. The tool
translates both original production files and the original test file
one-for-one, with no Go runtime in the generated Rust crate.

The original file is still typechecked with its four real benchmarks.
`--tests unit-examples` excludes executing the benchmarks, whose four names
remain in the selection receipt. That permits removal of their proven
private fixture graph (the builder, receiver type, and methods). Retained
declarations, including initializers and otherwise unreferenced declarations
that would still be emitted, preserve their dependencies. The named
`math/rand` binding is omitted only because no retained code uses it and
that ordinary package already initializes through the stock Go testing
closure. This feature does not skip arbitrary dependency initialization.

The second change renders an ordinary `[]string` with bare `%#q` in a
direct typed `testing.T` diagnostic. It applies Go's raw-quote rule to each
element or falls back to Go's ordinary byte-preserving quote. Formatting
reads the staged slice's live backing after all the arguments have run.
No named slice Formatter, production formatting, or timing claim is added.

Run `./scripts/verify/verify-sortorder-units.sh [go2rust]` with Go 1.26.3 Linux/amd64 and
Rust 1.93.1. The verifier checks original Go hashes, the exact selection
ledger, deterministic Rust emission, both native Rust test runs and a
wrong comparator caught by the unchanged test. Set
`SORTORDER_UNITS_OUTPUT` to a new directory to retain the complete Rust
crate and executed logs. The independent
`./scripts/verify/verify-sharp-string-slices.sh` and `./scripts/verify/verify-benchmark-fixture-graph.sh`
scripts validate the generic changes as separate boundaries.
