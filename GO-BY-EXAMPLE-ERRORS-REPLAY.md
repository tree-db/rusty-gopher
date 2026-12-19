# Go by Example: Errors

The full [unchanged lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/errors/errors.go), Git blob `23d84c66d78e3be30d7840067c523a6eb362b2f5`, matched Go 1.26.3 stdout and stderr in default-mode, Go-free Rust debug and release. The [complete generated Rust crate](generated/go-by-example-errors) is tracked here. The verifier adds only a temporary module declaration and later removes the staged Go input.

This lane handles direct builtin `error` values in reviewed `fmt.Println` and bare `%s` `fmt.Printf` output without adding general dynamic `Formatter` dispatch. The controls cover nil and malformed byte output, distinct errors with identical text, wrapped identity via `errors.Is` and `errors.Unwrap`, and lexical operand effects. A panic during argument evaluation must not emit any part of the outer line for either printer; both helpers' earlier side effects still appear. Seven unproved cases refuse without emitting a crate. This is not a claim about arbitrary Go formatting patterns or broken stdout sinks.

The previously verified Strings and Runes crate and both Path profile crates emitted exactly the same bytes.

```sh
python3 -I verify-error-stdout.py /path/to/go2rust /path/to/pinned/gobyexample
```

The optional third argument saves the pristine emitted crates, raw stdout and diagnostics. See the [qualification summary](oracle/go-by-example-errors/proof/results.json) and [checksums](oracle/go-by-example-errors/proof/SHA256SUMS). The original is attributed to Mark McGranaghan under [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/).
