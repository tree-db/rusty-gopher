# Recursive test-helper argument frames

A direct, already-lowered private test helper can read the active test
handle and a plain unaddressed recursive pointer local while one sibling
integer expression invokes an ordinary named local function. The stable
pointer binding is transported as an identity, not snapshotted as field
contents. The nested invocation still runs before the helper enters. The
admitted surrounding arithmetic is wrapping addition/subtraction and
multiplication or unary minus; nested-call arguments themselves admit no
further call. The general trap and storage read checks still apply.

The pinned standard Go 1.26.3 `container/ring` tests `TestNew` and
`TestLink2` now join `TestUnlink` and `TestLinkUnlink`. The four original
units pass together in Go-free Rust debug and release, from two unchanged
Go file counterparts. Four other Go unit roots are explicitly omitted.

The replay verifies a nested observable invocation and subsequent helper
entry in order, refusal of a Go-valid second nested invocation, and that
mutating the emitted triangular-sum helper is detected by the original
`TestNew`. This does not expand general sibling ordering, callback
capture, arbitrary dereferencing, dynamic dispatch, or zero-value
recursive record allocation.

```sh
./verify-recursive-test-helper-snapshot.sh /path/to/go2rust /new/evidence-dir
```
