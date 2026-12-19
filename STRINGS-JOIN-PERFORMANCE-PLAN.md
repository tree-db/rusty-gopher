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

## Functional gates (pending)

- Run `verify-strings-join-borrowed.sh EXACT_OLD EXACT_NEW [NEW_OUTPUT]`.
  This separate tiny Go program exercises nil, nonnil empty, all-empty,
  singleton aliases after source overwrite, bounded nonzero window with
  off-window sentinels, a separator subview, NUL and malformed bytes,
  and changed live elements from separator argument effects. A separate
  TrimSpace witness switches the existing shared/cursor ABI. Both native
  profiles must match actual Go byte-for-byte; original caller and
  metadata must not change. Check synthetic guard at both profiles.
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
  Assert at least one actual fallback row, using the existing error
  paths with retained seeded mixed-quote input. A realistic throughput
  case should use intact mixed quotes, raw arguments, and long flags,
  not just successful Flag.Set.
- Four tracked canonical exports contain this helper:
  `generated/quoted`, `generated/dag`, `generated/tag`, and
  `generated/go-by-example-string-functions`. Re-emit exact original
  profile and scope for each, run their existing original/replay gates,
  and update affected snapshot blobs only after native validation.
  This packet does not refresh or weaken the checkers.

## Same-run measurement (pending)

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
No qualification, performance or allocation result is claimed here.
