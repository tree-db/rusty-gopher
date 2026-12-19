# Stock Go UTF-8 original stdout examples

All **16** original examples in Go 1.26.3's [Unicode UTF-8 example
file](../../upstream/go-stock-utf8/unicode/utf8/example_test.go) now run in native
Rust debug and release. These are the original Go function bodies and stdout
contracts, not Rust rewrites. They exercise all 15 public UTF-8 functions,
including malformed input, out-of-range runes, byte widths, and the
append-to-existing-buffer path.

```sh
bash scripts/verify/verify-stock-utf8-examples.sh
```

The verifier first runs those 16 examples against the **full, unchanged Go
package**. It then creates an examples-only input view of the pinned toolchain:
the production file and example file are byte-identical, but the separate
`utf8_test.go` is not in the native input. Both regenerations must match
byte-for-byte. All 16 expected native test identities must run in each
offline Cargo profile after removal of the copied input and with no Go tool
on PATH. An intentionally corrupted expected-output vector has to fail.

An independent Go/Rust witness checks once-only operand evaluation,
invalid-code-point replacement, nil/empty and high byte values, literal
percent signs, switching between indexed and automatic operands, and repeated
formatting of a slice that a later argument modifies. A Go-valid numbered
format that leaves an operand unused still fails before publishing Rust.

## Exact formatting scope

The shared Example formatter gains bare `%c` for builtin integers and
bare `%v` for exact integer, boolean, and string values, plus default
single-argument `fmt.Println([]byte)` decimal-list rendering. A separate
bounded branch handles positional `%[N]d` and `%[N]s` and their ordinary
automatic versions. An integer or byte slice fits `%d`; a builtin string
or byte slice fits `%s`. It first stages all arguments left-to-right,
then uses the selected saved value or live slice header. An explicit index
sets the next automatic position to its successor. Flags, precision,
unused or invalid indices, and dynamic formatter methods are not supported
by this branch. It does not change production printf behavior.

This does not run the original UTF-8 **unit tests or benchmarks** in Rust.
The concrete next blocker in the full input is the benchmark-only
`strings.Builder` package initializer in `utf8_test.go:636`; going past it
also exposes different test diagnostics and local string-to-rune slice
requirements. See the separate [production replay](STOCK-UTF8-REPLAY.md)
for byte-exact API coverage. No performance claim is made for the Example
harness.

Set `STOCK_UTF8_EXAMPLES_OUT` to a new path to retain the complete generated
Rust crate, original source pins, and checked Go and Rust test inventories.
