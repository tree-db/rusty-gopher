# Stock UTF-16 terminal word append: paired results

Only the checked mixed one/two-word terminal append path changes. The native replay covers all seven original production exports and 86,105 paired outputs in each Go-free Rust profile. Go ran the nine original tests; Rust support for those original tests is unchanged. A separate both-mode witness checks unique full-backing growth with a nonzero hidden word (the new tail must clear it) and shared growth with the old alias still seeing its sentinel. Ordinary terminal one-width functions, wider casts and unproved uses retain old code.

The README and executable drivers in [benchmarks/utf16-append](../../benchmarks/utf16-append/README.md) reproduce the comparison. Go 1.26.3 Linux/amd64-v1 heap profile and Rust 1.93.1, pinned CPU 7, 12 counterbalanced timed repetitions and three separate allocation rounds per workload. Use raw.csv for matched rounds and summary.json for medians, paired ratios and spread. Time medians are Go / old emitted Rust / new emitted Rust.

- Mixed growth, 256 calls: 2.09 / 6.50 / 3.82 µs per batch, 12/12 Rust wins, 272 → 9 Rust allocator events (Go 8).
- Two-word spare-capacity append: 13.66 / 37.86 / 27.75 ns per call, 11/12 Rust wins, 1 → 0 Rust allocator events (Go 0).
- Clipped offset growth is the exception: 49.02 / 66.87 / 78.51 ns per call; the paired median new/old ratio is 1.115 with 2/12 Rust wins, despite 3 → 2 Rust allocator events (Go 1). The change is not an across-the-board speedup. The prior route's measurements are retained separately for comparison; the repaired code calls the existing offset fallback directly. The two runs differ in noise and the repaired version still trails the baseline here. Investigate the remaining offset growth overhead separately if that shape dominates a real workload.

CSV rows retain exact recorded values; line endings are normalized to LF. The original CRLF capture hash is also saved in each summary.
