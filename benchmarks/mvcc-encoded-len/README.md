# Read-only Go byte range counts: one Rust borrow instead of one per byte

A typed compiler guard folds a proved count of equal bytes into one traversal of the already-supported read-only slice view. It preserves empty/nil behavior and wraps the ordinary Go integer counter. Unknown aliasing, escaping handles, side effects and wider statements keep the old lowering. Two changed functions in the actual frozen TreeDB codec: EncodedLen and escapedPrefixLen.

## Matched measurements

Single pinned Xeon CPU; Go 1.26.3 vs Rust 1.93.1 release, verified equal checksums, separate allocation trials. EncodedLen (18 paired rounds) medians, ns/call:

| Key | Native Go | Old generated Rust | New generated Rust |
|---|---:|---:|---:|
| 64 B zero-light | 56.33 | 57.53 | 34.05 |
| 64 B zero-heavy | 57.28 | 59.28 | 35.28 |
| 1 KiB zero-light | 749.37 | 854.95 | 537.99 |
| 8 KiB zero-light | 5,610.49 | 6,050.24 | 3,861.04 |

Zero allocation events in all nine cases in all three lanes. Independent arithmetic verified all outputs, and the actual generated crate differs only in the two named codec functions.

The full Append workload did not show a robust across-the-board win: its 64-byte spare-capacity medians were 154.62 / 947.43 / 861.73 ns (Go / old Rust / new Rust), with only 9 of 16 paired rounds favoring the change; unchanged controls drifted. No database-throughput claim.

## Correctness and reproduction

The unit replay passed ten upstream Go roots and eight selected unchanged native Rust roots in debug/release, plus independent lexicographic/alias cases. The dedicated compiler test passed 792 differential rows per Rust profile, checked unchanged alias/escape fallback, and detected the count mutant. Replay with:

```sh
bash verify-byte-range-count.sh OLD_GO2RUST NEW_GO2RUST
bash verify-treedb-mvcc-units.sh upstream/treedb-mvcc NEW_GO2RUST
python3 -I -B benchmarks/mvcc-encoded-len/replay.py --before OLD_GO2RUST --after NEW_GO2RUST --cpu PIN --rounds 18 --out FRESH
```

Compiler source: old 6781f5aa10cda386c22ab880f114178dfc6c113c; new bd1cd69c084aa101becd41b9ae95f2d786fe17b0. Reports carry exact binary hashes and upstream manifest. The original TreeDB inputs and license are checked in under upstream/treedb-mvcc.
