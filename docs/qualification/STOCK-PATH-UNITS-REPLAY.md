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

## Unfiltered test controls

The default backend's `unit-examples` runner reads `RG_TEST_SHORT` for an
original selected unit that directly calls standard `testing.Short`.
An unset setting and `0` select normal mode. `1` selects short mode. Other
values fail before the unit body runs. A direct `Skip` on a selected
unit's own standard `*testing.T` logs the reason and ends the unit body. A prior test
failure still fails the unit. Deferred execution, forwarded test handles,
and nested skip calls require Goexit semantics outside this admission.

Cargo reports the Rust wrapper's result. Set `GO2RUST_LEGACY_TEST_RECEIPT`
to a fresh file path to also capture the actual Go unit status for
these roots. Each tab-delimited `go2rust-legacy-test/v1` record contains
hex-encoded package, source path and original test name, followed by
`PASS`, `SKIP` or `FAIL` and the reason bytes in hex. The reason omits the
final log newline, and `-` indicates no skip reason. The structured
record distinguishes a Go skip from a log that happens to look like one.

Run `python3 -IB scripts/verify/verify-legacy-test-control.py [candidate]
--evidence [new-directory]` with the pinned tools. The independent unit
compares the one-worker branch, two-worker early return, repeated worker
queries and true short skip in native Go and in Go-free Rust debug and
release. Unfiltered stock `path` passes all 17 original roots natively.
The same input translates past `testing.Short` and `T.Skip` and stops
at `path/path_test.go:89:13`, where the `AllocsPerRun` callback calling
`Clean(test.result)` lacks an allocation proof. The unfiltered command
produces no Rust product or original Rust allocation measurement.
