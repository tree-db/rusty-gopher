# Why exported codec pointers need real package initialization

After string-to-byte `copy`, untouched Go 1.26.3 `encoding/base32` and
`encoding/base64` first stop on `StdEncoding = NewEncoding(...)` (lines 87
and 119). Constructor-only ports are not evidence for these package bindings.

The Go declarations create two distinct allocated `*Encoding` values in
base32 (`StdEncoding`, `HexEncoding`) and four in base64 (`StdEncoding`,
`URLEncoding`, `RawStdEncoding`, `RawURLEncoding`). The base64 raw
initializers call a value-receiver `WithPadding` through the initialized
pointer, copy the fixed encode/decode tables and flags, change that copy's
padding, then return a fresh pointer. `NewEncoding` itself writes the arrays
and padding field, can panic on length, forbidden CR/LF, or duplicate
alphabet bytes, and does not simply return a constant record literal.

The [unaltered-library Go probe](../../oracle/unsigned-neg/globals/public-codec-globals.go.in)
shows why treating an exported binding as readonly or the whole graph as
lazy can change output:

| Observation | Confirmed in pinned Go |
| --- | --- |
| External code takes `&base32.StdEncoding`, reassigns it to `HexEncoding`, and retains two previously saved aliases. | New read `CO======`; the saved aliases still read `MY======`. Same binding and same object are separate concepts. |
| External code assigns `*saved = *other` even though every `Encoding` field is private. | The second saved alias observes the write. |
| External code overwrites the object behind base64 `StdEncoding` with the URL encoding before the first source read of `RawStdEncoding`. | The saved aliases return `-_8=`; the independently initialized raw standard still returns `+/8`. Calling `WithPadding(NoPadding)` lazily on the mutated standard returns `-_8`, an observed mismatch. |
| External code writes nil to base64 `StdEncoding` through its address. | The public binding is now nil; the previous pointer stays alive and usable. |

The separate [initialization probe](../../oracle/unsigned-neg/globals/eager-unused-panic.go.in)
shows that an unused initializer prints and panics before `main`. Rust's
lazy thread-local object is not equivalent to a package initializer merely
because the slot is never assigned in the current source tree.

A small sound readonly **binding** plan would need a private unaddressed
slot, a typed proof of no rebindings, and either eager initialization with
the original package dependencies or a proof that postponing this exact
initializer cannot be observed. It would clone the existing pointer handle
and preserve shared mutable backing, not clone the record. A thread-local
version would also need a proven single-threaded execution boundary; it is
not a general package-global API. The stock codec slots fail the first
condition. Translating these as standalone libraries cannot assume that
future callers won't take their addresses or reassign them.

The honest next codec step is therefore a real addressable global slot plus
eager, once-per-program initialization (using the typed initialization
dependency order, including reads in same-package constructor bodies).
Qualify with an imported consumer, alias and nil rebindings, package startup
order and unused-panicking initializer. A write to the binding must not
overwrite the saved pointee. A narrower private-only feature would leave
both real codecs blocked, so this increment deliberately leaves globals
fail-closed and widens integer support instead.
