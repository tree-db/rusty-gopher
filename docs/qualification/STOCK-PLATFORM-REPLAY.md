# Stock Go platform metadata: native production replay

`internal/platform` is the metadata behind Go’s platform and build-mode
decisions. Both unchanged Go 1.26.3 production files translate file-for-file
into the [complete generated Rust crate](../../generated/stock-platform). The
[whole original three-file input](../../upstream/go-stock-platform/SOURCE.md) is
archived here.

```sh
./scripts/verify/verify-stock-platform.sh
```

Use Go 1.26.3 linux/amd64 v1 and Rust 1.93.1. The verifier checks every stock
and archived source byte, matches the selected package file inventory, and
runs the unchanged `TestGenerated` in the stock Go package. That test runs
`cmd/dist` and formats a generated filesystem output; it is **not a native
Rust unit test**. The manifest explicitly omits it.

Two full generations must match the tracked crate. An independent observer
checks 492 byte-exact output records in both offline Rust debug and release,
with no Go tool or original input available to Cargo. It checks all 50 `List`
rows and their string projections, and 44 results each for 440 combinations
of OS and architecture, including unknown and raw byte spellings. Reversing
the generated map membership test demonstrably changes the result.

## Exact new compiler surface

- An unexported literal map between package-local, non-generic flat value
  records can be indexed directly. The keys must have nonfloating scalar
  fields and all entries must be constant and semantically unique. The typed
  index evaluates the key once, looks up by value equality, and returns Go’s
  zero record and optional `false` on a miss. Generated Rust uses immutable
  thread-local literal pairs with linear lookup, not a general mutable map.
- A public constant slice of an exported package-local flat value record is
  supported within the existing checked read-only global-table operations.
  The backing table is bounded; rebinds, writes, alias escape, and general
  mutable cross-thread behavior are not qualified.
- Maps owned by other packages, mutable record maps, dynamic entries,
  floating keys, and nonunique semantic keys are not admitted by this rule.
  The new graph path retains the existing pre-publication evaluation-order
  and dynamic byte-capacity checks.

This is a full production port of one package, not a native port of Go’s
generator/test harness or a performance claim for the chosen table lookup.
