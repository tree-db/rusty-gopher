# Inline Levenshtein row: measured candidate, not a default change

The candidate changes only the private edit-distance scratch row, attempting
stack storage for at most 64 cells. Neither rune vector nor the edit-distance
cursor/algorithm changes. Rust does not observe the backing row capacity.
The proposed compiler is not adopted by this evidence.

Actual unchanged agnivade/levenshtein v1.0.2 endpoints, Go 1.26.3 and Rust
1.93.1 on one pinned Xeon Platinum 8573C vCPU (CPU 7). OS did not expose the
governor or SMT topology. Thirteen 96-input workloads, 18 matched blocks per
workload, all six lane orders repeated three times. Answers in both orders
were exact before timing; five new tapes were independently computed by an
ordinary ASCII dynamic-programming oracle. Counters used separate invocations,
not the Rust timing binaries. Rust bytes are allocator-requested bytes and are
not the same metric as Go's cumulative allocator accounting.

| Case | Go ns | Old Rust ns | Candidate ns | Paired candidate/old and wins | Rust allocations |
|---|---:|---:|---:|---:|---:|
| Width 1 | 34.84 | 52.38 | 44.81 | .846, 16/18 | 3→2 |
| Tiny mixed | 64.77 | 42.87 | 40.73 | .956, 14/18 | 1.68→1.12 |
| Balanced 32 | 1,834.57 | 1,045.02 | 1,059.85 | 1.015, 8/18 | 3→2 |
| Width 63 (last inline) | 8,508.44 | 6,042.68 | 5,773.36 | 1.001, 9/18 | 3→2 |
| Width 64 (first heap) | 8,607.65 | 5,468.72 | 5,407.01 | .989, 10/18 | 3→3 |
| Width 65 | 8,947.34 | 5,797.21 | 5,767.30 | .988, 10/18 | 3→3 |
| Width 512 | 359,550.88 | 209,123.51 | 214,580.36 | 1.057, 6/18 | 3→3 |
| Skewed | 21,807.14 | 12,676.71 | 13,318.48 | 1.074, 6/18 | 3→2 |

The ratio is a median of paired ratios, not a ratio of these lane medians.
Width 1 improved relative to old Rust, but native Go was faster on that shape.
The 64-cell inline rule removes an allocation as intended; the timing evidence
does not support making this candidate the default. There were no allocations
in either bypass; malformed bytes and Unicode showed no allocation change.
See the raw table for all workloads. Whole-child CPU is retained separately and
includes startup/fixture reading; wall time is the native driver's timed loop.

The before compiler was the native build of source e0aaa11d on the Regexp
lineage, SHA-256 64c006118652e13015036b46cbef0326293163bac134bd044b4ca6eef0ac35ba.
Its production/test output is also byte-identical to the checked-in snapshot
on fcb2bc8e. The after compiler is 97639935d58f4edf9c9ac70ab355ca4fcbf5e294,
tree 0a17b9c42762ece4146e6a724194de9734b8ca32, SHA-256
0112d0f73e6cf7b372d66ebfb4c1d5d130599e23488d29f27cadad6c1028f386.
Both exact emitted crates, pinned original Go and notices are here.
The original Go and native debug/release test runs passed both unchanged
tests plus 68,368 pair comparisons per native profile; an independent
raw-byte/default/heap fixture also matched old and new in both profiles.

Verify without native compilation:

    sha256sum -c SHA256SUMS
    python3 -I audit.py .

Reproduce fresh (pin Go 1.26.3 Linux amd64/v1 and Rust 1.93.1 in PATH,
select an exclusive available core, retain outputs separately; this does
not rewrite archived samples):

    bash build-apps.sh /new/output
    python3 -I harness/run.py preflight harness /new/output --cpu 7
    python3 -I harness/run.py time harness /new/output --cpu 7

The archived candidate-source.mbox is a rejected performance experiment,
not a patch to apply to the production compiler. It reproduces the tested
candidate only when applied to the pinned base in an isolated checkout.
The recorded decision is to keep heap-backed scratch allocation by default.
