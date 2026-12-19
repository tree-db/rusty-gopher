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
