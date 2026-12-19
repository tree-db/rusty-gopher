# Armon's fixed-size circular buffer

The original whole-package qualification required no compiler changes.
Merged Diff/r1 main already translated both original files. The generated
crate still requires no Go runtime.

- [Original Go package](https://github.com/armon/circbuf/tree/5111143e8da2e98b4ea6a8f32b9065ea1821c191)
  with the original MIT license and exact source hashes under [upstream/go-circbuf](../../upstream/go-circbuf/).
  This older pin has a small synthetic module declaration for offline Go tools.
- [Generated implementation](../../generated/circbuf/src/ported/circbuf.rs) and
  [all original tests in Rust](../../generated/circbuf/src/ported/circbuf_test.rs).
- `bash scripts/verify/verify-circbuf.sh` verifies upstream hashes, repeats generation
  exactly, runs all eight unchanged tests in stock Go 1.26.3 Linux amd64
  and Rust 1.93.1 debug/release without Go in PATH, and compares 130
  deterministic API observations per Rust profile.
- `bash scripts/verify/verify-circbuf.sh --snapshot-only` uses the already generated
  Rust and its tests without needing Go. It compares both Rust profiles;
  the full replay above is what compares against a fresh native Go run.

The independent corpus includes 120 sequential ring operations at sizes
from one byte to 1 MiB; some writes exceed twice the ring size. A separate
newest-suffix check validates the full bytes in both native drivers.
Additional observations check invalid sizes, zero value, Reset, and
aliasing: short/aligned Bytes results keep backing storage, wrapped output
is an independent rotated copy, and String is an immutable snapshot.
A previously returned slice can expose the effects of both ordered copies
when used as input for a later write. The replay never writes directly to a
returned Bytes view. It catches a same-content, same-capacity false snapshot
only on later observations, and the original MultiPart test catches a missing
second wrap copy.

## Small allocation measurements, not a speed benchmark

Native Go and optimized Rust each warm the operation then perform 500
fixed iterations on a 4 KiB ring. These are allocations/call in this
build, not timing or arbitrary-program guarantees. Input construction,
diagnostics and assertion probes are outside the measured operations.
Rust counts alloc/realloc; Go uses testing.AllocsPerRun.

| Warm operation | Go | Rust |
| --- | ---: | ---: |
| Aligned Bytes view | 0 | 0 |
| Small distinct-source writes, including occasional wraps | 0 | 0 |
| Wrapped Bytes snapshot | 1 | 2 |
| Wrapped String | 2 | 4 (was 5) |
| One overlapping same-backing copy through Write | 0 | 0 (was 1) |

The extra Rust allocation for the rotated snapshot is shared Slice
bookkeeping plus the byte storage. Converting a byte slice to a string now
builds its owned snapshot directly from a scoped read of the slice, avoiding
one extra 4 KiB allocation and byte copy in each measured String call.
Three 500-call release repeats agreed: wrapped String went from 5 to 4
allocations and 12,376 to 8,280 requested bytes per call; aligned String went
from 3 to 2 and 8,232 to 4,136. Byte-slice field writes now use an overlap-safe in-place copy, so this ring
no longer uses a temporary snapshot. Other generic slice copies are unchanged. These are allocation requests, not elapsed time or
resident memory measurements.

[Paired timing and allocation results for retained and distinct write inputs](../../benchmarks/circbuf-copy/README.md).
