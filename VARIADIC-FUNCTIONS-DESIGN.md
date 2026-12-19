# Go by Example: Variadic Functions

Candidate scope: direct stock `fmt.Print([]int, string)` expression
statements in ordinary production functions only. The exact typed stock
function, builtin parameter representations, no ellipsis and ignored
`(n, error)` are required. An interface box, defined slice/string,
other argument pattern, result use, or nested/retained callable is not
admitted. Ordinary `...int` construction and expansion remain the
existing compiler behavior.

The two operands are evaluated exactly once before rendering. The slice
header keeps its backing, so writes to an element by a checked sibling
call are visible in the formatted output. Existing stable-local checks
protect header rebinds, traps and borrow lifetimes. Output uses an existing
integer-slice renderer, followed by the exact string bytes: no inserted
separator (one operand is a string) and no newline. The specialized writer
flushes before returning; it doesn't claim ignored I/O error, broken-pipe
or concurrent stdout behavior. Prior slice `Println` is unchanged.

`verify-variadic-functions.py` pins Go by Example source bytes from commit
`0383d41ee84bd75e07cd5603944af1613477f421`; the earlier baseline refused
at line 13. The verified replay includes the entire original, selected
nil/empty/spread/body-alias controls, and exact raw bytes before a bounds
trap. The live child runs without exiting or reaching a newline, so the
missing-flush mutant is not rescued by process-exit flush.

## How to replay

```sh
python3 verify-variadic-functions.py /path/to/go2rust /path/to/pinned/examples/variadic-functions/variadic-functions.go
```

The [unmodified lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/variadic-functions/variadic-functions.go) passed against Go 1.26.3 in native, Go-free Rust debug and release.
All three emitted stdout SHA-256 `b5d30654002f42df75c80c1591196a58f0d384a803c8971666797dce8889dfe0`.
The complete pristine [emitted Rust crate](generated/go-by-example-variadic-functions) is tracked here. The verifier creates a local module declaration around the pinned original file, not a modified lesson. It also checks repeated output and a same-crate String Functions alias/casing plus slice Print, raw stdout before traps, nine Go-valid fail-closed calls, and an independently witnessed live stdout flush. The live mutant completes its write but withholds bytes when the flush alone is removed.
The inherited String Functions lesson still produces exactly its prior stdout and archived generated Rust.

See the [exact replay receipt](oracle/go-by-example-variadic-functions/proof/results.json) and [checksums](oracle/go-by-example-variadic-functions/proof/SHA256SUMS). Mark McGranaghan's original is attributed under [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/).
