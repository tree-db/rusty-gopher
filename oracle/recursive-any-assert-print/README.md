# Single-result scalar assertions in direct Println statements

This lane accepts a single-value type assertion on the checked recursive
scalar payload representation when that assertion is the sole argument to a
direct `fmt.Println` statement. There is no other eager call argument whose
evaluation the assertion could reorder. The payload expression runs once.
The matching branch emits the same builtin scalar text rules as existing
stdout adapters; nil and a wrong concrete tag trap before any line from the
asserting statement. Actual bit-width identity matters independently of the
Rust backing type (e.g. a boxed Go `int64` does not assert to `int`).
Go builtin aliases such as `rune` use the canonical tag.

This is not general one-result assertions, imported/opaque dynamic types,
panic recovery semantics, or panic stack/process-status equivalence.
Wrong-tag controls compare the panic reason, preceding raw stdout and
failure, not Go's execution wrapper or Rust's backtrace.

Replay, on pinned Linux/amd64 Go 1.26.3 and Rust 1.93.1:

```sh
./verify-recursive-any-assert-print.sh /path/to/go2rust /new/evidence-dir
```

The untouched standard-library `container/ring` examples `Do`, `Move`,
`Link`, and `Unlink` now pass; the same generated crate also passes Len,
Next and Prev, for all seven original stdout examples in both Go-free Rust
profiles. The remaining eight original units pass in Go only: complete
suite generation still fails atomically on the original callback helper in
`ring_test.go`. The verifier keeps that boundary in view and checks selected
roots and repeat emission separately. One user-defined production command
checks raw byte text and exactly-once payload evaluation in both profiles.
Its stdout SHA-256 is
`7f2e392efa33c36aad5965f0df94b7af8f093d07dd31c5243d5f6388ccce180c`.
