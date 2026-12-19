# Slice-valued map entry semantics

Map reads and assignments now admit an ordinary one-layer slice of supported
scalar values, including locally defined scalar element and key types. A map
entry copies the Go slice header and shares its backing. Re-reading an entry
gets its previous stored length, capacity, and nilness even after an append
extends a separately held header. Replacing or deleting the entry does not
mutate the old backing, and an entry storing nil differs from an absent key
via comma-ok. Normal map aliasing and the deterministic permitted range order
remain unchanged. The Rust `Map` and `Slice` runtimes are unchanged.

This supports defined maps with value methods as well as ordinary maps. For
now map literals require constant keys and nil or unkeyed slice literals
with constant elements; local `make` and runtime indexed writes take ordinary slice
values. Defined slices as entries, multi-dimensional values, float keys,
mutable global maps and generic specializations outside the proof are refused.

`./scripts/verify/verify-slice-map-values.sh` compares 8,274 deterministic Go/Rust rows
in debug and release, including opposite nilness, shared write-through,
capacity and length, view offsets, map replacement, deletion, and nil-map
write traps. It rejects a deep copy mutation and eight out-of-scope programs.

Whole-package probe: the unchanged Go-trigram commit
[`79ec494e1`](https://github.com/dgryski/go-trigram/tree/79ec494e1ad015aca936154d0eacd715623c1b40)
uses `Index map[T][]DocID`. With the explicit Go 1.26.3 Linux/amd64 heap profile, both production-only
and selected original unit graphs advance from that type declaration to `trigram.go:192`, where a
parallel indexed swap has a projected slice-field destination. All three
original tests pass in Go; no whole Go-trigram crate or original test runs in
Rust yet. Parallel field assignments and the struct-based `sort.Interface`
consumer require separate general-purpose proofs.
