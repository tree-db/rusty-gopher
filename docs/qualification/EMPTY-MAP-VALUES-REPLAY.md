# Empty-struct set maps in native Rust

The transpiler accepts flat unnamed maps with an existing scalar key type
and exactly the unnamed zero-field Go type as the value, for example
`map[uint64]struct{}`. Values use the existing native zero-size Rust
record representation. The map runtime does not change. Nil/empty,
assignment aliasing, membership, deletion/clear and independently
mutable `maps.Clone` results preserve Go behavior.

The literal subset uses constant keys and zero-field struct literals,
including `map[uint64]struct{}{1: {}}`. Ordinary stores, lookups and
deletes may use runtime keys and evaluate their operands. Named and
nonempty record values, record keys and nested set maps are not newly
admitted. Ambiguous call/trap order is refused, including in a caller
that reaches a set through a normal Go helper.

Run the [native replay](../../scripts/verify/verify-empty-map-values.sh) with a built compiler
as its first argument (an optional second argument is the pre-fix
compiler). Pinned Go 1.26.3 linux/amd64 and Rust 1.93.1 are used. The
fixture checks 263 rows against both a Go run and an independent model in
Go-free Rust debug and release. It covers nil versus empty, signed and
unsigned boundaries, raw-byte string keys, existing named scalar keys,
alias mutation and shallow record copying followed by isolated set
cloning. A nil write must evaluate its host, key and value before
panicking. An aliasing Clone mutation must fail the record-copy check.
Unsupported types, dynamic literals and competing calls and
traps are verified as atomic refusals.

One practical use is TreeDB's [freelist metadata set][metadata] and its
[shallow transaction copy followed by a set clone][copy]. This replay
implements and tests the Go source shape, not TreeDB's whole freelist.

[metadata]: https://github.com/tree-db/treedb/blob/22da88099fea4148bbf2580222b52508132bce8b/internal/freelist/generation_v1_txn.go#L207
[copy]: https://github.com/tree-db/treedb/blob/22da88099fea4148bbf2580222b52508132bce8b/internal/freelist/generation_v1_metadata_reuse.go#L266-L267
