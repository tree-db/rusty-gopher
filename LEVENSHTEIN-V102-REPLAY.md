# Original Go Levenshtein package and tests, native Rust

The complete original [agnivade/levenshtein v1.0.2
package](https://github.com/agnivade/levenshtein/tree/51b298ff305e72cfd29166dccc3f9878e82f9fdc)
translates unchanged: the production file and the original test file have
individual Rust counterparts. Both original tests, `TestSanity` and
`TestUnicode`, run in Go and in Go-free Rust debug and release.
`BenchmarkSimple` is explicitly outside the executable test selection;
no timing or benchmark parity is claimed.

Run with Go 1.26.3 Linux/amd64/v1 and Rust 1.93.1:

```sh
./verify-levenshtein-v102.sh
```

No append capacity profile is needed. The script can use an exact
prebuilt compiler via `LEVEN_COMPILER`. It resolves the installed Rust
binaries before isolating the temporary homes. With rustup installed,
`./verify-levenshtein-v102-rustup.sh` also replays the verification with
the toolchain found only in the caller's home and both rustup overrides
unset. See the [original input
pins](upstream/levenshtein-v102/SOURCE.md) and the [complete native Cargo
source](generated/levenshtein-v102). Enabling the stdlib call ledger
records both actual `unicode/utf8.RuneCountInString` call sites without
changing the crate.

Two reusable proofs are used, not library-specific replacements:

- On the same unchanged `[]int` header from a dominating
  `make([]int, n+1)`, only `x[j]` and `x[j-1]` under the exact
  `for j:=1; j<=n; j++` loop are certified in bounds. Real backing
  writes remain visible. The proof extends through wrapping `+1`
  and already-proved scalar calls, not through side effects,
  reassignment, an arbitrary alias, or unproven arithmetic. The
  whole-graph sibling-order guard is only enabled when one operand
  contains such a proved call and a distinct sibling contains a
  proved counted read. A call merely consuming its own indexed
  argument leaves existing translations unchanged.
- A fresh private `[]rune(string)` can be consumed only via len,
  indexing, range, nil checks, and verified local header copies and
  swaps. It uses the existing raw Go UTF-8 decoder and preserves
  replacement runes one per malformed byte. Empty slices remain
  nonnil, and reads preserve NUL and valid Unicode scalars. Capacity,
  reslice, append, mutation, address, general calls, and escape remain
  outside this proof.

The verifier compares 66,320 nominal and 2,048 held-out pairs per
Rust profile against the pinned Go module and an independent Python
decoder/full-table distance calculation. Each tape row compares both
directions. Captured cases cover all single-byte pairs, malformed and
truncated prefixes, NUL, precomposed versus combining characters,
multiple scripts, and generated long fragments. Separate native
controls test actual local swaps and live loop writes. Fourteen
Go-valid non-admitted inputs fail before output, including ambiguity
hidden in another file. A mutant that skips two malformed bytes
changes a true distance of 2 to 1 and is caught.
