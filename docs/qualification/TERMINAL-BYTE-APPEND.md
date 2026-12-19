# Scoped terminal byte packing append proposal

This is an opt-in heap-profile optimization, not support for a new append
shape. A non-method, nongeneric production function must consist of one
terminal `return append(p, ...)` over its ordinary by-value first `[]byte`
parameter and `[]byte` result. At most 16 staged elements are plain byte
parameters/constants or exact unsigned 8/16/32/64 parameter-to-byte
conversions. There must be at least one nonzero, in-range literal right
shift of such a parameter. No siblings can capture or observe the donor
header before its destruction. Other shapes keep their old emission.

On growth, the only special path is an offset-zero, unshared backing
whose full length is exactly the Go header's capacity. Compute the same
Go target capacity, truncate old spare, reserve without geometric Vec
growth, zero the new spare, and write the already staged bytes. Shared,
offset, cap-clipped, or nil headers take the same old growth path;
preallocated spare still writes into the existing live backing.

## Qualification, not a performance claim

Use existing Go1.26.3 and Rust1.93.1 pins and independently accepted OLD
and NEW compiler binaries. First run the typed proof tests,
`verify-terminal-byte-append.sh OLD NEW`, the 285-row
`verify-fixed-byte-append.sh NEW` replay, and real unmodified pgx originals
with `scripts/verify/verify-jackc-pgx-store.sh`. The latter's archived Rust comparison
must be refreshed from exact candidate emission (never by hand):
`write.rs` and `go_slice.rs` alone are expected to change.

Then run the existing benchmark unmodified on one pinned CPU:
`python3 benchmarks/pgio-append/run.py --before OLD --after NEW --out NEW_DIR --rounds 18 --cpu PIN --check-spare`.
Keep the same 12 Go/old/new workload cells, per-cell checksum assertions
and toolchain/hardware settings. Inspect allocation requests separately
from elapsed time and report what happened in shared versus owned and
spare versus growth cells. Existing Rust harness transfers the header on
each call; an ordinary transpiled caller that still clones a live header
may instead hit the fallback. Do not generalize from owned Rust runs.
