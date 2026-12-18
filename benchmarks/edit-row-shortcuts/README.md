# Owned integer work row: real algorithm vs fast-return controls

The unchanged public `agnivade/levenshtein.ComputeDistance` v1.0.2 uses an integer row for dynamic programming. Previously, even after the certified indexed reads stopped cloning slice headers, every scalar row access still used an `Rc<RefCell<Vec<i64>>>`. The source never exposes this row to any other owner. The new lowering uses a checked, owned `Vec<i64>` only when an existing counted-index proof is active **and** every use of the row across the function passes an independent no-escape check. Header identity, aliases, subslices, address-taking, closure capture, capacity observation, rebinds and effects fall back. The original selector, tests, UTF-8 decoder, edit-distance algorithm and other slices do not change. No runtime unsafe code.

18 alternating process rounds per case on one pinned Xeon core. Baseline is the preceding private-rune sizing candidate (`723bb3cf`), not the earliest shared-header implementation. Per call, release medians in µs:

| Input bytes/side | Native Go | Generated before → after | Median paired ratio | Pairs faster |
|---|---:|---:|---:|---:|
| 32 | 3.77 | 9.11 → 6.60 | 0.678 | 17/18 |
| 128 | 63.5 | 155 → 107 | 0.679 | 18/18 |
| 256 | 208 | 593 → 386 | 0.621 | 18/18 |
| 128, malformed bytes | 58.4 | 132 → 91.6 | 0.720 | 18/18 |

The ASCII nontrivial cases remove **one** allocator event (6→5); malformed removes one (16→15). Native Go is still faster on these nontrivial cases. The complete timed production crate is identical between the measured compiler and the final cleaned source.

Equal or empty inputs return before creating any row. The first mixed run measured equal 128-byte inputs 20.5→23.7 ns, so we ran separate larger workloads (30 rounds, up to 1.8M calls/process) rather than hiding this possible cost. Equal 128 B: 22.8→24.1 ns, paired 1.052 (after faster 13/30); equal 4 KiB 247→255 ns, paired 1.015 (14/30); empty 12.0→12.4 ns, paired 1.024 (13/30); left-empty vs 128 B 17.1→17.5 ns, paired 0.967 (16/30). These paths allocate zero before and after. No fast-return improvement is claimed; small layout/timing effects cannot be ruled out.

Run the 18-round mixed test using `benchmarks/edit-row/run.py` and the 30-round short-circuit test using `benchmarks/edit-row-shortcuts/run.py` with `--before BIN --after BIN --out NEW_DIR --rounds N`. Receipts are under `benchmarks/edit-row/recorded-owned` (378 raw observations) and `benchmarks/edit-row-shortcuts/recorded` (396). The generic `benchmarks/tools/check_paired.py --app-plan PLAN RECEIPT_DIR` validator accepts each folder with its adjacent workload plan. Timings alternate pinned release processes with a separate counting build and matched call counts/checksums.

The original Go and Rust debug/release verifiers compare 68,368 input pairs/profile, include independent byte/rune oracle checks, and run both original tests. `verify-private-int-row.sh` additionally checks a forced out-of-bounds scalar discard still traps, and a real alias retains shared writes under the fallback, in both profiles. Compiler tests cover 22 proof boundaries.
