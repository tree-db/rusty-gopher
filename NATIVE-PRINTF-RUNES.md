# Statement-only literal fmt.Printf

The native emitter can lower a direct call to the actual standard
`fmt.Printf` binding when an ordinary function in a closed `package main`
discards the results. Its format must be a constant, with matching bare
`%c`, `%d`, `%x`, `%#U`, `%s`, `%q`, `%t` or `%%`. Operands are exact
builtin scalars; raw hexadecimal is restricted to unsigned builtin
integers other than `uintptr`. The shared byte formatter handles pure
formatting, including Unicode labels and malformed UTF-8. There is no
dynamic Formatter/Stringer dispatch, format-width syntax, captured fmt
function value, or observable byte-count/error tuple. Closed stdout needs
no Rust formatting library beyond the standard library.

The emitter stages all formatting operands before writing bytes. Multiple
operands must be stable locals/constants or direct same-package calls
over them. The preflight enables existing operand-trap, grouped-builtin,
and string-to-byte-capacity guards over the entire selected graph,
including an otherwise unrelated earlier helper.

## Replay

Use the unchanged [Strings and Runes lesson at 0383d41e](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/strings-and-runes/strings-and-runes.go).

```sh
./verify-native-printf-runes.sh /path/to/go2rust /path/to/strings-and-runes.go
```

The verifier checks the original Go source's exact Git blob and SHA-256,
Go/Rust stdout and stderr in debug and release, and a deterministic
scalar-format probe with malformed UTF-8 and lexical call order.
Seven separate valid Go controls must refuse without publishing output:
dynamic format, custom type, signed hexadecimal, observed return values,
an unrelated grouped builtin, observable dynamic byte capacity, and
sibling trap order. The harness uses an existing translator and pins Go
1.26.3 Linux/amd64 and Rust 1.93.1. It does not claim a general fmt
implementation or equivalence for failing stdout sinks.

## Verified result

The unchanged Strings and Runes lesson runs in default mode. Its Go stdout and stderr match Go-free Rust in both debug and release, including the 18-byte UTF-8 string, six runes and their byte offsets. The independent scalar oracle checks malformed raw and quoted bytes, argument evaluation order, signed/unsigned code points and hex, and output without a final newline. The seven Go-valid negative cases fail closed with no output crate. This is not a general formatting implementation or a conformance claim for broken output sinks.

The complete pristine [emitted Rust crate](generated/go-by-example-strings-and-runes), [qualification results](oracle/go-by-example-strings-and-runes/proof/results.json), [raw receipts](oracle/go-by-example-strings-and-runes/proof/receipts), and [SHA-256 inventory](oracle/go-by-example-strings-and-runes/proof/SHA256SUMS) are in the repo. The verifier's optional third path preserves the emitted crate and raw receipts. Its trusted local cache helper is used only if explicitly passed through `RG_NATIVE_PRINTF_GOCACHEPROG`; it is not needed in an ordinary standalone replay. The neighboring Recursion and heap-profile Slices output crates and the Slices default refusal remained byte-identical. Mark McGranaghan's original lesson is attributed under [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/).
