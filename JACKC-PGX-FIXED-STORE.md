# Direct fixed-size byte-array stores on a Go slice

The typed emitter admits a standalone assignment of the form
`*(*[N]byte)(b) = value` for an exact `[]byte` source and an exact
`[N]byte` value, where `1 <= N <= 64`. This is not support for an escaping
slice-to-array pointer, a zero-length cast, a parallel store, named backing
types, or generic specializations. The target must be an unaddressed,
uncaptured local slice binding or the result of an explicit statically
resolved Go function call. Direct record-field loads are refused: Go can
read that field after an RHS call rebinds it, unlike an already evaluated
function result.

The emitted code snapshots the live slice header once, evaluates the RHS
once, and only then checks the saved **length**, not capacity. On a short
slice, RHS effects remain, but no store occurs; a RHS panic takes precedence.
If the supplied slice expression itself faults, evaluation never reaches the
RHS. On success the runtime copies the fixed stack value into the original
backing at that slice's offset, with one mutable borrow and no intermediate
slice allocation. Rust's typed `SliceArrayBounds` payload carries the length,
width, and exact Go bounds message. This does not add general Go recover or
expose a Rust array pointer. The compiler rejects ambiguous sibling trap/effect
orders and reuses the whole-graph order and dynamic byte-capacity checks.

## What runs

[Modern pgx's original `internal/pgio` inputs](upstream/jackc-pgx-pgio-e2af963/SOURCE.md)
are compiled without Go source changes. The CLI emits all three production
files and all **nine** original tests in `write_test.go`. Every selected
original test runs in both Rust debug and release with Go absent from PATH.
All 23 originals run and pass in Go. The generated test-file manifest
explicitly records the **14 unported original read tests**, and an all-tests
translation is required to refuse at the first callback-map barrier in
`read_test.go`. The three native "DoesNotAllocate" original tests verify
live backing reuse, not a measured allocation count.

Separate Go and Rust callers compare **4,096 exact wire/reader rows per
profile** (including all six append APIs, SetInt32, read values, sticky
errors, slice offsets, lengths and capacities) and **61 staged-store rows
per profile**. The second corpus checks single evaluation, RHS effects on
the same backing, short and nil sources, left versus right panic precedence,
and widths 1, 4 and 64. Replacing the required length check with a capacity
check changes real outputs and the verifier requires the mutant to fail
the oracle. These are correctness checks, not performance comparisons or
full native qualification of the read suite.

## Offline replay

    ./verify-jackc-pgx-store.sh
    PGX_FIXED_STORE_REPLAY_OUT=/existing/parent/pgx-store-proof ./verify-jackc-pgx-store.sh

The profile is Linux/amd64, Go 1.26.3 and Rust 1.93.1. The original append
tests use the explicit Go heap-profile flag so Go and native capacity are
compared on a pinned compiler profile. The second invocation exports full
generated production, original-write-test, and ordering-probe Rust crates,
plus original Go inputs and receipts, to a new directory.
