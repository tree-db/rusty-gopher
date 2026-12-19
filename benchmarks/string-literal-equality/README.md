# Compare Go string literals as bytes without owning them

The compiler recognizes one builtin-string runtime operand and one compile-time Go byte-string operand of == or !=. It evaluates the runtime expression once using the old checks, then compares its bytes with the constant. The empty comparison can test the empty view directly. It does not introduce a Unicode conversion, alter a dynamic-vs-dynamic comparison, change defined string types, reorder evaluation, or alter short circuits and Go constant folding. Existing unsupported graphs are not admitted by this selection.

The exact emitter regenerated 87 token-checked sites across 17 Rust files in 13 tracked crate profiles. Other eligible-looking shapes (manually emitted switch cases, tests and other excluded cases) did not change; cmerge regenerated unchanged. DAG’s only metadata changes are two lint positions with identical declaration text and lint/tool fields. Original Go-Glob (4 tests, 28,449 output records/profile), go/version (52 table cases, 11,448 output records/profile), the exactly-once boundary replay and remaining affected profile replays all passed. Two upstream compiler-regression files absent from the installed toolchain were verified using the repository’s exact hash-pinned official copies.

## Actual emitted performances

One pinned logical CPU, Go 1.26.3, Rust 1.93.1. Before tree `85f9d965112e4c49a8a6179da040cbd4fd159232`; after code tree `ff379b20383872c5baf2a8b0b7fd398c5715ff94`. Timed builds did not contain the allocation counter. Rust ratios pair each process round; lane medians need not give the same ratio. These are package workloads, not general compiler or database performance.

| Workload | Rust lane medians | Paired time | Rust allocations |
|---|---:|---:|---:|
| Go-Glob, single wildcard | 69.2 → 7.0 ns (Go 6.4 ns) | 0.091×, 8/8 | 3 → 0 |
| Go-Glob, literal match | 116 → 60 ns (Go 55 ns) | 0.521×, 8/8 | 5 → 2 |
| Go-Glob, all-positive short | 272 → 227 ns | 0.797×, 8/8 | 5 → 2 |
| Go-Glob, malformed bytes and NUL | 173 → 136 ns | 0.774×, 8/8 | 5 → 2 |
| Go-Glob, long multiclauses | 2.268 → 2.267 µs | 0.962×, 4/8 | 5 → 2 |
| Go-Glob, empty pattern mixed | 129 → 122 ns | 0.944×, 6/8 | 1 → 0 |
| go/version, Lang(valid) | 949 → 631 ns | 0.674×, 8/8 | 30 → 19.125 |
| go/version, Lang(invalid) | 652 → 426 ns | 0.681×, 8/8 | 24 → 19.5 |
| go/version, Compare(valid) | 1,306 → 1,357 ns | 0.939×, 5/8 | 38 → 28.25 |

The long and empty-mix Glob shapes still have substantial overhead. The valid Compare timings are mixed and do not establish a win. The go/version profile has no timed Go lane. Full 390 process rows and all 15 cases (including misses and invalid inputs) are preserved with a recomputable effects manifest. Timing is not a merge gate.

Run `./replay.sh <git-dir> <base-commit> <candidate-commit> <new-results-dir>` for matched timings, or `python3 -IB summarize.py --check` to validate the archived data. `verify-literal-string-equality.sh /path/to/go2rust` compares exactly-once observable effects against native Go in debug and release.
