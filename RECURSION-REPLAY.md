# Go by Example: Recursion

The [unchanged Go lesson](https://github.com/mmcgrana/gobyexample/blob/0383d41ee84bd75e07cd5603944af1613477f421/examples/recursion/recursion.go), Git blob `17d9c1dce8b63f29b547ddf67b9efc615690a5ae`, prints factorial(7) = 5040 and Fibonacci(7) = 13. Both lines matched exactly in pinned Go and Go-free Rust debug and release. The verifier creates a local module declaration around the original file. See the complete [emitted Rust crate](generated/go-by-example-recursion).

The new lowering admits a closed, nonescaping one-argument local `int -> int` recurrence with a nonnegative constant threshold. Below it the base returns the input or a literal. Otherwise, two direct self-calls visit strictly smaller arguments or constants already in the base case, then combine using Go's signed wrapping addition. Explicit Rust continuation frames preserve the order of the two branches without consuming a native call frame at each level. This does not add general effectful, first-class, or mutually recursive closures, memoization, or a performance claim.

The oracle also exercises a renamed recurrence with exactly-once input evaluation, signed addition wraparound, both signed endpoints, and a 65,536-deep chain under a 512 KiB Rust process stack limit. The 10 Go-valid refusal inputs produce no output crate. The inherited Variadic Functions generated Rust is byte-identical.

```sh
python3 verify-recursive-int-recurrence.py /path/to/go2rust /path/to/pinned/gobyexample
```

See the [verification receipt](oracle/go-by-example-recursion/proof/results.json), [raw outputs](oracle/go-by-example-recursion/proof/receipts), and [checksums](oracle/go-by-example-recursion/proof/SHA256SUMS). The original is attributed to Mark McGranaghan under [CC BY 3.0 Unported](https://creativecommons.org/licenses/by/3.0/).
