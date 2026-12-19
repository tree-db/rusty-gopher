# First unchanged Ring unit roots

The pinned stock Go 1.26.3 package's original `TestUnlink` and
`TestLinkUnlink` pass in Go and Go-free Rust debug/release. No code or
fixtures from the two upstream tests were changed. The named-unit manifest
selects these two units and expressly excludes six others. Standard-library
`ring.go` and `ring_test.go` both have deterministic Rust counterparts.
For this selection only the ordinary unreachable private debugging function
`dump` is omitted after the complete source has type checked; the actual
assertions and called `verify`, `makeN`, and `sumN` remain emitted.

Changes enabling the original tests:

- Reuse the existing proved synchronous recursive-payload method callback for
  an exact direct method statement inside a helper. The existing callback
  analysis permits the lexical counter/sum captures and continues to reject
  capture of the active `testing.T`. No general helper closure permission.
- Within such an admitted callback, lower an exact builtin-int local
  `+=` of the same exact-int assertion on a lexical scalar-any value. Check
  its tag before committing the wrapping add; no fields, callable operands,
  addressed locals, or widened assertion positions.
- Preserve Go's call-first observation for the checked same-handle recursive
  comparison shapes (method/edge, method/stable handle, method/method).
  The arguments are plain nontrapping lexical integers or constants. The
  reversed or effectfully based cases remain outside that proof.
- Render bare `%p` for exactly supported recursive pointers in test
  diagnostics, using the actual backing allocation address. A same pointer
  prints the same address, independent live allocations differ, and nil is
  `0x0`. Addresses do not match numerically across separate processes.

The oracle verifies both native modes, deterministic selection/emission,
side-effect order, wrapping accumulation, diagnostic identity, refusal of
a captured handle and unproved reverse order, and that a generated-code
mutant skipping the sum update fails the original test. It does not claim
a full Rust suite, named or open any assertions, arbitrary recursive graph
captures, or portable address bytes. The full include mode still meets an
untouched debug-only `fmt.Printf` before original unit emission; named
`TestNew` reaches a separate sibling-snapshot proof at its nested `sumN`
call.

```sh
./verify-recursive-ring-units.sh /path/to/go2rust /new/evidence-dir
```
