# Borrowed strings.Join: independent qualification plan

Only the existing, authenticated stock Join adapter changes. Its typed
caller, argument staging, supporting graph fences, and public names do
not change. The runtime reads the existing visible slice window under
one immutable borrow with no callback; zero members returns an empty
Str, one member clones only its existing immutable byte view. Otherwise
it checks the total first, allocates one output Vec buffer and adopts
that buffer with the existing private Str constructor. Base storage gets
the constructor on demand, while shared/cursor storage is unchanged.

Go 1.26.3 Linux/amd64 `src/strings/strings.go` is pinned at SHA-256
`ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef`.
Preserve Go's unusually strict separator `>= MaxInt / gaps` check,
then each addition's `> MaxInt - n` check before allocating. Synthetic
length arithmetic tests exercise max-exact/one-past and strict separator
equality without allocating enormous strings; resource exhaustion and
allocator rounding are not part of the result.

## Functional gates (verified)

- Run `verify-strings-join-borrowed.sh EXACT_OLD EXACT_NEW [NEW_OUTPUT]`.
  This separate tiny Go program exercises nil, nonnil empty, all-empty,
  singleton aliases after source overwrite, bounded nonzero window with
  off-window sentinels, a separator subview, NUL and malformed bytes,
  and changed live elements from separator argument effects. A separate
  TrimSpace witness switches the existing shared/cursor ABI. Both native
  profiles must match actual Go byte-for-byte; original caller and
  metadata must not change. Check synthetic guard at both profiles.
  Both supplied compilers must have Go 1.26.3 build metadata; the
  verifier ignores inherited executable Go cache hooks unless explicitly
  passed through the trusted `RG_STRINGS_JOIN_GOCACHEPROG` override.
  A real same-spelling local-package call must emit identical old/new
  Rust with no stock adapter and preserve its distinct result. Direct
  stock calls are supported but a stock function captured as a value
  must continue to produce the same atomic refusal, with normal native
  Go stdout verifying the source is valid.
- Run the existing pinned Go by Example
  `verify-go-by-example-string-functions.sh EXACT_NEW PINNED_SOURCE`.
  That unchanged original exercises the Join call in the shared string
  layout along with already-qualified adapters.
- Run the unchanged `cmd/internal/quoted` stock production and the two
  original quoted test roots with the exact emitter and existing 19,155
  comparison tape in `oracle/quoted`. Keep both modes and 22 original
  subtests. The relevant path is specifically `(*Flag).String` falling
  back to `strings.Join(*f, " ")` when `quoted.Join` rejects a string
  containing both kinds of quote. Stock quoted sources pin SHA-256
  `f93bc428b4c69cfcba69715e98e83d984bc897aae9074c55f27c88dc9b118ac7`
  and `1c063364abf77440135e765977d79674c1460f98d650f62274509eb22cc8a2d2`.
  The existing oracle flag case seeds two members (`start` and an
  argument holding both quote types), then calls Set with an
  unterminated argument. Set fails and leaves the seed intact, and
  Flag.String returns `start '"` through the real multi-member fallback.
  Pin at least one such row. The timing inputs should include intact
  mixed quotes in both early and late positions, raw arguments, long
  flags and a separate successful quote case.
- Re-emit the original profile and scope for four tracked canonical
  exports. Against an exact baseline re-emit, the Join change should
  reach `src/go_std.rs` in `generated/{quoted,dag,tag,go-by-example-string-functions}`,
  plus `src/go_string.rs` only where base storage needs the constructor
  (`quoted` and `tag`). Check emitted callers and metadata for exact
  equality, then run the existing original/replay gates. Do not bypass
  or widen their snapshot comparisons.
- Separately, the tracked `generated/quoted/src/ported/cmd/internal/quoted/quoted.rs`
  SHA-256 `a313064e687d920c1095cc7ad59147b9512ff34e0e9183cf23b2319929c0628b`
  already differs from a no-Join-change emitter replay (reported
  SHA-256 prefix `2eb896db`). This is inherited ported caller drift from
  #169, not a Join runtime change. Confirm the exact old and new re-emit
  callers match, and address any tracked baseline mismatch as its own
  explicitly attributed evidence refresh. The reported old re-emit
  prefix is a provenance pointer, not a verifier assertion.

## Same-run measurement (verified)

Create actual native Go and Rust old/new release binaries for two frozen
workloads, no hand edits in reported binaries. First measure Join on
prebuilt header/tail views and separators, using a matrix of member
counts (0/1/2/8/64), small/long bytes, empty vs nonempty separators,
valid/malformed and a nonzero bounded view. Second measure the real
`Flag.String` fallback of unchanged quoted on the same volume and
prebuilt inputs. Isolate fallback rows and successful quote rows and
report them separately. Record exact compiler/source/runtime profile,
host/CPU, operation counts, independent all-output byte check/checksum.
Keep inputs and logging outside the timed loop, prewarm equally, run
at least 15 serial balanced rounds on the same pinned CPU/governor,
report paired medians, spread, and raw wall/child CPU times per workload.
Do not hide small-input or singleton results in aggregate throughput.

Measure allocations and total allocated bytes separately from time with
the same tapes and proven allocator observers. Include a zero-allocation
immutable clone/control and a known allocation positive control. A
Str's Rc metadata allocation may remain even after avoiding Vec growth
and the final byte-buffer copy; do not call all paths allocation-free.
Exact [native correctness receipts](../../oracle/strings-join-borrowed/proof) and [paired timing and allocation results](../../benchmarks/strings-join-paired/RESULTS.md) are archived separately. The historical quote caller difference is refreshed separately from the measured runtime helpers.
