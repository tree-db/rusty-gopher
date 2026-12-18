# Appending one Go int: two heaps and a TreeDB bitmap

One generated temporary allocation per appended integer was unnecessary. The
compiler now stages a **single** explicit builtin `int` element in a Rust
array and passes it to the existing slice-growth implementation, rather
than constructing a one-element `Vec`. It still evaluates the destination
header and value in order before changing the underlying storage. Multiple
ints, int64 and other element types keep their old path; the separate
short-byte optimization is unchanged. The input types and arity, not a
package or function name, select the path.

## Results

Timed one pinned Xeon Platinum 8573C core, 12 counterbalanced rounds
after a full warm-up round. Each figure is the median ns per complete
operation; Rust timing binaries did **not** have the allocation counter.
Go 1.26.3, Rust 1.93.1, release, exact compiler hashes and source manifests
in [environment.json](recorded/environment.json).
[Raw process measurements](recorded/raw.csv) and [all medians](recorded/summary.csv).

| Operation | Go ns | Rust before ns | Rust after ns | Allocation events: Go / before / after |
|---|---:|---:|---:|---:|
| TreeDB sparse bitmap, 64 output rows | 189 | 1,826 | 1,219 | 0 / 64 / 0 |
| Mixed bitmap, 656 output rows | 758 | 18,118 | 12,194 | 0 / 656 / 0 |
| Dense bitmap, 2,048 output rows | 2,961 | 54,487 | 37,535 | 0 / 2,048 / 0 |
| Mixed bitmap, start with nil output | 5,628 | 19,464 | 13,455 | 11 / 678 / 22 |
| Minheap, 1,000 entries | 122 | 511 | 479 | 0 / 1 / 0 |
| Minheap, 32,768 entries | 115 | 561 | 580 | 0 / 1 / 0 |
| Maxheap, 1,000 entries | 76 | 743 | 519 | 0 / 1 / 0 |
| Maxheap, 32,768 entries | 113 | 827 | 738 | 0 / 1 / 0 |

**Bitmap:** unchanged public `BitmapExtractIndices` on a 4,096-bit mask
(TreeDB at `22da8809`, pure-Go backend), not a database/query or an SIMD
benchmark. The mixed block alternates zero bits, one bit, eight bits and
32 bits per 64-bit word. In three cases the reusable output has space for
all 4,096 entries. The fourth forces growth; eliminating 656 staging events
does not remove real backing-store allocations. This measured 31–33% less
time for the bitmap calls. Dense and mixed (including growth) were faster
in every paired round; sparse in 11 of 12. All remain slower than native Go.

**Heaps:** one verified pop then push per call, same input sequence, constant
heap size after each call. All four cases removed the spare-capacity
allocation. Elapsed times are noisy; the 32K minheap's ratio of medians
looks 3.5% slower, while its median *within-round* ratio was 1.002 (six
wins, six losses). An [earlier seven-round run](recorded/prior/summary.csv)
also found 0 vs 1 event across heaps, mixed heap timings and faster sparse
and dense bitmap conversion. We claim the allocation reduction, not
a universal heap speedup.

Counts come from separate binaries/runs: global Rust allocate/allocate_zeroed/
reallocate calls and the Go runtime's Mallocs delta, not bytes. The Rust
spare-output bitmap has zero events in all measured allocation runs.
Setup, harness file IO and compilation are outside the timing region.

## Replay

Build both compiler binaries from their respective checkouts with
`CGO_ENABLED=0 go build -p 1 -trimpath -buildvcs=false -o /path/to/compiler .`.
Then run:

```sh
python3 -I benchmarks/int-append/run.py --before /path/to/before \
  --after /path/to/after --out /tmp/int-append-fresh --rounds 12 --scale 1.5
```

Use Linux and the pinned Go/Rust versions. The harness freezes and validates
one upstream source snapshot per module, uses it for Go and both translators,
builds separate time/count executables, requires identical checksums and
iteration counts, and saves per-process samples and complete generated Rust.
Checksums are a timing sanity test, not the proof of semantic equivalence:
`./verify-fixed-byte-append.sh` covers 197 per-profile aliasing, argument
effects, header, growth and panic records; `./verify-xeoncross-heaps.sh`
runs both original tests and 32,768 state comparisons/profile; and
`./verify-treedb-colsimd.sh` checks 2,048 observations/profile against Go
(including nil output). The nine upstream colsimd tests run in Go only.
`./verify-stock-diff.sh` and the append fixture cover the other two affected
checked-in generated crates. This is not a global parity gate.
