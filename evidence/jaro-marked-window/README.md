# Matched Jaro and Jaro–Winkler replay

Pinned unchanged sMetrics at `39c47d93`, Go 1.26.3 and Rust 1.93.1, one pinned CPU. See the exact compiler hashes in environment.json. The before/after generated benchmark crates differ only in `src/ported/jaro.rs`; the viewed copies are named `.rs.txt` to keep them separate from their crate. The harness times 18 alternating three-way trials, with separate allocation runs. All 630 sample checksums, dimensions and median calculations were verified with the checked-in matched plan.

Median Go / old generated Rust / new generated Rust, in microseconds:

| Case | Go | Old Rust | New Rust |
| --- | ---: | ---: | ---: |
| Jaro, 16 bytes | 0.280 | 0.291 | 0.264 |
| Jaro, 128 bytes | 7.176 | 9.923 | 9.010 |
| Jaro, no matches | 13.382 | 18.945 | 10.291 |
| Jaro, malformed raw bytes | 8.702 | 10.901 | 9.848 |
| Winkler, early return with no matches | 12.571 | 19.279 | 10.754 |
| Winkler, early return at 128 bytes | 6.309 | 7.853 | 8.437 |
| Winkler, boost at 128 bytes | 7.480 | 8.217 | 8.437 |

No-match Jaro was faster in 18/18 directly paired comparisons and no-match Winkler in 17/18. The three 128-byte Winkler median shifts are worse by 2–7%, with mixed paired wins (7–9 of 18); the same-length Jaro 128 median is lower but also mixed (8/18). There is no broad speedup claim. Allocation counts are unchanged in every case. Check the CSV for all observations and use `benchmarks/jaro-marks/run.py --help` for replay.
