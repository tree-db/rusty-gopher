# Original stock cmp examples using canonical NaN

These are both full Rust crates emitted by the transpiler, without build
outputs. `generated/selected-cmp` contains the unchanged Go 1.26.3
`ExampleOr`, `ExampleLess` and `ExampleCompare` compiled to native Rust.
`generated/nan-constructor` is the standalone exact-bit oracle carrier.
The first example already passed; `ExampleLess` and `ExampleCompare` are
new. The selected examples pass in Go and in Go-free Rust debug and release.
The raw constructor bits are `7ff8000000000001` in all three runs.

The pinned inputs are [cmp.go](https://github.com/golang/go/blob/go1.26.3/src/cmp/cmp.go),
[cmp_test.go](https://github.com/golang/go/blob/go1.26.3/src/cmp/cmp_test.go) and
the canonical constant in [math/bits.go](https://github.com/golang/go/blob/go1.26.3/src/math/bits.go),
under the [Go license](../../licenses/go-1.26.3/LICENSE) and
[patent grant](../../licenses/go-1.26.3/PATENTS). Exact input hashes, named
native results and omitted roots are in `REPLAY.json`.

Run `scripts/verify/verify-stock-cmp-nan-examples.sh BASELINE CANDIDATE NEW_OUTPUT`
with Go 1.26.3 linux/amd64 and Rust 1.93.1. The baseline incorporates the
stock selected-example fixture proof (#335 or #336) but not this adapter.
The runner compares both checked-in Rust trees and the receipt byte for
byte against a new replay. It also checks that existing cmp production and
ExampleOr output remain unchanged and that the whole suite, the sorting
example, and a mixed request including that example still refuse atomically.
This is not support for the full original cmp suite or arbitrary NaN
payload propagation through Go arithmetic.
