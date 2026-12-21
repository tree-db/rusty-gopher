# TreeDB scalar_u8 scoring, purego implementation

[The TreeDB quantized graph scorer](https://github.com/tree-db/treedb/blob/22da88099fea4148bbf2580222b52508132bce8b/collections/column_vector_graph_quantized_scorer.go#L1934)
calls `vectorops.ScalarU8CenteredDot`. TreeDB's `ScalarU8CenteredCode` is
an **alias** of int16, not a new Go type. In the purego implementation, three
unchanged files prepare a borrowed query and score single or indexed rows.

The verifier copies complete original files from a checkout at
`22da88099fea4148bbf2580222b52508132bce8b` and checks their exact Git blob
IDs, go.mod and MIT license. It runs all five original roots in stock Go.
**Rust original-unit parity is not claimed.** The unmodified original test
file contains a package-level named-record allocation sink at line 6 which
the compiler does not admit. This is an explicit atomic refusal, not a pass.
No allocations, timings, SIMD dispatch, full-engine or real-query parity are
inferred from the production replay.

On Linux/amd64 with stock Go 1.26.3, Rust 1.93.1, Python 3.9+, and a C linker:

```sh
scratch=$(mktemp -d)
go build -p 1 -buildvcs=false -o "$scratch/go2rust" .
python3 -IB scripts/verify/treedb-scalar-u8/verify.py \
  --binary "$scratch/go2rust" --treedb /path/to/pinned/treedb --out "$scratch/proof"
```

The command runs offline. The output directory must not exist. It contains
the source slice, generated crate, original-unit diagnostic, mutation, and
per-input expected/Go/debug/release scores. The three-file result uses the
explicit Go 1.26.3 Linux/amd64 v1 heap/purego profile. Cargo builds offline with only pinned Rust tools and linker tools on PATH, a
fresh home, and no Go. Rust executables run with an empty PATH. The external Rust consumer names the generated alias itself.

The deterministic 742-record tape covers every single-byte query code,
extreme vectors, repeated rows, and dimensions up to 257. The independent
integer oracle computes the expanded dot product, not the production loop's
multiplication of centered values. Both consumers also check caller-owned
scratch, slice capacities, guard elements, bad row IDs, duplicate/reordered
indices, and fallback status. Changing the centering constant from 255 to
254 must change every row. Compile-time negative controls reject alias
chains, named scalar targets, generic/pointer/slice/uintptr aliases, erased
alias provenance and an effect/panic ordering hazard declared before the alias.
