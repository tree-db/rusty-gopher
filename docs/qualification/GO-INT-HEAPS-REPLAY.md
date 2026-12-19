# Plain Go integer-slice header pointers and two real heaps

The new typed lowering reuses the existing owned pointer slot for an exact
`*[]int`. A slice value is a separate header pointing to its backing.
Reading through the pointer copies just the current header. A store
through the pointer replaces that header without changing earlier copies.
Writes through a copied slice still modify shared backing, and an append
that grows storage leaves old aliases on the old backing. The generated
heap operations use the original Go algorithm, not a replacement with a
different heap layout or tie-breaking rule.

The new test paths handle exact `[]int` DeepEqual without reflection or
copying the elements, bare `%v` on a typed `testing.T.Fatalf`, and a
statement-position `fmt.Println(int, []int)` in active unit tests. Both
arguments are staged before formatting. Named/custom formatting, arbitrary
reflection, pointer-to-pointer and broader slice pointer types are not
added. The scoped integer-slice pointers and test adapters are not
admitted merely by a substituted generic body. The three test routes
require the original typed-AST order preflight. Existing order and Go
byte conversion fences also apply to newly admitted graphs.

## Coverage and replay

[The complete original repository](../../upstream/xeoncross-go-heap-8c0dc85/SOURCE.md)
contains one production file and one original unit test in each of
`minheap` and `maxheap`. Both packages translate unchanged, and both
original tests run in Go and in Rust debug and release without Go on
PATH. The repository-level benchmark source is retained but not part of
the claimed native package selection or performance coverage.

The independent Go and Rust callers compare 16,384 operations for each
heap **per Rust profile**. The tape compares every pop result and panic
occurrence, nil/empty headers, capacities, old and new slice backing,
offsets, ties, integers at both signed extrema, and sentinel cells outside
the heap view. This is a data and panic-occurrence comparison, not a claim
about Go runtime-error payload identities, allocation counts, performance,
or concurrent use. The directed controls verify pointer rebinding and
nil-vs-empty comparisons and require a bad pop result to fail an original
test with the expected native diagnostic.

    ./scripts/verify/verify-xeoncross-heaps.sh
    XEON_HEAP_REPLAY_OUT=/existing/parent/heap-proof ./scripts/verify/verify-xeoncross-heaps.sh

Replay requires pinned Linux/amd64 Go 1.26.3 and Rust 1.93.1. Append
capacity is compared on the explicit Go heap profile. The second
invocation exports complete production and test Rust crates for both
heaps (and the directed controls), original Go inputs, and receipts.
