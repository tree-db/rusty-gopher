# Stock slash-path production in native Rust

Both unmodified Go 1.26.3 production files and all eight public functions in
the standard `path` library now pass native replay. Rusty Gopher translates the
original [matcher](generated/go-stock-path/src/ported/path/match.rs) and
[lexical path algorithms](generated/go-stock-path/src/ported/path/path.rs)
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

    ./verify-stock-path.sh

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

All 17 original test/example roots pass in Go, including Go's allocation
test on clean input. These original test bodies are not claimed in Rust.
Native `--tests include` first requests explicit benchmark replay for
`BenchmarkMatch`. With that opt-in, it stops at the original `b.Run` call
in `path/match_test.go:90`; the current adapter supports only read-only
`B.N`, `ResetTimer()`, and `Fatal(string)`. Explicit `--tests unit`
cannot select an external test file yet. Other paths in the same upstream
suite use dot imports, `testing.AllocsPerRun`, or `b.Loop`.
Extracted table rows and independent native tests do not replace that
original harness or establish Rust allocation parity.
