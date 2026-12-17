# Armon's fixed-size circular buffer

This is an independent whole-package qualification, not a compiler change.
Exact merged Diff/r1 main already translates both original files. It does
not require the Bitstream PR, the new bytes.Buffer.Bytes adapter, or a Go
runtime in the generated program.

- [Original Go package](https://github.com/armon/circbuf/tree/5111143e8da2e98b4ea6a8f32b9065ea1821c191)
  with the original MIT license and exact source hashes under [upstream/go-circbuf](upstream/go-circbuf/).
  This older pin has a small synthetic module declaration for offline Go tools.
- [Generated implementation](generated/circbuf/src/ported/circbuf.rs) and
  [all original tests in Rust](generated/circbuf/src/ported/circbuf_test.rs).
- `bash verify-circbuf.sh` verifies upstream hashes, repeats generation
  exactly, runs all eight unchanged tests in stock Go 1.26.3 Linux amd64
  and Rust 1.93.1 debug/release without Go in PATH, and compares 130
  deterministic API observations per Rust profile.
- `bash verify-circbuf.sh --snapshot-only` uses the already generated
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
| Wrapped String | 2 | 5 |
| One overlapping same-backing copy through Write | 0 | 1 |

The extra Rust allocation for the rotated snapshot is shared Slice
bookkeeping plus the byte storage. String also passes through a temporary
byte copy before constructing an owned string. The existing generic
overlap path takes a temporary snapshot to preserve copy semantics.
These are measured opportunities for later tuning; this packet does not
change the runtime or claim throughput gains.
