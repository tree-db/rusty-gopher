# Go geometry: planar points and rectangles

The deterministic compiler now translates the complete, unchanged
[`github.com/golang/geo/r2`](https://github.com/golang/geo/tree/b8a198b3c3177c46fe561c0de25393107c3e0124/r2)
package and its same-package test suite. The real rectangle operations depend
on `r1.Interval`; the compiler also translates the two original production
files of that package, at the same pin. The upstream files and their hashes
are in [upstream/geo-r2](../../upstream/geo-r2/) and [upstream/geo-r1](../../upstream/geo-r1/).
No code or expectations in those files were changed.

| Untouched Go input | Full generated Rust |
|---|---|
| `r2/doc.go` | [doc.rs](../../generated/geo-r2/src/ported/r2/doc.rs) |
| `r2/rect.go` | [rect.rs](../../generated/geo-r2/src/ported/r2/rect.rs) |
| `r2/rect_test.go` | [rect_test.rs](../../generated/geo-r2/src/ported/r2/rect_test.rs) |
| `r1/doc.go` | [doc.rs](../../generated/geo-r2/src/ported/r1/doc.rs) |
| `r1/interval.go` | [interval.rs](../../generated/geo-r2/src/ported/r1/interval.rs) |

`--package ./r2` selects production dependencies but not their tests. The
manifest reports `r1/interval_test.go` as not selected. [The r1 replay](../../scripts/verify/verify-r1.sh)
still runs all 12 independently. This result covers r2 and its dependency
closure, not other golang/geo packages.

## Verify from source

On Linux x86-64 with Go 1.26.3 and Rust 1.93.1, run `bash scripts/verify/verify-r2.sh`.
Alternatively, from [generated/geo-r2](../../generated/geo-r2/) run
`cargo test --offline --locked --lib`; no Go or original source is needed
to build or run the included Rust.

- **Source and regeneration:** checks the official Go file hashes and
  fingerprints the installed Go Hypot and Sqrt references. Two compiler runs
  are byte-identical to the checked-in crate and one-to-one manifest.
- **Original Go and Rust tests:** Go passes all 28 r1/r2 tests. All 16 original
  selected r2 tests pass in Go-free, offline Rust debug and release; the verifier
  removes the upstream source checkout before native compilation.
- **Independent differential:** 9,237 bit-/byte-compared case rows per Rust
  mode; explicit signed zeros, subnormals, finite scaling through near-overflow,
  both infinities and NaN order, degenerate and boundary rectangles, generated
  point values, CCW vertex order and exact formatted strings. NaNs compare by
  class rather than payload. Output SHA-256:
  `b635645476fae1f79d3426c82b357c3018d15ef154b28c501971c1774f80c15c`.
- **Controls:** deliberately overwriting one vertex makes the original
  `TestVertices` fail with matching value-based diagnostics. Sixteen valid-Go
  but out-of-scope cases refuse without publishing an output directory:
  observable or trapping initialization, arbitrary Stringer and Error
  precedence, global writes, pointer-bearing records, array/record variadic/Hypot
  operand order, and graph-propagated byte capacity (each of Hypot, Sqrt, and
  plain record arrays independently). For keyed, unkeyed, and nested record
  array literals and for the receiver and enclosing operands of typed record
  variadic calls, the verifier runs actual Go programs showing the later call
  happens before an arithmetic trap. Explicit staging works in both native Rust
  profiles, and pure calls in reverse-index keyed literals still run in Go's
  source order. A separate
  translated supplemental original-source fixture exercises nil/empty and live
  spread semantics, and Sqrt special cases not covered by stock r2.
  [Record scope controls](../../scripts/verify/verify-record-format-range-scope.sh) also refuse
  mixed named/unnamed array range assignments and test-only Stringer
  methods selected by production formatting, including through a projected
  record. Valid production and test-local formatting are replayed.
  [Direct array index replay](../../scripts/verify/verify-direct-record-array-index.sh) checks
  owned local/parameter reads of string-bearing records, one-time index
  effects, the bounds trace, and the existing conservative capture and
  sibling-operand behavior.
  [Nested anonymous record replay](../../scripts/verify/verify-nested-anon-record-order.sh)
  runs Go witnesses in which an observable call precedes a panic, then
  checks atomic refusal of the ambiguous keyed, unkeyed, nested, and enclosing
  operands. Explicit staging and call arguments that must finish before
  a later invocation continue to work in both Rust profiles.
- **Shared proof work:** plain value-record shape and certified Stringer
  proofs reuse typed subgraphs during translation. The latter retains the
  32-method chain limit, filesystem test-vs-production scope, and cycle
  checks even after a shorter proof warmed the cache. `go test -run
  '^TestRecordProof'` checks those conditions; `go test -run '^$' -bench
  '^BenchmarkRecordProofDAGs$'` measures cold proof calls separately from
  source loading and emitted program execution.
- **Optional performance sanity:** set `R2_BENCH=1` for seven timed samples
  of 5,000,000 actual `Point.Norm` calls per binary on one CPU, using matching
  runtime-created input and result checksums. This isolates the new numerical
  path well enough for a directional check but is neither a performance parity
  requirement nor an end-to-end engine benchmark.

The Go Float64 profile is Go 1.26.3 Linux/amd64 v1 to ordinary Rust x86-64 Linux
builds. `Hypot` evaluates its inputs once, uses the pinned x86 scaled formula
without allocating, returns positive zero for any two zeros, and honors Go's
infinity-before-NaN priority. The pure initialization and formatter proofs
are deliberately narrower than general Go package init and dynamic interface
dispatch. See [FEATURES.md](../../FEATURES.md) for the supported boundaries.
