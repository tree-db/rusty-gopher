# Go coverage counter merger in Rust

The [generated crate](../../generated/go-cmerge/) contains all four counterparts,
not handwritten replacements:

- [Coverage merger implementation](../../generated/go-cmerge/src/ported/internal/coverage/cmerge/merge.rs)
- [Original external tests](../../generated/go-cmerge/src/ported/internal/coverage/cmerge/merge_test.rs)
- Original dependency: [coverage definitions](../../generated/go-cmerge/src/ported/internal/coverage/defs.rs)
  and [package identifiers](../../generated/go-cmerge/src/ported/internal/coverage/pkid.rs)

The merger combines counters from independent Go coverage runs. It supports
set, count and atomic counter modes and saturates instead of wrapping. This
port qualifies that stock package and its original selected dependency, not
the whole Go coverage tool.

With Rust installed, run the original translated tests without Go:

    cargo test --offline --locked --manifest-path generated/go-cmerge/Cargo.toml
    cargo test --offline --locked --release --manifest-path generated/go-cmerge/Cargo.toml

For deterministic regeneration and differential checks, use Go 1.26.3
Linux/amd64, Rust, and Python 3 and run:

    bash scripts/verify/verify-cmerge.sh

The verifier uses a temporary module cache so its oracle overlay works
even if the selected Go toolchain lives in your usual module cache. It
keeps the same Go executable and GOROOT and never writes toolchain sources.

The verifier checks the untouched Go files in GOROOT and in the [source
archive](../../upstream/go-cmerge/), translates twice, compares the full emitted
crate to the committed snapshot, runs both original tests in Go and native
Rust, and confirms that all three rows of the original merge test execute.
The independent generator compares 3,078 public API results and 16 typed
array observations against Go in each Rust profile. It catches bad counter
saturation and a mistaken live read of an array snapshot. A separate test
checks builtin-alias type identity and shared backing through anonymous
record assignments; a named-element input is refused before publication. The allocation
probe reported zero allocations for the warmed 4,096-counter path on each
runtime; it does not claim a throughput advantage.

This adds ordinary stock external unit tests with no same-package tests or
test-only import remaps, and reuses the GOROOT selector already used by
go/version. It also adds fixed scalar-array ranges, ordinary exported
string constants, and the scoped scalar/test-record lowering in the
[feature map](../../FEATURES.md). It does not need the DAG, Diff or Txtar patches.
