# Edge filtering on long string searches

> Historical prototype. For the final compiler and fresh measurements after
> the source layout move, see [the #342 center-prefilter qualification](on342-center/README.md).

The same generated Go-Glob matcher used to call full byte-slice equality at every
possible offset of a multi-byte substring. Only the exact `strings.Index`
adapter changes. It keeps the original search for needles of at most one byte
and fewer than 513 valid start positions. Beyond that it first scans 16
ordinary candidate positions, then checks the first and last needle bytes
before comparing the middle. An early cluster of failed edge matches hands
the remaining search back to the original scan. This does not modify the
separate shared byte-window helper used by Split, Cut, or bytes.Index.

Each candidate is visited in byte order, including overlaps. A rejected edge
cannot be a valid match; the two checked edges plus the entire middle prove a
match. The fallback begins just after the last disproved position. No Unicode
conversion, added allocation, unsafe access, or dependency is involved.

## Measured on unmodified Go-Glob

Pinned single logical core, AMD EPYC 9V74, Go 1.26.3, Rust 1.93.1; 12
counterbalanced timed rounds, separate allocator runs, equal consumed results.
Times shown as median nanoseconds per public `Glob` call. The paired comparison
is the median of the per-round new/old Rust ratios; the displayed independent
medians need not give exactly the same ratio.

| Case | Native Go (ns) | Old Rust (ns) | New Rust (ns) | Paired new / old |
|---|---:|---:|---:|---:|
| Short, 25% misses | 133.2 | 213.1 | 212.9 | 1.044× |
| Short, all matches | 176.8 | 227.7 | 242.3 | 1.018× |
| 32 additional clauses | 1,535.6 | 1,896.6 | 1,958.1 | 1.039× |
| Literal only | 61.5 | 70.8 | 69.2 | 0.972× |
| Single wildcard | 5.4 | 8.4 | 8.2 | 0.955× |
| Invalid UTF-8 and NUL | 95.6 | 137.0 | 134.2 | 0.980× |
| 8 KiB, sparse late match | 253.7 | 23,705.9 | 2,906.0 | 0.128× |
| 8 KiB, sparse miss | 289.9 | 22,785.5 | 2,585.3 | 0.117× |
| 8 KiB, repeated matching edges but wrong middle | 1,545.3 | 20,874.1 | 19,004.2 | 0.931× |

The sparse cases are faster in all 12 rounds and still slower than native Go.
This is not a general Go-Glob speedup: the ordinary workload ratios include
small slowdowns and noise; no short-string speedup is claimed. Allocator events
stay one in Go and two in both generated versions (zero for the single
wildcard). The three new long shapes exercise the matcher, not a database or
production workload frequency.

[Raw process samples](raw.csv), [summary](summary.csv) and
[toolchain and compiler hashes](environment.json) identify the actual run.
The compiler sources were based on
`cfaa7cb175385b69ced054bb3dac77da140d55b6`.

    python3 -I benchmarks/glob-literal/run.py --before /before/go2rust \
      --after /after/go2rust --rounds 12 --extended --out /tmp/glob-long-index

`scripts/verify/verify-go-glob.sh /after/go2rust` replays all four unchanged original tests
and 28,449 Go/Rust comparisons per Rust profile. The expanded
`scripts/verify/verify-byte-window-sharing.sh /after/go2rust` checks 4,355 records across
each of three generated adapter graphs in each Rust profile, including
new direct `strings.Index` positions around the guard, longer absent needles,
edge collisions, repeated matches and non-UTF-8.
