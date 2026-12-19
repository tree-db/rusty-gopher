# Opt-in closed byte windows

The default prefix proof does not change. This experimental pass is
selected explicitly with `--prove-closed-byte-windows` on one module
package under the pinned Go 1.26.3 Linux/amd64 purego heap profile.
It removes only bounds traps that it proves cannot occur, never writes
to backing memory, and does not remove the Rust bounds checks themselves.

- Track local nonescaping byte headers by typed binding, with a known
  lower bound on len and affine facts of the form n = len(header) + c.
  Enter a loop with an invariant only when the initial state implies it
  and every analyzed fallthrough backedge preserves it. Intersect branch
  facts at joins. A checked constant suffix consumes its exact length.
- For block size B a power of two and n >= B, on the pinned signed int
  domain, B * floor((n-1)/B) + ((n-1) & (B-1)) = n-1. The related
  last-block offset is therefore n-B without an overflow. A positive-step
  counter has a separately checked upper bound and no unrelated writes.
- A private leaf may inherit a minimum only if every typed use is a
  direct, checked call and all of those argument windows have a bound.
  An otherwise plausible caller cannot grandfather an unchecked caller.
  Escaped or captured headers, unmodeled jumps, and an unresolved tail
  calculation do not gain facts.

If a shape needs unmodeled control flow or a wider proof, retain the
compiler refusal. Leave that boundary in Go or provide a separately
validated handwritten Rust counterpart; do not bypass bounds or ordering.
