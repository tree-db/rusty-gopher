# Go by Example: String Functions

The [original example](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/string-functions/string-functions.go) is pinned at Git blob `a30752b5a305bb3012dbd5dcedb62a832fec1e26`. The local verifier supplies a `go.mod` but does not rewrite the lesson. Go by Example is attributed to Mark McGranaghan under [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/), as documented in the [pinned upstream README](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/README.md#license).

The new alias path erases only a verified unexported package `var` initialized directly by the stock `fmt.Println`. Every typed use in the parsed package must be an ordinary production direct call statement with discarded results, no spread, and admitted builtin scalar/plain slice arguments. Rebinding, taking the address, exporting or escaping the alias, function results, captured use, selected test use and linker aliases are not part of this subset. A single nonconstant operand with constant siblings can reuse the native plain-slice renderer without requiring a proof that the effectful operand is a local call. Other call groups retain the existing stable-header and trap/order proofs. No general first-class `fmt` alias or interface dispatch is added.

`strings.Replace` is byte-based for a nonempty pattern and uses Go rune boundaries for an empty pattern; malformed bytes are preserved in the result. `strings.ToUpper` uses pinned Go simple scalar casing, not Rust's expanding mappings. Each malformed source byte becomes a RuneError, while an encoded valid RuneError remains that rune. The new adapters are direct ordinary production calls on the authenticated stock package. The emitted output carries the pinned [Go BSD notice](licenses/go-1.26.3/LICENSE) and [patent grant](licenses/go-1.26.3/PATENTS).

```sh
bash verify-go-by-example-string-functions.sh /path/to/go2rust /path/to/pinned/examples/string-functions/string-functions.go
```

The verifier checks the unchanged command and its original manifest, three short independently authored commands (closed alias, Replace-only, ToUpper-only), raw stdout in Go and Go-free Rust debug/release, repeated deterministic emission, and eight atomic refusals on Go-valid inputs. An optional third argument preserves all pristine generated Rust for the unchanged lesson and the raw receipts.
