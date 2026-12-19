# Keep shallow JSON syntax validation off the heap

The generated Rust validator keeps its current state in a local variable. When a nested object or array starts, it saves the parent’s continuation in one of 16 inline slots; deeper input spills to a Vec. Closing restores that same continuation in reverse order. These replace frame storage only: JSON token scanning, strict surrogate handling, view boundaries and the 10,000-container maximum are unchanged. The previous frame stack included a permanent root frame; the new depth counts suspended parents instead.

The 32 refreshed shared-runtime snapshots use the actual emitted raw or formatted function, matching the style of the old fragment. Unrelated code outside those fragments is byte-identical. Go source does not change.

## Measured TreeDB strictjson paths

Representative measurements from 16 matched input shapes on one Xeon 8573C CPU, using Go 1.26.3 and Rust 1.93.1. All three lanes consume the same bytes and return the same result. The tested Git trees were before `2542d4ad8b322779365e042c86aa7d0567bed9f7` and after `84acab2ad24f69ddb8c97c8d7aa400e9457fc79a`. The latter predates only the archived evidence. Allocation counting used separate processes and a counting allocator, excluded from timed builds.

| Input | Rust time before → after | Paired ratio and wins | Rust allocations before → after |
|---|---:|---:|---:|
| Tiny object | 123 → 82 ns | 0.669×, 8/8 | 2 → 0 |
| Tiny mixed array | 151 → 111 ns | 0.745×, 8/8 | 2 → 0 |
| 96 shallow objects | 9.36 → 5.99 µs | 0.766×, 8/8 | 2 → 0 |
| Escapes and a surrogate pair | 205 → 158 ns | 0.787×, 7/8 | 2 → 0 |
| Depth 16 | 771 → 396 ns | 0.574×, 8/8 | 4 → 0 |
| Depth 17, first spill | 566 → 515 ns | 0.795×, 5/8 | 4 → 1 |
| Valid depth 10,000 | 285 → 188 µs | 0.679×, 8/8 | 13 → 12 |

Lane medians and median paired ratios differ. Depth 15 was mixed (486 → 498 ns in independent medians, 0.882× paired, 5/8 faster). The early syntax-error case was flat (0.993× paired, 4/8). Invalid UTF-8 exits before this parser and showed no allocation change. Depth 10,001 remained invalid. The full Go and Rust results are in raw.csv and summary.txt. This is not a database throughput result, and timings are not a CI criterion.

Use `./replay.sh </path/to/repo/.git> <before> <after> <new-results-dir>` to re-run the matched profile. Each exact local Git endpoint must exist; a bare repo path is also accepted. Use `./verify.sh /path/to/go2rust` for 91,051 both-validator cases per Rust profile; these include malformed / partial tokens, UTF-8 and surrogate distinctions, and inline/spill/depth boundaries.
