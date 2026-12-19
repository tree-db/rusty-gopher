# Unchanged natural-sort v1.0.0

The complete original [maruel/natural v1.0.0 tree](https://github.com/maruel/natural/tree/43ad3fe5fd87502a0672a9dc2e03d43987ca7617)
is pinned and unmodified. It compares byte strings by digit runs and
sorts a named slice with the previously admitted concrete sort callbacks.
The production Go file and both test files travel through the normal
deterministic CLI to distinct Rust counterparts. Both original unit roots
and the original external stdout Example run in Go and Go-free Rust
debug/release. Five original benchmark roots remain explicitly unselected.

## Reusable support added

- Exact imported `strconv.ParseUint(s, 10, 64)` with compile-time radix and
  width: Rust checked arithmetic implements the unsigned boundary without
  transcoding input. Go rejects an invalid byte before its own digit
  overflow check, but if a valid digit already overflows it returns a
  saturated number before reading later bytes. The adapter preserves that
  order, the result, nilness, and the exact byte-quoted error text. It
  doesn't support dynamic parameters or add a structured `NumError`
  model; the existing legacy guard still refuses `errors.Is` and
  `errors.Unwrap` in the parse graph. The decimal and unchanged hex
  adapters share the existing error ABI: distinct failed parse calls
  retain distinct identity, and a copied error retains its identity,
  including when the graph also uses tagged errors.
- Private local constant `[][N]string` tables in ordinary original Go
  unit bodies, with (1 ≤ N ≤ 32) and direct range use. Native slices
  contain ordinary Rust value arrays. Each range row is copied before test
  code can use it. There is no general new support for slices of arrays:
  aliases, escapes, captures, nested containers, nonconstant literals,
  and writes into the original table remain unqualified. Selection of a
  table test turns on the same typed operand-order check used by the
  decimal adapter. Both freshly admitted graphs also reject dynamic
  string-to-byte conversions that expose spare capacity.

## Replay

Run `./scripts/verify/verify-natural-v100.sh` with Go 1.26.3 linux/amd64 and Rust 1.93.1,
or pass the exact built compiler. The script pins every original Git blob
and reconstructs the canonical source tree before translation, generates
each scope twice, checks the original root-selection receipts, and runs all
native tests in a Go-free environment. The heap profile is explicit; this
is not a claim about Go allocation counts or speed.

Independent Go and Rust callers agree on 17,506 rows per Rust profile:
9,281 bidirectional natural comparisons (text/raw bytes, leading zeros,
long decimal components, ties, and mixed groups) and 8,225 direct decimal
parser observations (value, exact error text, signed and prefixed inputs,
the unsigned ceiling, early overflow, and malformed UTF-8). A faulty
numeric comparator must fail an unchanged original test. Go-valid refusal
controls check local table misuse, unsupported parameters, and operand
ordering, and grouped nonconstant builtin callees that ordinary
dispatch cannot lower; deliberately folded syntax must not activate
the adapter.
A separate Go/Rust control combines tagged-string errors, decimal and hex
parsing, nilness, identity, and exact syntax/range messages; both native
profiles must match the pinned Go transcript byte for byte.

Set `NATURAL_REPLAY_OUT=/new/directory` to retain the upstream snapshot,
complete generated Rust crates, independent caller sources and proof logs.
