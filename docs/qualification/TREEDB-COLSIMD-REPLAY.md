# TreeDB's portable column kernels in Rust

Rusty Gopher translates the entire production package selected by TreeDB's
existing `purego` tag. The unchanged `colsimd.go` and `dispatch_generic.go`
map to their own Rust files. This includes column masks and indices, bitmap
intersection and population counts, and signed/unsigned scalar aggregates.
It does not include the default amd64 SIMD dispatch, ARM dispatch, or assembly.

The only new operations are typed direct calls to the Go standard library's
`math/bits.OnesCount64` and `math/bits.TrailingZeros64`. They lower to
Rust `u64::count_ones` and `u64::trailing_zeros` and return the target Go
`int` (`i64`). The latter returns 64 for zero. The compiler uses Go's
actual package-scope function identity, not the spelling of an import
alias; a same-named local package stays ordinary Go. The existing bit-count
guards still exclude mixed calls and an observable trap, sibling aliased
reads without a proof, and unmodeled dynamic byte-slice capacity.
Folded constants cannot activate those guards because they emit no Rust
adapter calls; an emitted dead logical operand still activates them.

## Source and evidence

The complete [original package subtree](https://github.com/tree-db/treedb/tree/22da88099fea4148bbf2580222b52508132bce8b/internal/colsimd)
is at TreeDB commit `22da88099fea4148bbf2580222b52508132bce8b` (package
tree `87c08a338b1d9f8cdbeece0020e055c7f2d6857b`). The verifier checks
its path inventory and file hashes from a verbatim local copy, including
excluded architectures and the original test sources. Its scratch Go
module has the upstream module path and Go directive, without the rest
of TreeDB's dependency graph: this pure-Go package uses only the standard
library. The tracked generated Rust was emitted from the original TreeDB
checkout and must also match fresh output from this isolated mirror.

- All nine original `purego` unit roots pass in Go. **Zero original unit
  roots are claimed native.** The full native test translation refuses at
  `colsimd_test.go:227`: the scoped legacy RNG lowering does not admit
  `rng.Uint64()`. Individually selecting one of the five Intn-only
  original roots still leaves the ordinary `makeDensityBitmap(rng)`
  helper in the graph; passing its RNG handle is refused at line 299.
  No original source was rewritten and no RNG was replaced.
- An independent 2,048-record corpus matches the original Go package
  byte-for-byte in Rust debug and release. It includes in-place aliased
  bitmap intersection, zero and dense/sparse words, word-edge limits,
  prefilled/nil result slices and capacity, masked matches, unaligned
  little-endian input, and signed and wrapping aggregates. The corpus
  catches both a wrong population count and a wrong trailing-bit index.
- Separate directed controls compare real alias and same-name local calls,
  zero/top-bit/max inputs, folded-constant guard scope, and Go's actual
  side effect before a divide panic. The translator refuses both an inner
  mixed trap and an emitted dead short-circuit RHS activating the same
  unsafe graph. The Rust replay runs without Go in the tool PATH.

Run `./scripts/verify/verify-treedb-colsimd.sh [go2rust]` on Go 1.26.3 Linux/amd64
and Rust 1.93.1. This qualifies portable package production only, not
native tests, SIMD parity or Rust performance.
