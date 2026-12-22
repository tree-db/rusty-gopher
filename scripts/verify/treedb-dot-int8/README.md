# TreeDB signed int8 dot product

The [HNSW cosine and inner-product branches](https://github.com/tree-db/treedb/blob/22da88099fea4148bbf2580222b52508132bce8b/collections/column_graph_hnsw_primitives.go#L841-L885) use this signed integer dot product before scaling node values. This gate translates two complete unchanged files: the API/scalar implementation and the portable fallback selected by the upstream `purego` build tag. It does **not** translate the caller, compare the scaled scores, certify SIMD, or measure allocations or performance in Rust. This is not the centered unsigned-byte scorer.

With a TreeDB checkout at the linked revision, Go 1.26.3 on Linux/amd64 and Rust 1.93.1:

```sh
go build -o /tmp/go2rust .
python3 scripts/verify/treedb-dot-int8/verify.py --binary /tmp/go2rust \
    --treedb /path/to/treedb --out /tmp/new-signed-dot-replay
```

The verifier checks all five Git blobs, runs the two untouched Go tests, and requires the current original Rust unit-mode refusal at `t.Parallel()` to be atomic. Neither test is counted as a passing Rust unit. The production manifest must list both originals and their source hashes. Cargo builds offline with just Rust and linker tools on its PATH; both resulting observers execute with an empty PATH. No upstream download is performed.

The same 65,596 cases reach the public production entry in stock Go and both Rust profiles. The oracle uses unbounded integers and a 256-term period, not the translated reduction. It covers every ordered signed-byte pair plus both orders of length truncation, nil and allocated-empty slices, repeated and nonuniform data, and sums on both sides of the signed 32-bit limits. Narrowing the generated return through signed 32-bit changes exactly nine records; the gate verifies *every* changed value by its modular residue, not just the count. No signed 64-bit overflow is asserted in this finite corpus. The replay directory retains all commands' stdout and stderr and the compact result.
