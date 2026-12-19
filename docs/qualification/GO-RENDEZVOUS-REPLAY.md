# Unchanged Rendezvous routing table replay

[The exact original Go package](../../upstream/dgryski-rendezvous-9f7001d) now
translates, including its original `TestEmpty`. The only additional module
file is harness metadata. The compiler carries the map, backing slices and
named hasher rather than replacing the package with a hand-written port.

The new scoped forms are package-declared first-order unary scalar function
handles, direct indexed scalar slice-field stores, and exact same-field
single-element appends under the existing heap profile. A direct receiver
binding and stable raw index can be staged without reading the slice header.
The callback finishes first; then the compiler reads the live header and
performs the store or append. An RHS that swaps backing is intentionally
observed. Nil and bounds faults on the destination do not erase RHS effects;
an RHS panic wins if both would fail. Other receivers, parallel assignments,
and address-backed indexes remain conservatively refused. This does not
add general closure lowering, arbitrary record field projections, or a
general panic-payload equivalence claim.

The complete [generated Rust crate](../../generated/go-rendezvous) is retained.

Run `./scripts/verify/verify-go-rendezvous.sh` with Go 1.26.3 and Rust 1.93.1 on Linux amd64.
The verifier rebuilds the exact original test in both Go-free Rust profiles,
compares 4,136 production observations and 11 chronology observations/profile
against optimized and non-inlined Go under the pinned heap-capacity flags,
and exercises a deliberately early header-read mutant. It includes duplicate
and raw-byte keys, different hash functions, and the existing `Remove` panic
behavior; it does not silently fix the upstream removal indexing bug.
