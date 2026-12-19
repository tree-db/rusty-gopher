# Original exponential moving averages

Rusty Gopher translates [VividCortex/ewma v1.2.0](https://github.com/VividCortex/ewma/tree/487e8c9fe1e218b64696ee0219903a3a40d0dc2b)
as a complete library. Both original Go source files are pinned
[here](../../upstream/go-ewma/) with the MIT license. Both Rust counterparts
are included: [library source](../../generated/ewma/src/ported/ewma.rs) and
[all five original unit tests](../../generated/ewma/src/ported/ewma_test.rs).

    cargo test --offline --locked --manifest-path generated/ewma/Cargo.toml
    cargo test --offline --locked --release --manifest-path generated/ewma/Cargo.toml

These commands do not need the Go toolchain or source. To regenerate or
compare against pinned Go 1.26.3 on Linux/amd64 v1:

    bash scripts/verify/verify-ewma.sh
    bash scripts/verify/verify-scalar-interfaces.sh

EWMA's factory returns an interface that may hold a simple or a
warm-up-aware moving average. The compiler discovers the two direct
pointer implementations from the source graph; no project or method
name is special. Copying or boxing an existing pointer retains its
state. Interface nil and an interface containing a typed nil are
distinct. This is a closed scalar-method subset, not arbitrary Go
interface support.

The independent EWMA replay compares **9,814** state observations per
native Rust mode: sample updates, warm-up boundaries, manual Set,
two aliases of the same state, zeros, infinities and NaNs. Non-NaN
binary64 results match bit for bit; NaN payloads are not claimed.
An intentional warm-up change fails actual original tests. The
separate interface replay compares 658 rows per mode, checks side
effects before failed operations, and catches a deliberately misrouted
method.

A release allocation counter measured zero allocations per warm operation
in both languages, over 500 operations, for (1) Add followed by Value
on an existing average and (2) boxing an existing receiver pointer
followed by Value. This is not a construction-cost or throughput claim.
