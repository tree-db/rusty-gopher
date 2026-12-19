# Direct ordered `slices.Sort` replay

To run the checked-in Rust implementation and tests without Go:

```sh
cd generated/go-slices-sort-ordered
cargo test --offline --locked
cargo test --offline --locked --release
cargo run --offline --locked --release > /tmp/ordered-sort-replay.out
sha256sum /tmp/ordered-sort-replay.out
```

Expected output SHA-256:
`500e1ef16a57124806130984e3fb28373b8f8045bb30c1a31e29a43c78b70ba5`.
The output deliberately includes non-UTF-8 Go string bytes.

To rebuild the compiler, attest Go provenance, regenerate Rust twice and compare,
and replay the cross-language controls, run from the root:

```sh
bash scripts/verify/verify-slices-sort-ordered.sh
```

The qualification toolchains are Go 1.26.3 linux/amd64 and Rust 1.93.1.
[Original Go bodies](../../upstream/go-slices-sort-ordered/official/ordered.go)
are intact `sort.Ints` and `sort.Strings`; the surrounding certification
module and four test functions are replay glue, not files claimed to be
original Go package tests. The comparison covers 486 integer and 43 raw-string
windows, with every backing element printed, plus signed and unsigned
boundaries, operand call count, nil and non-nil empty slices, and named slice
conversion. All 25,440 output lines are compared byte-for-byte in each Rust
profile. The verifier also checks a reversed-sort mutation, out-of-scope
types/function values, a shadowed method named `slices.Sort`, call/trap
ordering refusal, and unrelated byte-capacity refusal newly reachable through
this adapter.

The generated method evaluates the argument once, borrows only its shared
live backing window, and uses Rust's in-place `sort_unstable`; it does not
copy a slice buffer or replace the header. Go's observable result here is
a total order over integers or string bytes. Equal values have no observable
distinguishing payload in this admitted subset. This is not the algorithm-
and callback-order claim of the separate `slices.SortFunc` adapter. Float
values (including possible NaN payloads and signed zeros), `uintptr`, defined
element types, and arbitrary generic function values are not admitted.

## Whole-package probe

Unchanged Go 1.26.3 packages passed their original Go suites. The same
predeclared production-only pilot flags (`--stock-stdlib --tests omit
--postprocess none`, without adaptive dependency flags) move the first
diagnostic past the `slices.Sort` calls:

| Stock package | Next first diagnostic |
| --- | --- |
| `net/url` | `internal/godebug` import |
| `path/filepath` | `internal/filepathlite` import |
| `regexp` | `regexp/syntax` import |
| `sort` | Generic `slices.IsSorted` call in `IntsAreSorted` |

None is a whole transpiled package. This measures one reusable operation,
not new coverage for four complete packages.
