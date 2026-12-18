# Copying a retained byte window into a ring

The original `github.com/armon/circbuf` at `5111143` is a fixed-size ring. After an aligned fill, `Bytes()` returns its existing allocation. Passing part of that view back to `Write` is a real overlapping Go copy; the caller never writes to the view directly. A write crossing the end performs two ordered copies and the second must observe the first. Original upstream files and their eight tests are unchanged.

At compiler base `4cb1a00b`, generic Rust slice copy snapshots a temporary Vec for every shared nonempty allocation, even when windows are identical or disjoint. The new path uses one backing borrow and Rust's overlap-safe `copy_within`. A zero length or identical offset needs no transfer. Distinct allocations keep the original clone-from-slice path. Lowering is intentionally limited to plain byte-slice fields and windows of such fields; the two Write sites qualify. The two copies into the local result of Bytes do not, and neither do the fixed-array fields in the pinned ASCII85, xxh32 and Spooky sources. Source and destination headers are evaluated exactly where they were. No unsafe memory code is added to the generated runtime.

On this pinned Xeon, 18 alternating release-process rounds per case, ns per complete public Write (Go / generated before / generated after; allocs per generated write before→after):

| 4 KiB ring, input width | Go | Before | After | Paired after/before | Allocations |
|---|---:|---:|---:|---:|---:|
| Retained view, 32 B |20.3|65.4|54.8|0.765|1→0|
| Retained view, 1,023 B |51.8|117.0|68.7|0.583|1.25→0|
| Retained view, 3,071 B |128.1|205.3|102.1|0.477|1.75→0|
| Distinct input, 32 B |22.0|55.1|51.6|0.949|0→0|
| Distinct input, 1,023 B |48.9|67.0|72.3|1.037|0→0|
| Distinct input, 3,071 B |124.2|102.8|104.2|1.020|0→0|

Shared 1,023 B and 3,071 B won 18/18 process pairs. Separate inputs did not show a consistent speedup; the point is to remove temporary allocation on retained views. Full-width identity (paired 0.222) is a separate no-transfer control, not representative throughput. Zero-length input paired 0.969. No application-wide speedup or percentile claim. The earlier inline variant under `rejected-inline/` made distinct 3,071 B writes 13% slower paired; it was not selected.

The Go and Rust drivers set up a populated 4 KiB ring and the same 64 deterministic windows before timing, advance the cursor with real public writes, and consume total written plus a digest of all final logical bytes after timing. Counts are allocator/reallocator events, not allocated bytes, measured separately from timing. The three lanes' checksums agree for every case. Full replays use `./verify-circbuf.sh` (original suite and 130 API observations) and `./verify-circbuf-overlap.sh` (21,945 complete retained and logical views/profile and two executed direction mutants).

Run `python3 benchmarks/circbuf-copy/run.py --before /absolute/baseline --after /absolute/candidate --out /new/path --rounds 18` with Go 1.26.3 and Rust 1.93.1 on Linux. The tool validates and freezes the original sources once. The optional generic verifier can check these 504 observations: `python3 benchmarks/tools/check_paired.py --app-plan benchmarks/circbuf-copy/verification-plan.json benchmarks/circbuf-copy/recorded`.
