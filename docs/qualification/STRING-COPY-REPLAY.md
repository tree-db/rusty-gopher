# Copying Go strings into existing byte slices

Rusty Gopher handles the Go builtin `copy(dst, srcString)` for supported
`[]byte` and named byte-slice and string types. It writes
`min(len(dst), len(srcString))` **bytes**, returns that count, and does not
change the destination header, allocate a new backing, or write past its
current length. Nil and empty destinations return zero. Other aliases
see the writes, including views of fixed array fields. A truncated
multi-byte character or invalid UTF-8 is copied byte for byte.

The Rust emitter stages the evaluated slice header and string before it
borrows the destination bytes. Literal and constant strings use static
bytes directly; a dynamic string uses its existing immutable byte view.
Neither path creates `[]byte(srcString)` or asks for an append profile.
Potentially order-sensitive reads, effects and bounds traps mixed with
other operands remain rejected. Calls to ordinary functions named
`copy` and slice-to-slice copy are unchanged.

## Runnable evidence

```sh
cargo test --offline --locked --manifest-path generated/go-string-copy/Cargo.toml
# Pinned Go 1.26.3 / Linux amd64 and Rust 1.93.1:
bash scripts/verify/verify-string-copy.sh
```

The [unchanged base32/base64 constructors](../../upstream/go-string-copy/) and
their adjacent types and constants are compiled to the [complete Rust
crate](../../generated/go-string-copy/). Four independent Go test roots also
translate into that crate. These check exact offsets, empty and nil
behavior, named types, argument rebind and alias effects, and shadowed
names. The verifier runs these in both Rust profiles with neither Go in
PATH nor the staged Go source available.

For each profile, **2,566 exact rows** agree across Rust, Go and a separate
Python byte oracle: 518 constructor inputs (full encode and decode tables
or rejection), and 2,048 copy, capped-window and backing checks. The Go
oracle also checks that the isolated declarations agree with the complete
original standard library. A lost-write mutant that returns the right
count fails a generated unit test. Separate real Go cases show a read
observing a sibling copy, and an ordered string-producing call running
before a sibling integer divide trap. Both cases fail closed in the
compiler rather than using eager Rust evaluation. The preallocated
release allocation check observes zero allocations per dynamic and
literal copy in Go and Rust; it does not claim execution-speed parity.

The two **complete, unmodified stock packages** advance past both real
string copies; neither is a full Rust port at this compiler revision.
With the existing explicit `internal/byteorder` dependency for base64 and
the pinned profile for `slices.Grow`, their first blocker is the pointer-valued
`StdEncoding = NewEncoding(...)` package initializer at base32 line 87
and base64 line 119. The new builtin does not lower those initializers.

## Independent capacity guard

Admitting the direct string-source copy also activates the existing
whole-graph proof for any other dynamic string-to-byte-slice conversions,
including a selected dependency or when the copy appears only in a test.
A returned and mutated conversion of 3 or 11 bytes has capacity 8 or 16
under both pinned Go profiles, not length-as-capacity. The compiler refuses
these exposed conversions without output rather than guessing a capacity.
Contents-only conversions such as `len([]byte(s))` or a direct conversion
used as the **source** of another copy still work. To choose the destination
capacity explicitly, use `dst := make([]byte, len(s)); copy(dst, s)`.
Replay with [verify-string-copy-capacity.sh](../../scripts/verify/verify-string-copy-capacity.sh).
