# Direct before/after: sizing the decoded rune buffer and owning the private row

This measures both compiler changes together on the unchanged upstream
Levenshtein v1.0.2 source. The starting compiler already borrows proved-bounded
indexes; neither the rune allocation change nor the private-row change is in
that starting compiler. These are direct measurements, not products of
separately measured improvements.

Same CPU core, 9 rotated process rounds, release Rust, Go included as a
reference. Allocation counts come from separate instrumented processes,
reported per call, not inside timed runs. Each lane returned identical
checksums in every round. See raw CSV, toolchain, compiler hashes, workloads
and repetition counts. Numbers below are medians of times in ns per call.

| Workload | Before | Both changes | Original Go | Rust allocations before → after |
| --- | ---: | ---: | ---: | ---: |
| balanced ASCII 32×32 | 10,454 | 4,581 | 3,144 | 12 → 5 |
| balanced ASCII 128×128 | 143,216 | 79,256 | 57,227 | 16 → 5 |
| balanced ASCII 256×256 | 560,592 | 304,097 | 148,157 | 18 → 5 |
| balanced raw-byte input | 127,722 | 75,983 | 39,223 | 16 → 15 |
| skew 4,096 ASCII | 79,696 | 24,493 | 31,595 | 16 → 5 |
| skew raw-byte input | 12,395 | 7,786 | 5,351 | 13 → 12 |
| skew mid-three | 3,612 | 3,109 | 3,136 | 12 → 6 |

In all 13 non-bypass cases the candidate was faster in every paired round.
Median within-round after/before ranged from 0.252 to 0.853. This is not
a uniform improvement when inputs short-circuit: in the balanced harness the
equal-input and empty-input paths regressed by about 4.5 and 3.8 ns
(13.65 → 18.18 and 10.28 → 14.06 ns; faster in 2/9 and 3/9 rounds).
Both continued to allocate zero. In the skew harness these controls were
mixed/noisy (equal faster in 5/9, empty in 4/9). Original Go remains ahead
on the balanced rows. No timing is a gate; results apply to these inputs.

Commands from repository root:

    python3 benchmarks/tools/check_paired.py --app-plan benchmarks/edit-row/verification-plan.json benchmarks/edit-row/combined-on147/balanced
    python3 benchmarks/tools/check_paired.py --app-plan benchmarks/edit-decode/verification-plan.json benchmarks/edit-row/combined-on147/skew

For a new measurement run benchmarks/edit-row/run.py and
benchmarks/edit-decode/run.py with the before/after compiler binaries,
9 rounds and scale 0.75 (see each script's --help). Separately measured
per-change receipts remain under the two harnesses; don't multiply them.
