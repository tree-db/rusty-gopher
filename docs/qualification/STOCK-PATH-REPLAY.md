# Stock slash-path production in native Rust

Both unmodified Go 1.26.3 production files and all eight public functions in
the standard `path` library now pass native replay. Rusty Gopher translates the
original [matcher](../../generated/go-stock-path/src/ported/path/match.rs) and
[lexical path algorithms](../../generated/go-stock-path/src/ported/path/path.rs)
rather than implementing replacements for those algorithms. This is
slash-separated `path`, not OS-specific `path/filepath`. The production source
selection uses the existing pinned Linux/amd64 Go heap profile because
`Join` uses Go's `append`. Actual Go output was checked with normal and with
the pinned heap flags.

The new operations are typed calls to the stock `internal/bytealg` byte
searches used from a selected standard source package and the public
`unicode/utf8.DecodeRuneInString`. Search reads raw bytes without copying the
string. The rune decoder reuses the generated runtime's UTF-8 cursor, returns
width zero for an empty string, and advances one byte on malformed input.
Admission activates the existing graph proof for separate unmodeled capacity
observations and checks potentially trapping operands against sibling calls,
including when the adapted call is hidden in a selected helper. A staged
caller keeps the call outside the trapping expression.

    ./scripts/verify/verify-stock-path.sh

The comparison covers 18,461 records in both Go-free Rust profiles, including
all 145 cases mechanically extracted from the unchanged Go test tables. An
independent lexical and restricted ASCII expression oracle checks another set
within those records; 14,261 rows have expected values independently or from
the original tables. The remaining raw-byte/malformed and multi-rune glob
results compare directly to real stock Go, not to a substituted regex.
Three direct native integration tests also check error identity, path and
slice alias preservation, and rune-by-rune matching. A deliberate first-for-last
byte-search mutation fails the native assertions. The new standalone rune
adapter is checked separately, including empty input and one evaluation of
its argument. A mixed native test also checks that the cursor composes with
existing shared string views from `strings.Cut`.

## Scope of the public sentinel and original tests

An error from ordinary invalid patterns is the same default `ErrBadPattern`
object, not just a string with the same spelling. The native caller tests
compare the actual shared `Rc`; a separately allocated error with the same
text is different. Like existing admitted Go package globals, this emitted
binding is read-only. An ordinary Go external caller can rebind
`path.ErrBadPattern` and subsequent `Match` calls then return its replacement.
The Go comparator demonstrates that fact (`false true false`). That writable
Go binding, its address, and arbitrary exported reassignments are **not**
part of the native translation/ABI claim.

All 17 original test and Example roots still pass in Go. **Eight now run
as native Rust tests**: every root in the unchanged original
[`example_test.go`](../../generated/go-stock-path-examples/src/ported/path/example_test.rs),
using the Go file's own stdout comments in debug and release without Go.
The verifier selects that complete file in a private scratch GOROOT. Neither
production file is changed; both native production counterparts match the
original production replay byte for byte. The
[selection receipt](../../oracle/stock-path-examples/selection.json) pins all five
files and records every unselected root.

    ./scripts/verify/verify-stock-path-examples.sh

The compiler's ordered Example output supports unadorned `%q` for built-in
strings through the existing Go byte-quote renderer. A standalone direct
`fmt.Println` can consume one `(bool, error)` call on the plain-error
profile, evaluating it once and preserving its earlier output. The
independent controls cover nonnil error text, raw invalid UTF-8, and
argument order; a changed generated `Join` is caught by the real
`ExampleJoin`. Other tuple shapes, tagged errors and named-string formats
are outside these narrowly admitted routes.

Nine unit tests (including the Go allocation test) and two benchmarks
still do not run natively. Whole-package `--tests include` first requests
benchmark replay for `BenchmarkMatch`. That opt-in stops at the original
`b.Run`; it supports only read-only `B.N`, `ResetTimer()` and
`Fatal(string)` in this mode. Explicit `--tests unit` cannot select an
external test file. The extracted table cases and independent native checks
remain separate from original unit-test execution or allocation parity.
