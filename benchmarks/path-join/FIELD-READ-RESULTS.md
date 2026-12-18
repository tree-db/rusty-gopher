# path.Join: direct test of the two compiler changes together

First the compiler stopped staging each appended Go string as a fresh byte vector. Then, for eligible private record field reads, it stopped incrementing and decrementing an extra reference to the same record slot. The selected field still has normal Go value/header semantics, including aliasing, nil faults and shared slice backing. This is not a stack-allocation rewrite.

The table compares the **actual starting compiler before either change to the actual final compiler**. The Go column is the original stock Go path.Join in this same comparison. Twelve interleaved process rounds, one pinned CPU. Timings are median nanoseconds per call; the paired ratio is the median within-round after/before. The separate reference-count-only column comes from a different experiment on the allocation-only baseline. Do not multiply these ratios.

| Input | Go ns | Initial Rust ns | Final Rust ns | Initial → final allocs | Paired after/before (faster rounds) | Field reads alone: paired ratio |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| one | 171.4 | 715.2 | 735.6 | 9 → 8 | 0.870 (7/12) | 0.900 (11/12) |
| four | 294.8 | 1,624.3 | 1,188.2 | 12 → 8 | 0.812 (10/12) | 0.896 (10/12) |
| many | 1,997.8 | 10,473.8 | 8,196.7 | 40 → 8 | 0.785 (11/12) | 0.882 (9/12) |
| long | 6,759.6 | 56,711.3 | 40,966.4 | 12 → 8 | 0.746 (10/12) | 0.713 (11/12) |
| dirty | 304.6 | 1,055.4 | 971.5 | 16 → 12 | 0.880 (10/12) | 0.907 (11/12) |
| empty | 9.0 | 109.4 | 102.2 | 1 → 1 | 0.936 (8/12) | 1.011 (5/12) |

The more expensive long-components and many-components cases still run slower than original Go. The empty case takes an early return, allocates once on both Rust builds and never accesses the private record. Treat its timing as a control, not an optimization claim. These are public path.Join workloads, not a claim about all pointer operations.

**Why this change, rather than a wider rewrite?** An exploratory edit to force path.lazybuf.append inline did not give a repeatable speedup. Replacing the whole lazy buffer with a stack object removed another allocation but would require a much stronger escape analysis. Neither experiment is part of the compiler change.

**Recheck.** Use the commands in the benchmark README, replacing observed with observed-combined or observed-field-read-only for receipt verification. Run verify-private-record-field.sh and verify-stock-path-units.sh to check the original semantic suites, field/header aliases, nil-pointer panic and fallback paths. Original independent allocation-only receipts remain in observed/.
