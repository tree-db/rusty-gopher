# TreeDB secondary-index byte-key radix sorter

TreeDB's [insert planner](https://github.com/tree-db/treedb/blob/3e2e07c9f90c9d5b360c0f7ece75107b1ec13171/collections/planner.go#L2589-L2604) calls this sorter before building a secondary index run. The verifier translates the entire original [sorter file](https://github.com/tree-db/treedb/blob/3e2e07c9f90c9d5b360c0f7ece75107b1ec13171/collections/planner_radix_sort.go) unchanged, not the planner or write path. The only newly accepted `SortFunc` shape is an exact `[][]byte` with direct stock `bytes.Compare`. It uses Go's pinned pdqSort control flow and the existing byte comparator without a new general callback ABI.

With Linux/amd64, Go 1.26.3 and Rust 1.93.1:

```sh
go build -o /tmp/go2rust .
python3 scripts/verify/treedb-secondary-radix/verify.py \
  --binary /tmp/go2rust --treedb /path/to/treedb --out /tmp/new-radix-replay
```

The verifier checks the donor Git blobs and production manifest. It adds a separate observer for stock Go and another for generated Rust. Original package-level units and integration tests in `planner_radix_sort_test.go` are outside this isolated source slice and aren't counted as run. No engine dependencies or fixtures are fetched. Optionally pass `--base-binary` built at `46c3faf6add5b43d740f07d2e4fb3ef163a0a885` to reproduce the atomic refusal at the `SortFunc` line.

An independent byte-sort and scratch-window oracle checks 124 lists, including every byte bucket, embedded NULs, empty keys, the 24/25 boundary, duplicated/prefix keys, and a recursive bucket that enters the depth-64 fallback. The observers verify original backing identities and tiny stable ties. A slot-123-only mutant detaches an identically tagged key; inverting its original tag byte proves the write must reach the original backing. The observers they do not demand stable ties from the Go fallback. Scratch capacity, reuse, growth, cleared live prefix, and surrounding poison entries are tested. Skipping the fallback changes exactly the designated deep-prefix case. Leaving the last live scratch entry uncleared trips the expected poison check. A separate mutant that clears the original scratch but returns a detached copy with identical length, capacity, and contents is rejected by writing through the returned view, observing the caller's original backing on reuse, and checking that growth does not alias it. Four stock-Go-valid comparator or layout variants still refuse atomically, including an explicitly instantiated unnamed slice whose actual operand is a named slice. A matched positive with an actual unnamed slice and an inline scalar sorter verifies both adapter manifest entries; byte-only output has no inline scalar marker. Builds are Cargo-offline on a Rust/linker-only PATH, runs use an empty PATH.

The byte-sort adapter uses the existing recursive sibling-order guard and follows typed calls into the adapter, including when a sort is called in another function. Opaque dispatch remains conservative. A detached sorter no longer affects sibling expressions containing a callback-free stock comparison, even through a separate typed helper. Three stock Go programs prove that a sibling side effect runs before a later bounds or division panic. Rusty Gopher refuses those ambiguous operands before output; the staged mixed comparator case stays valid.
