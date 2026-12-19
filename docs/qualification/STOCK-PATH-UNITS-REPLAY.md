# Stock Path semantic units and examples

The unchanged Go 1.26.3 Path package now runs eight original semantic
unit roots and eight original stdout examples in Go-free Rust debug and
release. This adds original test execution to the previous production
replay, which already compares 18,461 Go/Rust records (145 original table
rows among them).

The Go-only allocation assertion TestCleanMallocs is explicitly
excluded with --omit-unit-root TestCleanMallocs, not rewritten or
silently skipped. The selection receipt identifies the callable, source
file, line, package and reason. The stock test passes in Go. The Rust
crate does not claim Go's allocation behavior. The two original Go
benchmarks are not native timing measurements.

The fixture additions are checked by type and source:
- An immutable test string row may pass a slice through a typed direct
  variadic string consumer that only uses it in range, len, or cap, or
  display it with an existing checked test diagnostic. Index writes,
  retaining the slice, and arbitrary calls are not proved safe.
- Read-only flat test error rows admit nil, existing exact standard
  errors.New singleton declarations, and recognized constant tagged
  scalar errors. Identity is preserved; constructor calls in the
  fixture, arbitrary initializers, and aliasing the table stay out.
- Bare %#q for an exact built-in string in a checked diagnostic uses
  Go's raw-quote rules or falls back to ordinary quoted output. No
  named Formatter dispatch or floating-point verbs were added.
- Explicit unit omission is allowed only in unit-examples mode. The
  original Go graph is checked first; retained references or ambiguous
  names fail closed. An unused verified standard runtime import needed
  only by an omitted body does not enable any runtime API in Rust.

Run ./scripts/verify/verify-stock-path-units.sh [candidate] with Go 1.26.3 Linux/amd64
and Rust 1.93.1. It verifies input SHA-256 hashes, all 16 native roots,
the exact omissions, deterministic file mapping, and negative mutation,
initialization and root selection controls. A separate failing test
compares the actual Go and Rust rendered lines over 13 raw quote cases,
mixing %#q and %02x in the same diagnostic as a regression for both
formatters. Set PATH_UNITS_OUTPUT to archive complete generated Rust and
the executed receipts.
